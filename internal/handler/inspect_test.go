package handler_test

import (
	"net/http"
	"testing"

	jsonv2 "github.com/go-json-experiment/json"
	"github.com/gemineo/pack2d-api/internal/handler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInspect_Success(t *testing.T) {
	// First encode something to get a valid payload
	encodeH := newEncodeHandler()
	encodeRW := postJSON(t, encodeH, "/api/v1/encode", map[string]any{
		"data": "inspect test data",
	})
	require.Equal(t, http.StatusOK, encodeRW.Code)

	var encResp handler.EncodeResponse
	require.NoError(t, jsonv2.Unmarshal(encodeRW.Body.Bytes(), &encResp))

	// Now inspect the encoded payload
	req := newJSONRequest(t, http.MethodPost, "/api/v1/inspect", map[string]any{
		"encoded": encResp.Encoded,
	})
	rw := newHandlerRecorder(t, http.HandlerFunc(handler.Inspect), req)

	require.Equal(t, http.StatusOK, rw.Code)

	var resp handler.InspectResponse
	require.NoError(t, jsonv2.Unmarshal(rw.Body.Bytes(), &resp))

	assert.NotEmpty(t, resp.Header)
	assert.NotEmpty(t, resp.Compression)
}

func TestInspect_MissingEncoded(t *testing.T) {
	req := newJSONRequest(t, http.MethodPost, "/api/v1/inspect", map[string]any{})
	rw := newHandlerRecorder(t, http.HandlerFunc(handler.Inspect), req)

	assert.Equal(t, http.StatusBadRequest, rw.Code)
}

func TestInspect_InvalidPayload(t *testing.T) {
	req := newJSONRequest(t, http.MethodPost, "/api/v1/inspect", map[string]any{
		"encoded": "not-valid-pack2d-data",
	})
	rw := newHandlerRecorder(t, http.HandlerFunc(handler.Inspect), req)

	assert.Equal(t, http.StatusBadRequest, rw.Code)
}
