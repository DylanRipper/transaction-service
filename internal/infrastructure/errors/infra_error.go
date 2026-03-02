package errors

import (
	"net/http"
	pkgerror "transaction-service/pkg/errors"
)

const (
	// this section is used for error on service infrastructure
	DEVICE_ID_REQUIRED        = "TRX-SRV-30001"
	FAILED_GET_CONTEXT_VALUE  = "TRX-SRV-30002"
	FAILED_DECODE_JSON        = "TRX-SRV-30003"
	FAILED_ENCRYPT_DATA       = "TRX-SRV-30004"
	FAILED_DECRYPT_DATA       = "TRX-SRV-30005"
	TOKEN_INVALID_SIGN_METHOD = "TRX-SRV-30006"
	FAILED_PARSING_TOKEN      = "TRX-SRV-30007"
	TOKEN_INVALID             = "TRX-SRV-30008"
	FAILED_SIGN_TOKEN         = "TRX-SRV-30009"
)

func InfraErrorDicts() map[string]*pkgerror.Error {
	return map[string]*pkgerror.Error{
		DEVICE_ID_REQUIRED: {
			ClientMessage: "Device ID required",
			ErrorCode:     DEVICE_ID_REQUIRED,
			HTTPCode:      http.StatusBadRequest,
		},
		FAILED_GET_CONTEXT_VALUE: {
			ClientMessage: "Something wrong when get context data",
			ErrorCode:     FAILED_GET_CONTEXT_VALUE,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		FAILED_DECODE_JSON: {
			ClientMessage: "Failed when decode",
			ErrorCode:     FAILED_DECODE_JSON,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		FAILED_ENCRYPT_DATA: {
			ClientMessage: "Failed to encrypt data",
			ErrorCode:     FAILED_ENCRYPT_DATA,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		FAILED_DECRYPT_DATA: {
			ClientMessage: "Failed to decrypt data",
			ErrorCode:     FAILED_DECRYPT_DATA,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		TOKEN_INVALID_SIGN_METHOD: {
			ClientMessage: "Otentikasi key tidak sesuai",
			ErrorCode:     TOKEN_INVALID_SIGN_METHOD,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		FAILED_PARSING_TOKEN: {
			ClientMessage: "Otentikasi gagal. Token tidak sesuai",
			ErrorCode:     FAILED_PARSING_TOKEN,
			HTTPCode:      http.StatusUnauthorized,
		},
		TOKEN_INVALID: {
			ClientMessage: "Otentikasi gagal. Token yang dikirim tidak valid",
			ErrorCode:     TOKEN_INVALID,
			HTTPCode:      http.StatusUnauthorized,
		},
		FAILED_SIGN_TOKEN: {
			ClientMessage: "Otentikasi gagal. Token gagal sign",
			ErrorCode:     FAILED_PARSING_TOKEN,
			HTTPCode:      http.StatusUnauthorized,
		},
	}
}
