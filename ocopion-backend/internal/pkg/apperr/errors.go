package apperr

import "errors"

// ErrInvalidInput indicates that the input failed validation.
var ErrInvalidInput = errors.New("参数不合法")
