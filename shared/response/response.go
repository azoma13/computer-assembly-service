package response

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

// StatusResponse — тип, представляющий статус ответа сервера.
type StatusResponse string

const (
	StatusOK            StatusResponse = "OK"            // Статус: ОК
	StatusAlreadyExists StatusResponse = "AlreadyExists" // Статус: Уже существует
	StatusNotFound      StatusResponse = "NotFound"      // Статус: Не найден
	StatusBadRequest    StatusResponse = "BadRequest"    // Статус: Неверный запрос
	StatusError         StatusResponse = "Error"         // Статус: Ошибка
)

// Response - структура описывающая ответ сервера.
type Response struct {
	Status  StatusResponse `json:"status"`            // Статус ответа
	Error   string         `json:"error,omitempty"`   // Сообщение об ошибке
	Message string         `json:"message,omitempty"` // Сообщение в ответе
}

var (
	validate     *validator.Validate // единственный инстанс валидатора на приложение
	validateOnce sync.Once           // защита от повторной инициализации валидатора

	phoneRe = regexp.MustCompile(`^\+\d{11}$`) // регулярное выражение для проверки номера телефона в формате +7XXXXXXXXXX
	latinRe = regexp.MustCompile(`[A-Za-z]`)   // регулярное выражение для проверки наличия латинских букв
)

// OK - ответ со статусом OK
func OK() Response {
	return Response{Status: StatusOK}
}

// OkWithMessage - ответ ОК с сообщением
func OkWithMessage(msg string) Response {
	return Response{Status: StatusOK, Message: msg}
}

// ErrorWithMessage - ответ с ошибкой и сообщением
func ErrorWithMessage(err, msg string) Response {
	return Response{Status: StatusError, Error: err, Message: msg}
}

// ErrorWithStatus - ответ с ошибкой
func ErrorWithStatus(status StatusResponse, err string) Response {
	return Response{Status: status, Error: err}
}

// ErrorWithStatusAndMessage - ответ с ошибкой, статусом и сообщением
func ErrorWithStatusAndMessage(status StatusResponse, err, msg string) Response {
	return Response{Status: status, Error: err, Message: msg}
}

// ErrorWithStatusAndMessages - ответ с ошибкой, статусом и сообщениями
func ErrorWithStatusAndMessages(status StatusResponse, err string, msgs []string) Response {
	return Response{Status: status, Error: err, Message: strings.Join(msgs, ", ")}
}

// ValidationErrorWithMessages - ответ с ошибкой валидации и сообщениями
func ValidationErrorWithMessages(err string, msgs []string) Response {
	return Response{Status: StatusBadRequest, Error: err, Message: strings.Join(msgs, ", ")}
}

// Error - ответ с ошибкой Error
func Error(err string) Response { return ErrorWithStatus(StatusError, err) }

// NotFound - ответ со статусом NotFound.
func NotFound(err string) Response { return ErrorWithStatus(StatusNotFound, err) }

// AlreadyExists - ответ со статусом AlreadyExists.
func AlreadyExists(err string) Response { return ErrorWithStatus(StatusAlreadyExists, err) }

// BadRequest - ответ со статусом BadRequest.
func BadRequest(err string) Response { return ErrorWithStatus(StatusBadRequest, err) }

// HTTPStatus возвращает HTTP-код, соответствующий статусу ответа.
func (s StatusResponse) HTTPStatus() int {
	switch s {
	case StatusOK:
		return http.StatusOK
	case StatusAlreadyExists:
		return http.StatusConflict
	case StatusNotFound:
		return http.StatusNotFound
	default:
		return http.StatusBadRequest
	}
}

// Write записывает ответ в http.ResponseWriter в виде JSON с соответствующим HTTP-кодом.
func (r Response) Write(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(r.Status.HTTPStatus())
	_ = json.NewEncoder(w).Encode(r)
}

// Validator - единственный инстанс валидатора на приложение.
func Validator() *validator.Validate {
	validateOnce.Do(func() {
		validate = validator.New()

		// в сообщениях используем json-имена полей
		validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "" || name == "-" {
				return fld.Name
			}
			return name
		})

		// кастомные теги,
		_ = validate.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
			return phoneRe.MatchString(fl.Field().String())
		})
		_ = validate.RegisterValidation("no_latin", func(fl validator.FieldLevel) bool {
			return !latinRe.MatchString(fl.Field().String())
		})
	})
	return validate
}

// ValidateRequest валидирует структуру запроса.
// Возвращает nil либо ошибку (для ошибок валидации - validator.ValidationErrors).
func ValidateRequest(req any) error {
	return Validator().Struct(req)
}

// Validate проверяет структуру запроса и возвращает Response с ошибкой валидации, если она есть.
// Возвращает Response и булевый флаг, указывающий, была ли ошибка валидации.
func Validate(req any) (Response, bool) {
	err := ValidateRequest(req)
	if err == nil {
		return Response{}, false
	}
	var errs validator.ValidationErrors
	if errors.As(err, &errs) {
		return ValidationError(errs), true
	}
	// напр. *validator.InvalidValidationError или другие ошибки
	return ErrorWithStatus(StatusBadRequest, err.Error()), true
}

// ValidationError формирует Response с ошибкой валидации на основе validator.ValidationErrors.
// Возвращает Response с соответствующим статусом и сообщениями об ошибках.
func ValidationError(errs validator.ValidationErrors) Response {
	if len(errs) == 0 {
		return ErrorWithStatus(StatusBadRequest, "Validation error: empty request")
	}

	errMsgs := make([]string, 0, len(errs))
	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errMsgs = append(errMsgs, fmt.Sprintf("Field %s is required", err.Field()))
		case "gte":
			errMsgs = append(errMsgs, fmt.Sprintf("Field %s must be at least %s", err.Field(), err.Param()))
		case "lte":
			errMsgs = append(errMsgs, fmt.Sprintf("Field %s must be no more than %s", err.Field(), err.Param()))
		case "url":
			errMsgs = append(errMsgs, fmt.Sprintf("Field %s is not a valid URL", err.Field()))
		case "email":
			errMsgs = append(errMsgs, fmt.Sprintf("Field %s is not a valid email", err.Field()))
		case "phone":
			errMsgs = append(errMsgs, fmt.Sprintf("Field %s must start with '+' and contain 11 digits", err.Field()))
		case "eqfield":
			errMsgs = append(errMsgs, fmt.Sprintf("Field %s must be equal to field %s", err.Field(), err.Param()))
		case "no_latin":
			errMsgs = append(errMsgs, fmt.Sprintf("Field %s must not contain Latin letters", err.Field()))
		default:
			errMsgs = append(errMsgs, fmt.Sprintf("Field %s is invalid", err.Field()))
		}
	}

	return Response{
		Status: StatusBadRequest,
		Error:  fmt.Sprintf("Validation error: %s", strings.Join(errMsgs, ", ")),
	}

}
