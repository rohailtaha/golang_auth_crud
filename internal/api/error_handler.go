package api

import (
	"encoding/json"
	_errors "errors"
	"fmt"
	"net/http"
	"rohail/auth/internal/errors"

	"github.com/go-playground/validator/v10"
)

type httpError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

// TODO: remove this if not used anywhere
func SendHTTPErrorResponse(w http.ResponseWriter, err error) {
	var appErr *errors.AppError

	w.Header().Set("Content-Type", "application/json")

	if _errors.As(err, &appErr) {
		_httpError := httpError{
			Code:    appErr.Code,
			Message: appErr.Message,
		}

		w.WriteHeader(appErr.StatusCode)
		json.NewEncoder(w).Encode(map[string]httpError{"error": _httpError})
		return
	}

	_httpError := httpError{
		Message: "An unkown error occured. Please contact support",
	}

	json.NewEncoder(w).Encode(map[string]httpError{"error": _httpError})
}

func SendJsonErrorResponse(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_httpError := httpError{
		Message: message,
	}
	// should we handle error returned from Encode?
	json.NewEncoder(w).Encode(map[string]httpError{"error": _httpError})
}

func SendServerErrorReponse(w http.ResponseWriter) {
	type HTTPError struct {
		Code    string `json:"code,omitempty"`
		Message string `json:"message"`
	}

	_httpError := httpError{
		Code:    "internal_server_error",
		Message: "An unexpected error occured on our end. Please contact support.",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]httpError{"error": _httpError})
}

func SendValidationErrorResponse(w http.ResponseWriter, validationErrors validator.ValidationErrors) {

	type ValidationError struct {
		Message string              `json:"message"`
		Fields  map[string][]string `json:"fields"`
	}

	var fieldErrors = map[string][]string{}

	for _, fieldError := range validationErrors {
		fieldErrors[fieldError.Field()] = []string{getValidationErrorMessageForField(fieldError)}
	}

	validationError := ValidationError{
		Message: "Validation error.",
		Fields:  fieldErrors,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	// should we handle error returned from Encode?
	json.NewEncoder(w).Encode(map[string]ValidationError{"error": validationError})
}

func getValidationErrorMessageForField(fieldError validator.FieldError) string {
	tag := fieldError.Tag()
	errorMsg := ""

	switch tag {
	case "min":
		errorMsg = fmt.Sprintf("%s must be at least %s characters long.", fieldError.Field(), fieldError.Param())
	case "max":
		errorMsg = fmt.Sprintf("%s can not be longer than %s characters.", fieldError.Field(), fieldError.Param())
	case "required":
		errorMsg = fmt.Sprintf("%s is required.", fieldError.Field())
	case "email":
		errorMsg = "Email is in invalid format."
	case "rfc3339":
		errorMsg = fmt.Sprintf("Invalid date string for %s field.", fieldError.Field())
	default:
		errorMsg = fieldError.Error()
	}

	return errorMsg
}
