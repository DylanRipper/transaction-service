// Package apihelpers is a helper for API
package apihelpers

import (
	"fmt"
	"transaction-service/configs/constants"
	configjwt "transaction-service/configs/jwt"
	apierror "transaction-service/internal/infrastructure/errors"
	pkgerror "transaction-service/pkg/errors"

	"github.com/gin-gonic/gin"
)

func GetHeaderValue(ctx *gin.Context) (*configjwt.AllContextHeader, error) {
	allCtxValue, exist := ctx.Get(constants.KEY_ALL_CONTEXT)
	if !exist {
		return nil, pkgerror.NewError(apierror.MISSING_AUTH_HEADER, fmt.Errorf("context not found"))
	}

	val := allCtxValue.(configjwt.AllContextHeader)
	return &val, nil
}
