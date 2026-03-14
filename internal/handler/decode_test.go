package handler_test

import (
	"net/http"
	"testing"

	jsonv2 "github.com/go-json-experiment/json"
	"github.com/gemineo/pack2d-api/internal/handler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeHandler_RoundTrip(t *testing.T) {
	// First encode some data
	encodeH := newEncodeHandler()
	encodeRW := postJSON(t, encodeH, "/api/v1/encode", map[string]any{
		"data": "round-trip test payload",
	})
	require.Equal(t, http.StatusOK, encodeRW.Code)

	var encResp handler.EncodeResponse
	require.NoError(t, jsonv2.Unmarshal(encodeRW.Body.Bytes(), &encResp))

	// Now decode it
	decodeH := newDecodeHandler()
	decodeRW := postJSON(t, decodeH, "/api/v1/decode", map[string]any{
		"encoded": encResp.Encoded,
	})
	require.Equal(t, http.StatusOK, decodeRW.Code)

	var decResp handler.DecodeResponse
	require.NoError(t, jsonv2.Unmarshal(decodeRW.Body.Bytes(), &decResp))

	assert.Equal(t, "round-trip test payload", decResp.Data)
}

func TestDecodeHandler_InvalidPayload(t *testing.T) {
	h := newDecodeHandler()
	rw := postJSON(t, h, "/api/v1/decode", map[string]any{
		"encoded": "this-is-not-a-valid-encoded-payload!!!",
	})

	assert.Equal(t, http.StatusBadRequest, rw.Code)
}
