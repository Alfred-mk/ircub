package payments

import (
	"errors"
	"fmt"
)

type BusinessError struct {
	Code    string
	Message string
}

func (e *BusinessError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func businessError(code, message string) error {
	return &BusinessError{
		Code:    code,
		Message: message,
	}
}

func AsBusinessError(err error) (*BusinessError, bool) {
	var target *BusinessError

	ok := errors.As(err, &target)

	return target, ok
}
