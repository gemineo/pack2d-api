package handler_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	jsonv2 "github.com/go-json-experiment/json"
	"github.com/gemineo/pack2d-api/internal/handler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeHandler_Success(t *testing.T) {
	h := newEncodeHandler()
	rw := postJSON(t, h, "/api/v1/encode", map[string]any{
		"data": "hello world",
	})

	require.Equal(t, http.StatusOK, rw.Code)

	var resp handler.EncodeResponse
	require.NoError(t, jsonv2.Unmarshal(rw.Body.Bytes(), &resp))

	assert.NotEmpty(t, resp.Encoded)
	assert.Greater(t, resp.Stats.InputBytes, 0)
}

func TestEncodeHandler_InvalidJSON(t *testing.T) {
	h := newEncodeHandler()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/encode", bytes.NewBufferString("not json at all"))
	req.Header.Set("Content-Type", "application/json")
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)

	assert.Equal(t, http.StatusBadRequest, rw.Code)
}

func TestEncodeHandler_WithCompression(t *testing.T) {
	tests := []struct {
		name        string
		compression string
		wantStatus  int
	}{
		{"zlib", "zlib", http.StatusOK},
		{"zstd", "zstd", http.StatusOK},
		{"brotli", "brotli", http.StatusOK},
		{"unknown", "unknown_algo", http.StatusUnprocessableEntity},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newEncodeHandler()
			rw := postJSON(t, h, "/api/v1/encode", map[string]any{
				"data":        "test data for compression",
				"compression": tc.compression,
			})
			assert.Equal(t, tc.wantStatus, rw.Code)
		})
	}
}
