package logging

import (
	"github.com/rs/zerolog"
	"net/http"
	"time"
)

func Logging(baseLogger zerolog.Logger) func(next http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger := baseLogger.With().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Logger()
			start := time.Now()

			logger.Info().Msg("request send")

			next.ServeHTTP(w, r)

			duration := time.Since(start)
			logger.Info().
				Str("duration", duration.String()).
				Interface("response", r.Response).
				Msg("request completed")
		})
	}
}
