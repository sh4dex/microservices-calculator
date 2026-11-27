package httpkit

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 1 << 20

// DecodeJSON reads exactly one JSON object of at most 1 MB into dst, rejecting
// unknown fields. Required fields are the caller's job.
func DecodeJSON(c *gin.Context, dst any) error {
	if mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type")); err != nil || mediaType != "application/json" {
		return &Error{Code: codeUnsupportedMediaType, Message: "Content-Type must be application/json"}
	}
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes))

	var raw json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		return decodeError(err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return decodeError(err)
	}
	// "null" and other non-objects would otherwise decode silently or as a field error.
	if raw[0] != '{' {
		return &Error{Code: codeInvalidJSON, Message: "Body must be a JSON object"}
	}

	strict := json.NewDecoder(strings.NewReader(string(raw)))
	strict.DisallowUnknownFields()
	if err := strict.Decode(dst); err != nil {
		return &Error{Code: codeInvalidField, Message: "Body has an unknown field or a field of the wrong type"}
	}
	return nil
}

func decodeError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return &Error{Code: codePayloadTooLarge, Message: "Body is larger than 1 MB"}
	}
	return &Error{Code: codeInvalidJSON, Message: "Body is not valid JSON"}
}
