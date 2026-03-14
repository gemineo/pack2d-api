package handler

import (
	"net/http"

	"github.com/gemineo/pack2d"
	"github.com/gemineo/pack2d/dict"
	"github.com/gemineo/pack2d-api/internal/config"
)

type BarcodeRequest struct {
	Data             string  `json:"data"`
	PreEncoded       bool    `json:"pre_encoded,omitempty"`
	InputType        string  `json:"input_type,omitempty"`
	Compression      string  `json:"compression,omitempty"`
	CompressionLevel int     `json:"compression_level,omitempty"`
	BarcodeType      string  `json:"barcode_type,omitempty"`
	ImageFormat      string  `json:"image_format,omitempty"`
	Size             int     `json:"size,omitempty"`
	ErrorCorrection  string  `json:"error_correction,omitempty"`
	QuietZone        int     `json:"quiet_zone,omitempty"`
	DictionaryID     *uint16 `json:"dictionary_id,omitempty"`
}

type BarcodeHandler struct {
	cfg       *config.Config
	dictStore dict.Store
}

func NewBarcodeHandler(cfg *config.Config, store dict.Store) *BarcodeHandler {
	return &BarcodeHandler{cfg: cfg, dictStore: store}
}

func (h *BarcodeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req BarcodeRequest
	if err := readJSON(r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", "invalid request body")
		return
	}
	if req.Data == "" {
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", "data field is required")
		return
	}
	if req.Size > h.cfg.Barcode.MaxSize {
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", "size exceeds maximum allowed")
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

	imgBytes, _, err := pack2d.GenerateBarcode([]byte(req.Data), opts...)
	if err != nil {
		writeError(w, err)
		return
	}

	imgFormat := req.ImageFormat
	if imgFormat == "" {
		imgFormat = h.cfg.Barcode.DefaultFormat
	}

	contentType := "image/png"
	if imgFormat == "svg" {
		contentType = "image/svg+xml"
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(imgBytes)
}

func (h *BarcodeHandler) buildOpts(req *BarcodeRequest) []pack2d.Option {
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

	barcodeType := req.BarcodeType
	if barcodeType == "" {
		barcodeType = h.cfg.Barcode.DefaultType
	}
	opts = append(opts, pack2d.WithBarcodeType(pack2d.BarcodeType(barcodeType)))

	imgFormat := req.ImageFormat
	if imgFormat == "" {
		imgFormat = h.cfg.Barcode.DefaultFormat
	}
	opts = append(opts, pack2d.WithImageFormat(pack2d.ImageFormat(imgFormat)))

	if req.Size > 0 {
		opts = append(opts, pack2d.WithSize(req.Size))
	}
	if req.ErrorCorrection != "" {
		opts = append(opts, pack2d.WithErrorCorrection(pack2d.ECLevel(req.ErrorCorrection)))
	}
	if req.QuietZone != 0 {
		opts = append(opts, pack2d.WithQuietZone(req.QuietZone))
	}

	return opts
}
