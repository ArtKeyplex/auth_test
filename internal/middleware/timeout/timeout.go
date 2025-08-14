package timeout

import (
	"net/http"
	"time"
)

func TimeoutMiddleware(next http.Handler, timeout time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		timeoutHandler := http.TimeoutHandler(next, timeout, "timeout")
		timeoutHandler.ServeHTTP(w, r)
	})
}
