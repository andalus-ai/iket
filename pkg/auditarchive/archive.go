package auditarchive

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const FormatVersion = 1
const MaxSegmentBytes = 64 << 20

var ErrObjectExists = errors.New("immutable archive object already exists")
var ErrInvalidArchive = errors.New("invalid audit archive")

// ObjectStore requires create-if-absent semantics; keys must never be overwritten.
type ObjectStore interface {
	PutIfAbsent(ctx context.Context, key string, body io.Reader, size int64, metadata map[string]string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
}

// ManifestSigner signs canonical manifest JSON. Keep signing keys outside the gateway host.
type ManifestSigner interface {
	Sign(ctx context.Context, payload []byte) ([]byte, error)
	Verify(ctx context.Context, payload, signature []byte) error
}

type Manifest struct {
	FormatVersion int       `json:"format_version"`
	SegmentID string `json:"segment_id"`
	CreatedAt time.Time `json:"created_at"`
	EventCount int `json:"event_count"`
	FirstPreviousHash string `json:"first_previous_hash"`
	FirstEventHash string `json:"first_event_hash"`
	LastEventHash string `json:"last_event_hash"`
	PreviousSegmentHash string `json:"previous_segment_hash,omitempty"`
	SegmentSHA256 string `json:"segment_sha256"`
	SegmentBytes int64 `json:"segment_bytes"`
}
type SignedManifest struct {
	Manifest Manifest `json:"manifest"`
	Signature string `json:"signature"`
}
type Segment struct { Manifest SignedManifest; Events []byte }

// Build preserves event bytes and signs a manifest binding the segment digest and chain boundaries.
func Build(ctx context.Context, id string, created time.Time, previousSegmentHash string, events []byte, signer ManifestSigner) (Segment, error) {
	if signer == nil || strings.TrimSpace(id) == "" || len(events) == 0 || len(events) > MaxSegmentBytes || events[len(events)-1] != '
' {
		return Segment{}, fmt.Errorf("%w: invalid segment input", ErrInvalidArchive)
	}
	lines := bytes.Split(bytes.TrimSuffix(events, []byte("
")), []byte("
"))
	if len(lines) == 0 { return Segment{}, fmt.Errorf("%w: empty segment", ErrInvalidArchive) }
	var first, last struct { Previous string `json:"previous_event_hash"`; Hash string `json:"event_hash"` }
	if err := json.Unmarshal(lines[0], &first); err != nil { return Segment{}, fmt.Errorf("%w: first event: %v", ErrInvalidArchive, err) }
	if err := json.Unmarshal(lines[len(lines)-1], &last); err != nil { return Segment{}, fmt.Errorf("%w: last event: %v", ErrInvalidArchive, err) }
	if first.Hash == "" || last.Hash == "" { return Segment{}, fmt.Errorf("%w: events must be hash chained", ErrInvalidArchive) }
	digest := sha256.Sum256(events)
	m := Manifest{FormatVersion:FormatVersion, SegmentID:id, CreatedAt:created.UTC(), EventCount:len(lines), FirstPreviousHash:first.Previous, FirstEventHash:first.Hash, LastEventHash:last.Hash, PreviousSegmentHash:previousSegmentHash, SegmentSHA256:hex.EncodeToString(digest[:]), SegmentBytes:int64(len(events))}
	payload, err := json.Marshal(m); if err != nil { return Segment{}, err }
	sig, err := signer.Sign(ctx,payload); if err != nil { return Segment{}, fmt.Errorf("sign archive manifest: %w",err) }
	return Segment{Manifest:SignedManifest{Manifest:m,Signature:hex.EncodeToString(sig)},Events:append([]byte(nil),events...)},nil
}

// Verify validates signature, content digest, record count and chain boundaries before retention.
func Verify(ctx context.Context, s Segment, signer ManifestSigner) error {
	if signer == nil { return fmt.Errorf("%w: signer is required",ErrInvalidArchive) }
	m:=s.Manifest.Manifest
	if m.FormatVersion!=FormatVersion || m.SegmentID=="" || m.EventCount<1 || m.SegmentBytes!=int64(len(s.Events)) || len(s.Events)==0 || s.Events[len(s.Events)-1]!='
' { return fmt.Errorf("%w: manifest metadata mismatch",ErrInvalidArchive) }
	d:=sha256.Sum256(s.Events); if hex.EncodeToString(d[:])!=m.SegmentSHA256 { return fmt.Errorf("%w: segment digest mismatch",ErrInvalidArchive) }
	lines:=bytes.Split(bytes.TrimSuffix(s.Events,[]byte("
")),[]byte("
")); if len(lines)!=m.EventCount { return fmt.Errorf("%w: event count mismatch",ErrInvalidArchive) }
	var first,last struct { Previous string `json:"previous_event_hash"`; Hash string `json:"event_hash"` }
	if err:=json.Unmarshal(lines[0],&first);err!=nil{return fmt.Errorf("%w: first event: %v",ErrInvalidArchive,err)}
	if err:=json.Unmarshal(lines[len(lines)-1],&last);err!=nil{return fmt.Errorf("%w: last event: %v",ErrInvalidArchive,err)}
	if first.Previous!=m.FirstPreviousHash || first.Hash!=m.FirstEventHash || last.Hash!=m.LastEventHash{return fmt.Errorf("%w: chain boundary mismatch",ErrInvalidArchive)}
	payload,err:=json.Marshal(m);if err!=nil{return err};sig,err:=hex.DecodeString(s.Manifest.Signature);if err!=nil{return fmt.Errorf("%w: malformed signature",ErrInvalidArchive)}
	if err:=signer.Verify(ctx,payload,sig);err!=nil{return fmt.Errorf("%w: manifest signature: %v",ErrInvalidArchive,err)}
	return nil
}

// HMACSigner is suitable for tests or deployments with an independently managed secret.
// Prefer an asymmetric KMS/HSM signer in production so verifiers need no signing authority.
type HMACSigner struct { Key []byte }
func (s HMACSigner) Sign(_ context.Context,payload []byte)([]byte,error){if len(s.Key)<32{return nil,errors.New("archive HMAC key must be at least 32 bytes")};m:=hmac.New(sha256.New,s.Key);_,_=m.Write(payload);return m.Sum(nil),nil}
func (s HMACSigner) Verify(ctx context.Context,payload,signature []byte)error{expected,err:=s.Sign(ctx,payload);if err!=nil{return err};if !hmac.Equal(expected,signature){return errors.New("signature mismatch")};return nil}
