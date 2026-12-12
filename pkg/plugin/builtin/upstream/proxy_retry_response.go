package upstream

import (
	"bytes"
	"net/http"
)

const maxRetryResponseBufferBytes = 1 << 20

// retryResponseWriter buffers a response only while it remains below the retry
// threshold. Once the threshold is crossed or the response is flushed, it
// commits and streams the response, preventing unbounded memory use.
type retryResponseWriter struct {
	destination http.ResponseWriter
	header      http.Header
	body        bytes.Buffer
	status      int
	committed   bool
	overflow    bool
}

func newRetryResponseWriter(destination http.ResponseWriter) *retryResponseWriter {
	return &retryResponseWriter{
		destination: destination,
		header:      make(http.Header),
	}
}

func (w *retryResponseWriter) Header() http.Header {
	return w.header
}

func (w *retryResponseWriter) WriteHeader(status int) {
	if w.status == 0 && !w.committed {
		w.status = status
	}
}

func (w *retryResponseWriter) Write(body []byte) (int, error) {
	if w.committed {
		return w.destination.Write(body)
	}
	if int64(w.body.Len())+int64(len(body)) <= maxRetryResponseBufferBytes {
		return w.body.Write(body)
	}

	w.overflow = true
	if err := w.commit(); err != nil {
		return 0, err
	}
	return w.destination.Write(body)
}

// Flush commits the response because a flushed response can no longer be
// safely retried without duplicating bytes already observed by the client.
func (w *retryResponseWriter) Flush() {
	w.overflow = true
	if err := w.commit(); err != nil {
		return
	}
	if flusher, ok := w.destination.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *retryResponseWriter) responseStatus() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

func (w *retryResponseWriter) commit() error {
	if w.committed {
		return nil
	}
	copyHeaders(w.destination.Header(), w.header)
	w.destination.WriteHeader(w.responseStatus())
	w.committed = true
	if w.body.Len() == 0 {
		return nil
	}
	_, err := w.body.WriteTo(w.destination)
	return err
}

func copyHeaders(destination, source http.Header) {
	for key, values := range source {
		destination[key] = append([]string(nil), values...)
	}
}
