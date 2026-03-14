package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gemineo/pack2d"
	jsonv2 "github.com/go-json-experiment/json"
)

type APIError struct {
	Error APIErrorBody `json:"error"`
}

type APIErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	b, err := jsonv2.Marshal(v)
	if err != nil {
		return fmt.Errorf("writeJSON: marshal: %w", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(b)
	return err
}

func writeJSONError(w http.ResponseWriter, status int, code, msg string) {
	_ = writeJSON(w, status, APIError{Error: APIErrorBody{Code: code, Message: msg}})
}

func readJSON(r *http.Request, v any) error {
	return jsonv2.UnmarshalRead(r.Body, v)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, pack2d.ErrPayloadTooLarge):
		writeJSONError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", err.Error())
	case errors.Is(err, pack2d.ErrUnknownCompression), errors.Is(err, pack2d.ErrUnknownSerializer):
		writeJSONError(w, http.StatusUnprocessableEntity, "UNSUPPORTED_ALGORITHM", err.Error())
	case errors.Is(err, pack2d.ErrInvalidHeader), errors.Is(err, pack2d.ErrDecodeFailed):
		writeJSONError(w, http.StatusBadRequest, "DECODE_FAILED", err.Error())
	case errors.Is(err, pack2d.ErrDictionaryNotFound):
		writeJSONError(w, http.StatusNotFound, "DICTIONARY_NOT_FOUND", err.Error())
	case errors.Is(err, pack2d.ErrInvalidEncoding):
		writeJSONError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())
	default:
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an internal error occurred")
	}
}
