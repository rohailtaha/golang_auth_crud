package validator

import (
	"reflect"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

// TODO: check if this is how we should initiate validator
var validate = validator.New(validator.WithRequiredStructEnabled())

func Init() {

	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		// skip if tag key says it should be ignored
		if name == "-" {
			return ""
		}
		return name
	})

	validate.RegisterValidation("rfc3339", validateRFC3339)
}

func validateRFC3339(fl validator.FieldLevel) bool {
	_, err := time.Parse(time.RFC3339, fl.Field().String())
	return err == nil
}

func ValidateStruct(data any) validator.ValidationErrors {
	err := validate.Struct(data)
	if err != nil {
		// TODO: what if casting is not possible?
		validationErrors := err.(validator.ValidationErrors)
		return validationErrors
	}

	return nil
}
