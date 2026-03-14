package integration_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	jsonv2 "github.com/go-json-experiment/json"
	"github.com/gemineo/pack2d-api/internal/config"
	"github.com/gemineo/pack2d-api/internal/handler"
	"github.com/gemineo/pack2d-api/internal/router"
	"github.com/gemineo/pack2d/dict"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"log/slog"
	"io"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	cfg, err := config.Load("")
	require.NoError(t, err)
	cfg.Auth.Enabled = false

	store := dict.NewMemoryStore()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := router.New(cfg, store, logger)

	return httptest.NewServer(h)
}

func postJSON(t *testing.T, srv *httptest.Server, path string, body any) *http.Response {
	t.Helper()
	b, err := jsonv2.Marshal(body)
	require.NoError(t, err)

	resp, err := srv.Client().Post(srv.URL+path, "application/json", bytes.NewReader(b))
	require.NoError(t, err)
	return resp
}

func TestIntegration_Healthz(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/healthz")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestIntegration_Readyz(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/readyz")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestIntegration_EncodeDecodeRoundTrip(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	const payload = "Integration test payload — round trip!"

	// Encode
	encResp := postJSON(t, srv, "/api/v1/encode", map[string]any{
		"data": payload,
	})
	defer encResp.Body.Close()
	require.Equal(t, http.StatusOK, encResp.StatusCode)

	var encBody handler.EncodeResponse
	require.NoError(t, jsonv2.UnmarshalRead(encResp.Body, &encBody))
	assert.NotEmpty(t, encBody.Encoded)

	// Decode
	decResp := postJSON(t, srv, "/api/v1/decode", map[string]any{
		"encoded": encBody.Encoded,
	})
	defer decResp.Body.Close()
	require.Equal(t, http.StatusOK, decResp.StatusCode)

	var decBody handler.DecodeResponse
	require.NoError(t, jsonv2.UnmarshalRead(decResp.Body, &decBody))
	assert.Equal(t, payload, decBody.Data)
}

func TestIntegration_Inspect(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	// Encode first
	encResp := postJSON(t, srv, "/api/v1/encode", map[string]any{
		"data": "inspect me",
	})
	defer encResp.Body.Close()
	require.Equal(t, http.StatusOK, encResp.StatusCode)

	var encBody handler.EncodeResponse
	require.NoError(t, jsonv2.UnmarshalRead(encResp.Body, &encBody))

	// Inspect
	inspResp := postJSON(t, srv, "/api/v1/inspect", map[string]any{
		"encoded": encBody.Encoded,
	})
	defer inspResp.Body.Close()
	require.Equal(t, http.StatusOK, inspResp.StatusCode)

	var inspBody handler.InspectResponse
	require.NoError(t, jsonv2.UnmarshalRead(inspResp.Body, &inspBody))
	assert.NotEmpty(t, inspBody.Header)
}

func TestIntegration_Auth_Rejected(t *testing.T) {
	cfg, err := config.Load("")
	require.NoError(t, err)
	cfg.Auth.Enabled = true
	cfg.Auth.APIKeys = []string{"test-key"}

	store := dict.NewMemoryStore()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := router.New(cfg, store, logger)
	srv := httptest.NewServer(h)
	defer srv.Close()

	b, _ := jsonv2.Marshal(map[string]any{"data": "hello"})
	resp, err := srv.Client().Post(srv.URL+"/api/v1/encode", "application/json", bytes.NewReader(b))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestIntegration_Auth_Accepted(t *testing.T) {
	cfg, err := config.Load("")
	require.NoError(t, err)
	cfg.Auth.Enabled = true
	cfg.Auth.APIKeys = []string{"test-key"}

	store := dict.NewMemoryStore()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := router.New(cfg, store, logger)
	srv := httptest.NewServer(h)
	defer srv.Close()

	b, _ := jsonv2.Marshal(map[string]any{"data": "hello"})
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/encode", bytes.NewReader(b))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-key")

	resp, err := srv.Client().Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestIntegration_RequestIDHeader(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/healthz")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.NotEmpty(t, resp.Header.Get("X-Request-ID"))
}

func TestIntegration_Barcode(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	resp := postJSON(t, srv, "/api/v1/barcode", map[string]any{
		"data":         "barcode test",
		"barcode_type": "qrcode",
		"image_format": "png",
	})
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "image/png", resp.Header.Get("Content-Type"))
}
