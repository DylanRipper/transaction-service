package errors

import (
	"net/http"
	pkgerror "transaction-service/pkg/errors"
)

const (
	// this section is used for error on handler api request
	REQUEST_TIME_OUT                = "TRX-SRV-40001"
	ERROR_VALIDATE_ENUM_VALUE       = "TRX-SRV-40002"
	ERROR_VALIDATE_PARSE_DATE_VALUE = "TRX-SRV-40003"
	ERROR_VALIDATE_PARSE_VALUE      = "TRX-SRV-40004"
	INVALID_PAYLOAD_REQUEST         = "TRX-SRV-40005"
	INVALID_DECODE_PAYLOAD_REQUEST  = "TRX-SRV-40006"
	MISSING_DEVICE_ID               = "TRX-SRV-40007"
	DEVICE_ID_TOO_LONG              = "TRX-SRV-40008"
	SUSPICIOUS_REQUEST              = "TRX-SRV-40009"
	MISSING_AUTH_HEADER             = "TRX-SRV-40010"
	INVALID_AUTHENTICATION_TYPE     = "TRX-SRV-40011"
	MISSMATCH_DEVICE_ID             = "TRX-SRV-40012"
	MISSMATCH_PLATFORM              = "TRX-SRV-40013"
	INVALID_TOKEN                   = "TRX-SRV-40014"
	TOKEN_EXPIRED                   = "TRX-SRV-40015"
)

func InterfaceErrorDicts() map[string]*pkgerror.Error {
	return map[string]*pkgerror.Error{
		REQUEST_TIME_OUT: {
			ClientMessage: "Request timeout reach limit",
			ErrorCode:     REQUEST_TIME_OUT,
			HTTPCode:      http.StatusRequestTimeout,
		},
		ERROR_VALIDATE_ENUM_VALUE: {
			ClientMessage: "Invalid value",
			ErrorCode:     ERROR_VALIDATE_ENUM_VALUE,
			HTTPCode:      http.StatusRequestTimeout,
		},
		ERROR_VALIDATE_PARSE_DATE_VALUE: {
			ClientMessage: "Invalid value",
			ErrorCode:     ERROR_VALIDATE_PARSE_DATE_VALUE,
			HTTPCode:      http.StatusRequestTimeout,
		},
		ERROR_VALIDATE_PARSE_VALUE: {
			ClientMessage: "Invalid value",
			ErrorCode:     ERROR_VALIDATE_PARSE_VALUE,
			HTTPCode:      http.StatusRequestTimeout,
		},
		INVALID_PAYLOAD_REQUEST: {
			ClientMessage: "Data yang dikirim tidak sesuai",
			ErrorCode:     INVALID_PAYLOAD_REQUEST,
			HTTPCode:      http.StatusBadRequest,
		},
		INVALID_DECODE_PAYLOAD_REQUEST: {
			ClientMessage: "Gagal decode pada data yang dikirim",
			ErrorCode:     INVALID_DECODE_PAYLOAD_REQUEST,
			HTTPCode:      http.StatusBadRequest,
		},

		MISSING_DEVICE_ID: {
			ClientMessage: "X-Device-ID is required",
			ErrorCode:     MISSING_DEVICE_ID,
			HTTPCode:      http.StatusForbidden,
		},
		DEVICE_ID_TOO_LONG: {
			ClientMessage: "X-Device-ID is too long",
			ErrorCode:     DEVICE_ID_TOO_LONG,
			HTTPCode:      http.StatusBadRequest,
		},
		SUSPICIOUS_REQUEST: {
			ClientMessage: "Suspicious Request",
			ErrorCode:     SUSPICIOUS_REQUEST,
			HTTPCode:      http.StatusBadRequest,
		},
		MISSING_AUTH_HEADER: {
			ClientMessage: "Missing authentication header",
			ErrorCode:     MISSING_AUTH_HEADER,
			HTTPCode:      http.StatusUnauthorized,
		},
		INVALID_AUTHENTICATION_TYPE: {
			ClientMessage: "Invalid authentication type",
			ErrorCode:     INVALID_AUTHENTICATION_TYPE,
			HTTPCode:      http.StatusUnauthorized,
		},
		MISSMATCH_DEVICE_ID: {
			ClientMessage: "Perangkat yang digunakan tidak sesuai dengan otentikasi yang di kirim.",
			ErrorCode:     MISSMATCH_DEVICE_ID,
			HTTPCode:      http.StatusForbidden,
		},
		MISSMATCH_PLATFORM: {
			ClientMessage: "Platform tidak sesuai",
			ErrorCode:     MISSMATCH_PLATFORM,
			HTTPCode:      http.StatusForbidden,
		},
		INVALID_TOKEN: {
			ClientMessage: "Otentikasi gagal. Token yang dikirim tidak sesuai ",
			ErrorCode:     INVALID_TOKEN,
			HTTPCode:      http.StatusUnauthorized,
		},
		TOKEN_EXPIRED: {
			ClientMessage: "Otentikasi gagal. Sesi telah selesai",
			ErrorCode:     TOKEN_EXPIRED,
			HTTPCode:      http.StatusUnauthorized,
		},
	}
}
