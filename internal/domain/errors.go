// Package domain contains the rules of the application and knows nothing about the outside world.
package domain

import "errors"

// Code is an error type that can decide how the interface behaves.
type Code string

const (
	CodeInternal     Code = "internal"
	CodeInvalid      Code = "invalid"
	CodeNotFound     Code = "not_found"
	CodeUnreachable  Code = "unreachable"
	CodeDenied       Code = "denied"
	CodeRiskNotAcked Code = "risk_not_acknowledged"
	CodeToolMissing  Code = "tool_missing"
	CodeBusy         Code = "busy"
	CodeConflict     Code = "conflict"
)

// Error carries a message that can be shown to the user and an optional cause.
type Error struct {
	Code    Code
	Message string
	Cause   error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Cause }

func NewError(code Code, message string, cause error) *Error {
	return &Error{Code: code, Message: message, Cause: cause}
}

// CodeOf returns the code of the first domain error in the chain.
func CodeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return CodeInternal
}
