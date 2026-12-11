package apperror

import "fmt"

type Kind string

const (
	BadRequest   Kind = "BAD_REQUEST"
	Validation   Kind = "VALIDATION"
	Unauthorized Kind = "UNAUTHORIZED"
	Forbidden    Kind = "FORBIDDEN"
	NotFound     Kind = "NOT_FOUND"
	Conflict     Kind = "CONFLICT"
	Internal     Kind = "INTERNAL"
	Unavailable  Kind = "UNAVAILABLE"
)

type Error struct {
	Kind    Kind
	Code    string
	Message string
	Details map[string]string
	Cause   error
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }
func (e *Error) Unwrap() error { return e.Cause }
func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}
func Wrap(kind Kind, code, message string, cause error) *Error {
	return &Error{Kind: kind, Code: code, Message: message, Cause: cause}
}
func Invalid(field, message string) *Error {
	return &Error{Kind: Validation, Code: "VALIDATION_ERROR", Message: "Validation failed", Details: map[string]string{field: message}}
}
func Missing(entity string) *Error {
	return New(NotFound, entity+"_NOT_FOUND", fmt.Sprintf("%s not found", entity))
}
func Denied() *Error       { return New(Unauthorized, "UNAUTHORIZED", "Authentication required") }
func AccessDenied() *Error { return New(Forbidden, "FORBIDDEN", "Access denied") }
