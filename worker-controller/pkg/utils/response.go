package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func SuccessResponse(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func ErrorResponse(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, Response{
		Success: false,
		Error:   message,
	})
}

func PrettyPrint(v interface{}) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	println(string(b))
}

func BindJSON(c *gin.Context, obj interface{}) error {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(obj); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "Invalid JSON format: "+err.Error())
		return err
	}

	if err := validate.Struct(obj); err != nil {
		var validationErrs validator.ValidationErrors
		if errors.As(err, &validationErrs) {
			ErrorResponse(c, http.StatusBadRequest, formatValidationError(obj, validationErrs[0]))
			return err
		}
		ErrorResponse(c, http.StatusBadRequest, "Validation failed")
		return err
	}

	return nil
}

func formatValidationError(obj interface{}, fieldErr validator.FieldError) string {
	fieldName := jsonFieldName(obj, fieldErr.StructField())
	switch fieldErr.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fieldName)
	case "email":
		return fmt.Sprintf("%s must be a valid email", fieldName)
	case "min":
		return fmt.Sprintf("%s must be at least %s", fieldName, fieldErr.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s", fieldName, fieldErr.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of [%s]", fieldName, fieldErr.Param())
	default:
		return fmt.Sprintf("%s is invalid", fieldName)
	}
}

func jsonFieldName(obj interface{}, structField string) string {
	t := reflect.TypeOf(obj)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return strings.ToLower(structField)
	}

	field, ok := t.FieldByName(structField)
	if !ok {
		return strings.ToLower(structField)
	}

	jsonTag := field.Tag.Get("json")
	if jsonTag == "" {
		return strings.ToLower(structField)
	}
	parts := strings.Split(jsonTag, ",")
	if len(parts) == 0 || parts[0] == "" || parts[0] == "-" {
		return strings.ToLower(structField)
	}
	return parts[0]
}
