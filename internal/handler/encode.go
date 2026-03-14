package handler

import (
	"net/http"

	"github.com/gemineo/pack2d"
	"github.com/gemineo/pack2d/dict"
	"github.com/gemineo/pack2d-api/internal/config"
)

type EncodeRequest struct {
	Data             string  `json:"data"`
	InputType        string  `json:"input_type,omitempty"`
	Compression      string  `json:"compression,omitempty"`
	CompressionLevel int     `json:"compression_level,omitempty"`
	Encoding         string  `json:"encoding,omitempty"`
	DictionaryID     *uint16 `json:"dictionary_id,omitempty"`
}

type StatsDTO struct {
	InputBytes       int     `json:"input_bytes"`
	CompressedBytes  int     `json:"compressed_bytes"`
	EncodedBytes     int     `json:"encoded_bytes"`
	CompressionRatio float64 `json:"compression_ratio"`
}

type EncodeResponse struct {
	Encoded string   `json:"encoded"`
	Stats   StatsDTO `json:"stats"`
}

type EncodeHandler struct {
	cfg       *config.Config
	dictStore dict.Store
}

func NewEncodeHandler(cfg *config.Config, store dict.Store) *EncodeHandler {
	return &EncodeHandler{cfg: cfg, dictStore: store}
}

func (h *EncodeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req EncodeRequest
	if err := readJSON(r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", "invalid request body")
		return
	}
	if req.Data == "" {
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", "data field is required")
		return
	}

	opts := h.buildOpts(&req)

	if req.DictionaryID != nil {
		d, err := h.dictStore.Get(*req.DictionaryID)
		if err != nil {
			writeError(w, pack2d.ErrDictionaryNotFound)
			return
		}
		opts = append(opts, pack2d.WithDictionary(d))
	}

	encoded, stats, err := pack2d.Encode([]byte(req.Data), opts...)
	if err != nil {
		writeError(w, err)
		return
	}

	_ = writeJSON(w, http.StatusOK, EncodeResponse{
		Encoded: encoded,
		Stats:   statsToDTO(stats),
	})
}

func (h *EncodeHandler) buildOpts(req *EncodeRequest) []pack2d.Option {
	var opts []pack2d.Option

	inputType := req.InputType
	if inputType == "" {
		inputType = "raw"
	}
	opts = append(opts, pack2d.WithInputType(pack2d.InputType(inputType)))

	comp := req.Compression
	if comp == "" {
		comp = h.cfg.Compression.Default
	}
	opts = append(opts, pack2d.WithCompression(pack2d.CompressionType(comp)))

	if req.CompressionLevel != 0 {
		opts = append(opts, pack2d.WithCompressionLevel(req.CompressionLevel))
	}
	if req.Encoding != "" {
		opts = append(opts, pack2d.WithEncoding(req.Encoding))
	}

	return opts
}

func statsToDTO(s pack2d.Stats) StatsDTO {
	return StatsDTO{
		InputBytes:       s.InputBytes,
		CompressedBytes:  s.CompressedBytes,
		EncodedBytes:     s.EncodedBytes,
		CompressionRatio: s.CompressionRatio,
	}
}
