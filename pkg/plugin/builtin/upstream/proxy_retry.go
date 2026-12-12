package upstream

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/bhangun/iket/pkg/core/engine"
)

// executeProxyAttempts buffers each attempt so a retryable response is never
// committed to the client before the retry decision is made.
func (p *UpstreamProxyPlugin) executeProxyAttempts(ctx *engine.ExecutionContext, w http.ResponseWriter, request *http.Request, upstream *url.URL) error {
	baseRequest := request.Clone(request.Context())
	baseRequest.Header = request.Header.Clone()
	baseRequest.URL = cloneURL(request.URL)
	p.prepareRequest(baseRequest, upstream)

	proxy := p.createReverseProxy(upstream, ctx.RequestID)
	var lastErr error
	maxAttempts := p.maxRetries + 1
	if request.Body != nil && request.Body != http.NoBody && request.GetBody == nil {
		// Incoming server request bodies are normally one-shot. Never replay
		// them unless the HTTP server supplied an explicit replay function.
		maxAttempts = 1
	}

	var final *httptest.ResponseRecorder
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := request.Context().Err(); err != nil {
			return err
		}
		attemptRequest, err := cloneAttemptRequest(baseRequest)
		if err != nil {
			return fmt.Errorf("prepare upstream retry request: %w", err)
		}
		recorder := httptest.NewRecorder()
		lastErr = nil
		proxy.ErrorHandler = func(rw http.ResponseWriter, _ *http.Request, proxyErr error) {
			lastErr = proxyErr
			http.Error(rw, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		}
		proxy.ServeHTTP(recorder, attemptRequest)
		final = recorder

		if !p.shouldRetry(recorder.Code, attempt) || attempt+1 >= maxAttempts {
			break
		}
		if err := waitRetryBackoff(request.Context(), attempt); err != nil {
			return err
		}
	}

	if final == nil {
		return fmt.Errorf("upstream proxy produced no response")
	}
	copyResponse(w, final)
	ctx.SetState("upstream_status", final.Code)
	if final.Code >= http.StatusInternalServerError {
		p.recordUpstreamFailure(ctx)
	} else {
		p.recordUpstreamSuccess(ctx)
	}
	return lastErr
}

func cloneAttemptRequest(base *http.Request) (*http.Request, error) {
	attempt := base.Clone(base.Context())
	attempt.Header = base.Header.Clone()
	attempt.URL = cloneURL(base.URL)
	attempt.RequestURI = ""
	if base.Body != nil && base.GetBody != nil {
		body, err := base.GetBody()
		if err != nil {
			return nil, err
		}
		attempt.Body = body
	}
	return attempt, nil
}

func cloneURL(source *url.URL) *url.URL {
	if source == nil {
		return nil
	}
	cloned := *source
	return &cloned
}

func copyResponse(destination http.ResponseWriter, source *httptest.ResponseRecorder) {
	// Preserve headers already set by gateway middleware; replace only headers
	// supplied by the selected upstream response.
	for key, values := range source.Header() {
		destination.Header()[key] = append([]string(nil), values...)
	}
	destination.WriteHeader(source.Code)
	_, _ = io.Copy(destination, source.Body)
}

func waitRetryBackoff(ctx context.Context, attempt int) error {
	delay := time.Duration(1<<uint(attempt)) * 100 * time.Millisecond
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
