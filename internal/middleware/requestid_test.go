package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gemineo/pack2d-api/internal/middleware"
	"github.com/stretchr/testify/assert"
)

func TestRequestID_GeneratesID(t *testing.T) {
	var capturedID string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = middleware.GetRequestID(r.Context())
	})

	handler := middleware.RequestID(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rw := httptest.NewRecorder()
	handler.ServeHTTP(rw, req)

	assert.NotEmpty(t, capturedID)
	assert.Equal(t, capturedID, rw.Header().Get("X-Request-ID"))
}

func TestRequestID_PassesThrough(t *testing.T) {
	const existingID = "my-request-id-123"
	var capturedID string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = middleware.GetRequestID(r.Context())
	})

	handler := middleware.RequestID(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", existingID)
	rw := httptest.NewRecorder()
	handler.ServeHTTP(rw, req)

	assert.Equal(t, existingID, capturedID)
	assert.Equal(t, existingID, rw.Header().Get("X-Request-ID"))
}

func TestGetRequestID_MissingContext(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	id := middleware.GetRequestID(req.Context())
	assert.Empty(t, id)
}
