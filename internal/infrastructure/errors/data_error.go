package errors

import (
	"net/http"
	pkgerror "transaction-service/pkg/errors"
)

const (
	// this section is used when database communication got error
	REPOSITORY_GET_ERROR       = "TRX-SRV-20001"
	REPOSITORY_SAVE_ERROR      = "TRX-SRV-20002"
	REPOSITORY_UPDATE_ERROR    = "TRX-SRV-20003"
	REPOSITORY_DATA_NOT_FOUND  = "TRX-SRV-20004"
	ERROR_DUPLICATE_VALUE      = "TRX-SRV-20005"
	REPOSITORY_GET_ERROR_BY_DB = "TRX-SRV-20006"

	// this section is used to error collection/data empty
	DATA_WALLET_IS_EXIST         = "TRX-SRV-22001"
	INVALID_TOPUP_AMOUNT         = "TRX-SRV-22002"
	INVALID_PAYMENT_AMOUNT       = "TRX-SRV-22003"
	SUSPENDED_WALLET             = "TRX-SRV-22004"
	WALLET_NOT_FOUND             = "TRX-SRV-22005"
	INSUFFICIENT_BALANCE         = "TRX-SRV-22006"
	INVALID_SAME_WALLET_TRANSFER = "TRX-SRV-22007"
	SOURCE_WALLET_NOT_FOUND      = "TRX-SRV-22008"
	RECIPIENT_WALLET_NOT_FOUND   = "TRX-SRV-22009"
	CURRENCY_MISMATCH            = "TRX-SRV-22010"
	SUSPENDED_SOURCE_WALLET      = "TRX-SRV-22011"
	SUSPENDED_RECIPIENT_WALLET   = "TRX-SRV-22012"
)

func DataErrorDicts() map[string]*pkgerror.Error {
	return map[string]*pkgerror.Error{

		// this section is used when database communication got error
		REPOSITORY_GET_ERROR: {
			ClientMessage: "Something wrong when get data",
			ErrorCode:     REPOSITORY_GET_ERROR,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		REPOSITORY_SAVE_ERROR: {
			ClientMessage: "Something wrong when save data",
			ErrorCode:     REPOSITORY_SAVE_ERROR,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		REPOSITORY_UPDATE_ERROR: {
			ClientMessage: "Something wrong when update data",
			ErrorCode:     REPOSITORY_UPDATE_ERROR,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		ERROR_DUPLICATE_VALUE: {
			ClientMessage: "Data is duplate",
			ErrorCode:     ERROR_DUPLICATE_VALUE,
			HTTPCode:      http.StatusConflict,
		},
		REPOSITORY_DATA_NOT_FOUND: {
			ClientMessage: "Data not found",
			ErrorCode:     REPOSITORY_DATA_NOT_FOUND,
			HTTPCode:      http.StatusNotFound,
		},
		REPOSITORY_GET_ERROR_BY_DB: {
			ClientMessage: "Something wrong when update data, please try again ",
			ErrorCode:     REPOSITORY_GET_ERROR_BY_DB,
			HTTPCode:      http.StatusUnprocessableEntity,
		},

		// this section is used to error collection/data empty
		DATA_WALLET_IS_EXIST: {
			ClientMessage: "This currency has been exist",
			ErrorCode:     DATA_WALLET_IS_EXIST,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		INVALID_TOPUP_AMOUNT: {
			ClientMessage: "Topup amount must be greater than zero",
			ErrorCode:     INVALID_TOPUP_AMOUNT,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		INVALID_PAYMENT_AMOUNT: {
			ClientMessage: "Payment amount must be greater than 0.01",
			ErrorCode:     INVALID_PAYMENT_AMOUNT,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		SUSPENDED_WALLET: {
			ClientMessage: "Wallet has been suspended",
			ErrorCode:     SUSPENDED_WALLET,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		WALLET_NOT_FOUND: {
			ClientMessage: "Wallet not found",
			ErrorCode:     WALLET_NOT_FOUND,
			HTTPCode:      http.StatusNotFound,
		},
		INSUFFICIENT_BALANCE: {
			ClientMessage: "Balance is insufficient",
			ErrorCode:     INSUFFICIENT_BALANCE,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		INVALID_SAME_WALLET_TRANSFER: {
			ClientMessage: "Cannot transfer to the same wallet",
			ErrorCode:     INVALID_SAME_WALLET_TRANSFER,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		SOURCE_WALLET_NOT_FOUND: {
			ClientMessage: "Source wallet not found",
			ErrorCode:     SOURCE_WALLET_NOT_FOUND,
			HTTPCode:      http.StatusNotFound,
		},
		RECIPIENT_WALLET_NOT_FOUND: {
			ClientMessage: "Recipient wallet not found",
			ErrorCode:     RECIPIENT_WALLET_NOT_FOUND,
			HTTPCode:      http.StatusNotFound,
		},
		CURRENCY_MISMATCH: {
			ClientMessage: "Currency mismatch",
			ErrorCode:     CURRENCY_MISMATCH,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		SUSPENDED_SOURCE_WALLET: {
			ClientMessage: "Source wallet suspended",
			ErrorCode:     SUSPENDED_SOURCE_WALLET,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
		SUSPENDED_RECIPIENT_WALLET: {
			ClientMessage: "Recipient wallet suspended",
			ErrorCode:     SUSPENDED_RECIPIENT_WALLET,
			HTTPCode:      http.StatusUnprocessableEntity,
		},
	}
}
