package upstream

import (
	"fmt"
	"net/http"
)

const maxConfiguredRetries = 5

// validateMaxRetries keeps retry amplification and exponential backoff bounded.
func validateMaxRetries(value float64) (int, error) {
	if value < 0 || value > maxConfiguredRetries || value != float64(int(value)) {
		return 0, fmt.Errorf("max_retries must be an integer between 0 and %d", maxConfiguredRetries)
	}
	return int(value), nil
}

// retrySafeMethod reports whether repeating a request is safe under HTTP method
// semantics. A replayable body alone does not make a non-idempotent operation safe.
func retrySafeMethod(method string) bool {
	switch method {
		case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace,
			http.MethodPut, http.MethodDelete:
			return true
		default:
			return false
	}
}
