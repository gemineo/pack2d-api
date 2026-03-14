package handler

import (
	"encoding/base64"
	"net/http"
	"unicode/utf8"

	"github.com/gemineo/pack2d"
	"github.com/gemineo/pack2d/dict"
	"github.com/gemineo/pack2d-api/internal/config"
)

type DecodeRequest struct {
	Encoded string `json:"encoded"`
}

type DecodeResponse struct {
	Data     string   `json:"data,omitempty"`
	DataB64  string   `json:"data_base64,omitempty"`
	Encoding string   `json:"encoding,omitempty"`
	Stats    StatsDTO `json:"stats"`
}

type DecodeHandler struct {
	cfg       *config.Config
	dictStore dict.Store
}

func NewDecodeHandler(cfg *config.Config, store dict.Store) *DecodeHandler {
	return &DecodeHandler{cfg: cfg, dictStore: store}
}

func (h *DecodeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req DecodeRequest
	if err := readJSON(r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", "invalid request body")
		return
	}
	if req.Encoded == "" {
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", "encoded field is required")
		return
	}

	decoded, stats, err := pack2d.Decode(req.Encoded, pack2d.WithDictStore(h.dictStore))
	if err != nil {
		writeError(w, err)
		return
	}

	resp := DecodeResponse{Stats: statsToDTO(stats)}
	if utf8.Valid(decoded) {
		resp.Data = string(decoded)
	} else {
		resp.DataB64 = base64.StdEncoding.EncodeToString(decoded)
		resp.Encoding = "base64"
	}

	_ = writeJSON(w, http.StatusOK, resp)
}
