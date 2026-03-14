package router

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gemineo/pack2d/dict"
	"github.com/gemineo/pack2d-api/assets"
	"github.com/gemineo/pack2d-api/internal/config"
	"github.com/gemineo/pack2d-api/internal/handler"
	"github.com/gemineo/pack2d-api/internal/middleware"
)

func New(cfg *config.Config, dictStore dict.Store, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	encodeHandler := handler.NewEncodeHandler(cfg, dictStore)
	decodeHandler := handler.NewDecodeHandler(cfg, dictStore)
	barcodeHandler := handler.NewBarcodeHandler(cfg, dictStore)

	// Public routes
	mux.HandleFunc("GET /healthz", handler.Healthz)
	mux.HandleFunc("GET /readyz", handler.Readyz)
	mux.HandleFunc("GET /docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(assets.OpenAPISpec)
	})
	mux.HandleFunc("GET /docs", swaggerUI)

	// Auth-protected API routes
	apiMux := http.NewServeMux()
	apiMux.Handle("POST /api/v1/encode", encodeHandler)
	apiMux.Handle("POST /api/v1/decode", decodeHandler)
	apiMux.Handle("POST /api/v1/barcode", barcodeHandler)
	apiMux.HandleFunc("POST /api/v1/inspect", handler.Inspect)

	authMiddleware := middleware.Auth(cfg.Auth)
	maxBodyMiddleware := maxBody(cfg.Server.MaxBodySize)

	mux.Handle("/api/v1/", chain(apiMux, authMiddleware, maxBodyMiddleware))

	return chain(mux,
		middleware.RequestID,
		middleware.Recovery(logger),
		middleware.Logging(logger),
	)
}

func chain(h http.Handler, mw ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}

func maxBody(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}

func swaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
  <title>pack2d API</title>
  <meta charset="utf-8"/>
  <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" >
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"> </script>
<script>
window.onload = function() {
  SwaggerUIBundle({
    url: "/docs/openapi.yaml",
    dom_id: '#swagger-ui',
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
    layout: "StandaloneLayout"
  })
}
</script>
</body>
</html>`)
}
