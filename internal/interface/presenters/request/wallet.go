package request

import (
	"strconv"
	apierror "transaction-service/internal/infrastructure/errors"
	apihelpers "transaction-service/internal/infrastructure/helpers"
	pkgerror "transaction-service/pkg/errors"

	"github.com/gin-gonic/gin"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

type CreateWalletRequest struct {
	Currency string `json:"currency"`
}

func (r *CreateWalletRequest) Validate(ctx *gin.Context) error {
	if err := ctx.ShouldBindJSON(&r); err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	if errValidate := validation.ValidateStruct(
		r,
		validation.Field(&r.Currency, validation.Required),
	); errValidate != nil {
		return pkgerror.NewError(apierror.INVALID_PAYLOAD_REQUEST, errValidate)
	}
	return nil
}

type TopUpRequest struct {
	WalletID       uint64          `json:"-"`
	Amount         decimal.Decimal `json:"amount"`
	IdempotencyKey string          `json:"idempotencyKey"` //untuk pencegahan double transaksi
}

func (r *TopUpRequest) Validate(ctx *gin.Context) error {
	if err := ctx.ShouldBindJSON(&r); err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	r.WalletID = id

	if errValidate := validation.ValidateStruct(
		r,
		validation.Field(&r.WalletID, validation.Required),
		validation.Field(&r.Amount, validation.Required, validation.By(apihelpers.CheckDecimal)),
		validation.Field(&r.IdempotencyKey, validation.Required),
	); errValidate != nil {
		return pkgerror.NewError(apierror.INVALID_PAYLOAD_REQUEST, errValidate)
	}
	return nil
}

type PaymentRequest struct {
	WalletID       uint64          `json:"-"`
	Amount         decimal.Decimal `json:"amount"`
	IdempotencyKey string          `json:"idempotencyKey"`
}

func (r *PaymentRequest) Validate(ctx *gin.Context) error {
	if err := ctx.ShouldBindJSON(&r); err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	r.WalletID = id

	if errValidate := validation.ValidateStruct(
		r,
		validation.Field(&r.WalletID, validation.Required),
		validation.Field(&r.Amount, validation.Required, validation.By(apihelpers.CheckDecimal)),
		validation.Field(&r.IdempotencyKey, validation.Required),
	); errValidate != nil {
		return pkgerror.NewError(apierror.INVALID_PAYLOAD_REQUEST, errValidate)
	}
	return nil
}

type TransferRequest struct {
	SourceWalletID    uint64          `json:"sourceWalletID"`
	RecipientWalletID uint64          `json:"recipientWalletID"`
	Amount            decimal.Decimal `json:"amount"`
	IdempotencyKey    string          `json:"idempotencyKey"`
}

func (r *TransferRequest) Validate(ctx *gin.Context) error {
	if err := ctx.ShouldBindJSON(&r); err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	if errValidate := validation.ValidateStruct(
		r,
		validation.Field(&r.SourceWalletID, validation.Required),
		validation.Field(&r.RecipientWalletID, validation.Required),
		validation.Field(&r.Amount, validation.Required, validation.By(apihelpers.CheckDecimal)),
		validation.Field(&r.IdempotencyKey, validation.Required),
	); errValidate != nil {
		return pkgerror.NewError(apierror.INVALID_PAYLOAD_REQUEST, errValidate)
	}
	return nil
}

type SuspendRequest struct {
	WalletID uint64
}

func (r *SuspendRequest) Validate(ctx *gin.Context) error {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	r.WalletID = id
	return nil
}

type GetWalletRequest struct {
	WalletID uint64
}

func (r *GetWalletRequest) Validate(ctx *gin.Context) error {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	r.WalletID = id
	return nil
}
