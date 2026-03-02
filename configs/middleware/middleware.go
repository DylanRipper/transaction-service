package middleware

import (
	"encoding/json"
	"fmt"
	"transaction-service/configs/config"
	configjwt "transaction-service/configs/jwt"
	apierror "transaction-service/internal/infrastructure/errors"
	apihelpers "transaction-service/internal/infrastructure/helpers"
	pkgerror "transaction-service/pkg/errors"
	pkgresponse "transaction-service/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func IsSuspiciousRequest(
	response pkgresponse.IResponse,
) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		var blacklist = []string{
			"' OR 1=1", "--", ";--", ";", "/*", "*/", "@@", "@",
			"char", "nchar", "varchar", "nvarchar",
			"alter", "begin", "cast", "create", "cursor",
			"declare", "delete", "drop", "end", "exec",
			"execute", "fetch", "insert", "kill", "open",
			"select", "sys", "sysobjects", "syscolumns",
			"table", "update",
		}

		for key, vals := range ctx.Request.URL.Query() {
			for _, val := range vals {
				if apihelpers.ContainString(blacklist, val) {
					commErr := pkgerror.NewError(apierror.SUSPICIOUS_REQUEST, fmt.Errorf("suspicious input in parameter %s", key))
					response.HTTPError(ctx, commErr)
					return
				}
			}
		}

		ctx.Header("Access-Control-Allow-Origin", "*")
		ctx.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		ctx.Header("Access-Control-Allow-Methods", "POST, HEAD, PATCH, OPTIONS, GET, PUT, DELETE")

		ctx.Next()
	}
}

func JWTTokenValidation(
	conf config.Configs,
	response pkgresponse.IResponse,
) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authorization := ctx.GetHeader("Authorization")
		if authorization == "" {
			response.HTTPError(
				ctx,
				pkgerror.NewError(apierror.MISSING_AUTH_HEADER, nil),
			)
			return
		}

		jwt := configjwt.NewJWTConfig(*conf.JwtConfig())
		claimContent, err := jwt.ValidateToken(authorization)
		if err != nil {
			response.HTTPError(
				ctx,
				pkgerror.NewError(apierror.INVALID_TOKEN, err),
			)
			return
		}

		if jwt.GetExpiredTime(claimContent) <= 0 {
			response.HTTPError(
				ctx,
				pkgerror.NewError(apierror.TOKEN_EXPIRED, nil),
			)
			return
		}

		var claimData configjwt.JWTContent
		claim := *claimContent
		claimDataContent := claim["iss"].(string)
		json.Unmarshal([]byte(claimDataContent), &claimData)

		allCtxData := configjwt.AllContextHeader{
			Username:   claimData.Username,
			Email:      claimData.Email,
			TokenClaim: &claimData,
		}

		requestID := uuid.NewString()
		ctx.Set("requestID", requestID)
		ctx.Set("tokenClaim", claimDataContent)
		ctx.Set("id", claimData.ID)
		ctx.Set("email", claimData.Email)
		ctx.Set("username", claimData.Username)
		ctx.Set("all_ctx", allCtxData)

		ctx.Next()
	}
}
