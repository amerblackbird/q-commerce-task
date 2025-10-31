package middleware

import (
	"context"
	"net/http"
	"time"
)

// TimeoutMiddleware wraps HTTP handlers with a timeout context
func TimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Create a context with timeout
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			// Replace the request context with the timeout context
			r = r.WithContext(ctx)

			// Create a channel to signal completion
			done := make(chan struct{})

			go func() {
				defer close(done)
				next.ServeHTTP(w, r)
			}()

			select {
			case <-done:
				// Request completed normally
				return
			case <-ctx.Done():
				// Request timed out
				if ctx.Err() == context.DeadlineExceeded {
					http.Error(w, `{"error": {"code": "request_timeout", "message": "Request timeout exceeded"}}`, http.StatusRequestTimeout)
				} else {
					http.Error(w, `{"error": {"code": "request_cancelled", "message": "Request was cancelled"}}`, http.StatusBadRequest)
				}
				return
			}
		})
	}
}
