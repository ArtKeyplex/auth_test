package timeout

import (
	"github.com/rs/zerolog/log"
	"net/http"
	"time"
)

func TimeoutMiddleware(next http.Handler, timeout time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Info().Msg("start timeout middleware")

		timeoutHandler := http.TimeoutHandler(next, timeout, "timeout")
		timeoutHandler.ServeHTTP(w, r)
		log.Info().Interface("respnose", r.Response).Msg("request complete")
	})
}
