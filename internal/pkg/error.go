package pkg

import "net/http"

// AppError is the single error shape crossing layer boundaries. Code is stable and
// machine-readable, Message is what the caller reads, Err stays internal.
type AppError struct {
	Code       string   `json:"code"`
	Message    string   `json:"-"`
	Details    []string `json:"details,omitempty"`
	StatusCode int      `json:"-"`
	Err        error    `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}
	return e.Code
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewError(code, message string, statusCode int, err error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Err:        err,
	}
}

func NewValidationError(details []string) *AppError {
	appErr := NewError(CodeValidationError, MsgValidationError, http.StatusUnprocessableEntity, nil)
	appErr.Details = details
	return appErr
}

func NewBadRequestError(message string, err error) *AppError {
	return NewError(CodeBadRequest, message, http.StatusBadRequest, err)
}

func NewNotFoundError(message string, err error) *AppError {
	return NewError(CodeNotFound, message, http.StatusNotFound, err)
}

func NewConflictError(message string, err error) *AppError {
	return NewError(CodeConflict, message, http.StatusConflict, err)
}

// NewDatabaseError hides the driver error from the caller and keeps it for the log.
func NewDatabaseError(err error) *AppError {
	return NewError(CodeInternalError, MsgInternalError, http.StatusInternalServerError, err)
}
