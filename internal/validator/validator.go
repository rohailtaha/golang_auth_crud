package validator

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New(validator.WithRequiredStructEnabled())

func Init() {

	Validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		// skip if tag key says it should be ignored
		if name == "-" {
			return ""
		}
		return name
	})

}

func ValidateStruct(data any) validator.ValidationErrors {
	err := Validate.Struct(data)
	if err != nil {
		// TODO: what if casting is not possible?
		validationErrors := err.(validator.ValidationErrors)
		return validationErrors
	}

	return nil
}
