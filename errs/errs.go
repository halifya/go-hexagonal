package errs

import "net/http"

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e AppError) Error() string {
	return e.Message
}

func NewAppError(code int, message string) AppError {
	return AppError{Code: code, Message: message}
}

func ErrNotFoundError(message string) AppError {
	return NewAppError(http.StatusNotFound, message)
}

func ErrInternalServerError() AppError {
	return NewAppError(http.StatusInternalServerError, "Unexpected error")
}

func NewValidationError(message string) AppError {
	return AppError{Code: http.StatusUnprocessableEntity, Message: message}
}
