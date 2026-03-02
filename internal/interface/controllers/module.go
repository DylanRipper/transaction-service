package controllers

import (
	"transaction-service/internal/usecase"
	pkgresponse "transaction-service/pkg/response"
)

type (
	Controllers struct {
		UserController   IUserController
		WalletController IWalletController
	}
)

func RegisterControllers(
	pkgResponse pkgresponse.IResponse,
	usecases usecase.Usecases,
) Controllers {
	return Controllers{
		UserController:   NewUserController(usecases, pkgResponse),
		WalletController: NewWalletController(usecases, pkgResponse),
	}
}
