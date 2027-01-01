package api

import (
	"net"
	"net/http"

	"github.com/bhangun/iket/pkg/core/clientip"
)

func (api *ManagementAPI) SetEnrollmentRateLimiter(limiter EnrollmentRateLimiter) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.enrollmentRateLimiter = limiter
}

func (api *ManagementAPI) enrollmentRateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}

		api.mu.RLock()
		limiter := api.enrollmentRateLimiter
		var trustedProxyCIDRs []string
		enabled := false
		if api.security != nil {
			enabled = api.security.EnrollmentRateLimit.Enabled
			trustedProxyCIDRs = append(trustedProxyCIDRs, api.security.TrustedProxyCIDRs...)
		}
		api.mu.RUnlock()
		if limiter == nil {
			if enabled {
				http.Error(w, "enrollment protection unavailable", http.StatusServiceUnavailable)
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		trustedProxies, err := clientip.ParseCIDRs(trustedProxyCIDRs)
		if err != nil {
			http.Error(w, "enrollment protection unavailable", http.StatusServiceUnavailable)
			return
		}
		clientAddress := clientip.Resolve(r.RemoteAddr, r.Header.Values("X-Forwarded-For"), trustedProxies)
		parsedClientIP := net.ParseIP(clientAddress)
		if parsedClientIP == nil {
			http.Error(w, "enrollment protection unavailable", http.StatusServiceUnavailable)
			return
		}
		if ipv4 := parsedClientIP.To4(); ipv4 != nil {
			clientAddress = ipv4.String()
		} else {
			clientAddress = parsedClientIP.String()
		}

		allowed, err := limiter.Allow(r.Context(), clientAddress)
		if err != nil {
			http.Error(w, "enrollment protection unavailable", http.StatusServiceUnavailable)
			return
		}
		if !allowed {
			http.Error(w, "too many enrollment attempts", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

var _ EnrollmentRateLimiter = (*PostgresEnrollmentRateLimiter)(nil)
