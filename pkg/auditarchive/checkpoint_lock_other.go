//go:build !unix

package auditarchive

import "sync"

var archiveCheckpointProcessLock sync.Mutex

func withArchiveCheckpointLock(_ string, fn func() error) error {
	archiveCheckpointProcessLock.Lock()
	defer archiveCheckpointProcessLock.Unlock()
	return fn()
}
