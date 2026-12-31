package problem

import (
	"fmt"
	"net/http"
)

type Field struct {
	Field  string `json:"field"`
	Detail string `json:"detail"`
}

type Current struct {
	Case       any `json:"current_case,omitempty"`
	Policy     any `json:"current_policy,omitempty"`
	Suspension any `json:"current_suspension,omitempty"`
	Role       any `json:"current_role,omitempty"`

	Organization any `json:"current_organization,omitempty"`
	Usage        any `json:"current_usage,omitempty"`
	Project      any `json:"current_project,omitempty"`
	Bucket       any `json:"current_bucket,omitempty"`
}

type Error struct {
	Status  int
	Code    string
	Detail  string
	Fields  []Field
	Notice  *string
	Current Current

	SignInMaxAge int
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Detail)
}

func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	return ok && other.Code == e.Code
}

func New(status int, code, detail string) *Error {
	return &Error{Status: status, Code: code, Detail: detail}
}

func Invalid(fields ...Field) *Error {
	return &Error{
		Status: http.StatusUnprocessableEntity,
		Code:   "validation_failed",
		Detail: "Some fields are not valid.",
		Fields: fields,
	}
}

func InvalidField(field, detail string) *Error {
	return Invalid(Field{Field: field, Detail: detail})
}

func NotFound(resource string) *Error {
	return New(http.StatusNotFound, "not_found", "This "+resource+" does not exist or you cannot access it.")
}

func Conflict(code, detail string) *Error {
	return New(http.StatusConflict, code, detail)
}

func Forbidden(code, detail string) *Error {
	return New(http.StatusForbidden, code, detail)
}
