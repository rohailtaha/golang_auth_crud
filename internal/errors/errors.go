package errors

type AppError struct {
	StatusCode int
	Code       string
	Message    string
	Err        error
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(code int, message string, err error, codeString string) *AppError {
	return &AppError{
		StatusCode: code,
		Code:       codeString,
		Message:    message,
		Err:        err,
	}
}
