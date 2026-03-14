package handler_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	jsonv2 "github.com/go-json-experiment/json"
	"github.com/gemineo/pack2d-api/internal/config"
	"github.com/gemineo/pack2d-api/internal/handler"
	"github.com/gemineo/pack2d/dict"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func defaultConfig() *config.Config {
	cfg, _ := config.Load("")
	cfg.Auth.Enabled = false
	return cfg
}

func newEncodeHandler() *handler.EncodeHandler {
	return handler.NewEncodeHandler(defaultConfig(), dict.NewMemoryStore())
}

func newDecodeHandler() *handler.DecodeHandler {
	return handler.NewDecodeHandler(defaultConfig(), dict.NewMemoryStore())
}

func newBarcodeHandler() *handler.BarcodeHandler {
	return handler.NewBarcodeHandler(defaultConfig(), dict.NewMemoryStore())
}

func postJSON(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return newHandlerRecorder(t, h, newJSONRequest(t, http.MethodPost, path, body))
}

func newJSONRequest(t *testing.T, method, path string, body any) *http.Request {
	t.Helper()
	b, err := jsonv2.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func newHandlerRecorder(t *testing.T, h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	return rw
}

func TestEncodeHandler_MissingData(t *testing.T) {
	h := newEncodeHandler()
	rw := postJSON(t, h, "/api/v1/encode", map[string]string{})

	assert.Equal(t, http.StatusBadRequest, rw.Code)
}

func TestDecodeHandler_MissingEncoded(t *testing.T) {
	h := newDecodeHandler()
	rw := postJSON(t, h, "/api/v1/decode", map[string]string{})

	assert.Equal(t, http.StatusBadRequest, rw.Code)
}
