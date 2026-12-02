package apperr

import "errors"

// ErrInvalidInput indicates that the input failed validation.
var ErrInvalidInput = errors.New("参数不合法")

// FieldError describes a validation failure for a request field.
type FieldError struct {
	Field  string
	Reason string
}

func (e *FieldError) Error() string {
	return e.Field + "：" + e.Reason
}

func (e *FieldError) Unwrap() error {
	return ErrInvalidInput
}
