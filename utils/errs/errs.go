package errs

import "fmt"

// AppError wraps a domain/infra error with an HTTP status code.
type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

// New creates an AppError. Pass an optional underlying error as the third argument.
func New(code int, message string, err ...error) *AppError {
	a := &AppError{Code: code, Message: message}
	if len(err) > 0 {
		a.Err = err[0]
	}
	return a
}
