// Package wailsapi exposes the application core to the interface through Wails.
package wailsapi

import (
	"encoding/json"

	"gantry/internal/domain"
)

type wireError struct {
	Code    domain.Code `json:"code"`
	Message string      `json:"message"`
}

// MarshalError converts errors into a form the interface can act on by code.
func MarshalError(err error) []byte {
	raw, _ := json.Marshal(wireError{Code: domain.CodeOf(err), Message: err.Error()})
	return raw
}
