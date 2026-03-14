package handler

import (
	"encoding/base64"
	"net/http"
	"unicode/utf8"

	"github.com/gemineo/pack2d"
)

type InspectRequest struct {
	Encoded string `json:"encoded"`
}

type InspectResponse struct {
	Header             string   `json:"header"`
	Compression        string   `json:"compression"`
	Serialization      string   `json:"serialization"`
	HasDictionary      bool     `json:"has_dictionary"`
	DictionaryID       uint16   `json:"dictionary_id,omitempty"`
	Version            uint8    `json:"version"`
	DataPreview        string   `json:"data_preview"`
	CompatibleBarcodes []string `json:"compatible_barcodes"`
}

func Inspect(w http.ResponseWriter, r *http.Request) {
	var req InspectRequest
	if err := readJSON(r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", "invalid request body")
		return
	}
	if req.Encoded == "" {
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", "encoded field is required")
		return
	}

	result, err := pack2d.Inspect(req.Encoded)
	if err != nil {
		// All Inspect errors stem from invalid/corrupt input.
		writeJSONError(w, http.StatusBadRequest, "DECODE_FAILED", err.Error())
		return
	}

	// DataPreview may contain raw compressed bytes that are not valid UTF-8.
	// Encode as base64 in that case so the JSON response is always valid.
	preview := result.DataPreview
	if !utf8.ValidString(preview) {
		preview = base64.StdEncoding.EncodeToString([]byte(preview))
	}

	_ = writeJSON(w, http.StatusOK, InspectResponse{
		Header:             result.Header,
		Compression:        result.Compression,
		Serialization:      result.Serialization,
		HasDictionary:      result.HasDictionary,
		DictionaryID:       result.DictionaryID,
		Version:            result.Version,
		DataPreview:        preview,
		CompatibleBarcodes: result.CompatibleBarcodes,
	})
}
