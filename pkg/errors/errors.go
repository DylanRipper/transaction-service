package pkgerror

import (
	"fmt"
	"net/http"
	"strings"

	ozzo_validation "github.com/go-ozzo/ozzo-validation/v4"
)

const UnknownError = "UNKNOWN_ERROR"

type ErrorRequest map[string]string

type (
	Error struct {
		ErrorCode     string       `json:"code"`
		HTTPCode      int          `json:"httpCode"`
		ClientMessage string       `json:"message"`
		ErrTrace      error        `json:"-"`
		ErrRequest    ErrorRequest `json:"errorRequest,omitempty"`
		Meta          *MetaError   `json:"meta,omitempty"`
	}
	MetaError struct {
		Timestamp string `json:"timestamp"`
		RequestID string `json:"requestId"`
	}
)

func (c Error) Error() string {
	return fmt.Sprintf("CommonError: %s.", c.ClientMessage)
}

func NewError(commonErrCode string, traceErrorMessage error) *Error {

	dictionaries := errorDicts.Errors[commonErrCode]

	// to check if error in not listed
	if dictionaries == nil {
		return &Error{
			ClientMessage: "Unknown error", // this unknown client message if the error not registered
			ErrorCode:     commonErrCode,
			HTTPCode:      http.StatusInternalServerError,
			ErrTrace:      traceErrorMessage,
		}
	}
	dictionaries.ErrTrace = traceErrorMessage

	return dictionaries
}

func NewErrorValidate(
	commonErrCode string,
	errMessage interface{},
) *Error {
	dictionaries := errorDicts.Errors[commonErrCode]

	// to check if error in not listed
	if dictionaries == nil {
		return &Error{
			ClientMessage: "Unknown error", // this unknown client message if the error not registered
			ErrorCode:     commonErrCode,
			HTTPCode:      http.StatusInternalServerError,
		}
	}
	if _err, ok := errMessage.(ozzo_validation.Errors); ok {
		dictionaries.ErrRequest = buildValidationError(_err)
	}

	return dictionaries
}

func buildValidationError(err error) ErrorRequest {
	var errors ErrorRequest = map[string]string{}

	errValidate := strings.Split(err.Error(), ";")
	for _, err := range errValidate {
		errPerField := strings.Split(err, ":")
		if len(errPerField[0]) <= 1 {
			errors["error"] = errPerField[0]
		} else {
			errors[strings.TrimSpace(errPerField[0])] = strings.TrimSpace(errPerField[1])
		}
	}

	return errors
}
