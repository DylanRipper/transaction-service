package request

import (
	apierror "transaction-service/internal/infrastructure/errors"
	pkgerror "transaction-service/pkg/errors"

	"github.com/gin-gonic/gin"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

func (r *CreateUserRequest) Validate(ctx *gin.Context) error {
	if err := ctx.ShouldBind(&r); err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	if errValidate := validation.ValidateStruct(
		r,
		validation.Field(&r.Username, validation.Required),
		validation.Field(&r.Password, validation.Required),
		validation.Field(&r.Email, validation.Required),
	); errValidate != nil {
		return pkgerror.NewError(apierror.INVALID_PAYLOAD_REQUEST, errValidate)
	}
	return nil
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (r *LoginRequest) Validate(ctx *gin.Context) error {
	if err := ctx.ShouldBind(&r); err != nil {
		return pkgerror.NewError(apierror.INVALID_DECODE_PAYLOAD_REQUEST, err)
	}

	if errValidate := validation.ValidateStruct(
		r,
		validation.Field(&r.Username, validation.Required),
		validation.Field(&r.Password, validation.Required),
	); errValidate != nil {
		return pkgerror.NewError(apierror.INVALID_PAYLOAD_REQUEST, errValidate)
	}
	return nil
}
