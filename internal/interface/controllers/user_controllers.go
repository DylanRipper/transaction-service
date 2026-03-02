package controllers

import (
	"net/http"
	"transaction-service/configs/constants"
	"transaction-service/internal/interface/presenters/request"
	"transaction-service/internal/interface/presenters/response"
	"transaction-service/internal/usecase"
	pkgresponse "transaction-service/pkg/response"

	"github.com/gin-gonic/gin"
)

type (
	IUserController interface {
		CreateUser(ctx *gin.Context)
		Login(ctx *gin.Context)
	}
	userController struct {
		usecaseModule usecase.Usecases
		pkgresponse   pkgresponse.IResponse
	}
)

// Create User implements IAuthController.
// @Title Create user
// @Description Untuk membuat akun user
// @Tags Auth
// @Param   data body request.CreateUserRequest true "request create user"
// @Success 200 {object} interface{}
// @Failure 403 "Error"
// @Failure 500 "Error"
// @router /trx-srv/v1/auth/create-user [post]
func (c *userController) CreateUser(ctx *gin.Context) {
	var req request.CreateUserRequest
	if err := req.Validate(ctx); err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	err := c.usecaseModule.UserUsecase.CreateUser(ctx, req)
	if err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	c.pkgresponse.HTTPSuccess(
		ctx,
		constants.RESPONSE_CREATED_SUCCESS,
		nil,
		nil,
		http.StatusOK,
	)
}

// Login implements IAuthController.
// @Title Login user
// @Description Untuk login
// @Tags Auth
// @Param   data body request.LoginRequest true "request login"
// @Success 200 {object} interface{}
// @Failure 403 "Error"
// @Failure 500 "Error"
// @router /trx-srv/v1/auth/login [post]
func (c *userController) Login(ctx *gin.Context) {
	var req request.LoginRequest
	if err := req.Validate(ctx); err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	loginResp, err := c.usecaseModule.UserUsecase.LoginUser(ctx, req)
	if err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	c.pkgresponse.HTTPSuccess(
		ctx,
		constants.RESPONSE_LOGIN_SUCCESS,
		response.TransformAuthResponse(loginResp),
		nil,
		http.StatusOK,
	)
}

func NewUserController(
	usecaseModule usecase.Usecases,
	pkgresponse pkgresponse.IResponse,
) IUserController {
	return &userController{
		usecaseModule: usecaseModule,
		pkgresponse:   pkgresponse,
	}
}
