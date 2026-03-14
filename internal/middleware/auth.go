package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gemineo/pack2d-api/internal/config"
)

func Auth(cfg config.AuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if !cfg.Enabled {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-API-Key")
			for _, valid := range cfg.APIKeys {
				if subtle.ConstantTimeCompare([]byte(key), []byte(valid)) == 1 {
					next.ServeHTTP(w, r)
					return
				}
			}
			writeInlineError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or missing API key")
		})
	}
}
