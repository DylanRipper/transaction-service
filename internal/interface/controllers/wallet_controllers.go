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
	IWalletController interface {
		CreateWallet(ctx *gin.Context)
		TopUp(ctx *gin.Context)
		Payment(ctx *gin.Context)
		Transfer(ctx *gin.Context)
		Suspend(ctx *gin.Context)
		GetWallet(ctx *gin.Context)
	}
	walletController struct {
		usecaseModule usecase.Usecases
		pkgresponse   pkgresponse.IResponse
	}
)

// CreateWallet implements IWalletController.
// @Title Create Wallet
// @Description Pembuatan wallet per currency
// @Tags Wallet
// @Param 	Authorization header string true "Authorization Token"
// @Param   data body request.CreateWalletRequest true "request create wallet"
// @Success 201 {object} interface{}
// @Failure 400 "Error"
// @Failure 422 "Error"
// @Failure 500 "Error"
// @router /trx-srv/v1/wallets [post]
func (c *walletController) CreateWallet(ctx *gin.Context) {
	var req request.CreateWalletRequest
	if err := req.Validate(ctx); err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	err := c.usecaseModule.WalletUsecase.CreateWallet(ctx, req)
	if err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	c.pkgresponse.HTTPSuccess(
		ctx,
		constants.RESPONSE_CREATED_SUCCESS,
		nil,
		nil,
		http.StatusCreated,
	)
}

// TopUp implements IWalletController.
// @Title TopUp Wallet
// @Description Tambah saldo ke wallet
// @Tags Wallet
// @Param 	Authorization header string true "Authorization Token"
// @Param   id path int true "Wallet ID"
// @Param   data body request.TopUpRequest true "request topup"
// @Success 200 {object} interface{}
// @Failure 400 "Error"
// @Failure 422 "Error"
// @Failure 500 "Error"
// @router /trx-srv/v1/wallets/{id}/topup [post]
func (c *walletController) TopUp(ctx *gin.Context) {
	var req request.TopUpRequest
	if err := req.Validate(ctx); err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	err := c.usecaseModule.WalletUsecase.TopUp(ctx, req)
	if err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	c.pkgresponse.HTTPSuccess(
		ctx,
		constants.RESPONSE_UPDATE_SUCCESS,
		nil,
		nil,
		http.StatusOK,
	)
}

// Payment implements IWalletController.
// @Title Payment
// @Description Pembayaran menggunakan saldo wallet
// @Tags Wallet
// @Param 	Authorization header string true "Authorization Token"
// @Param   id path int true "Wallet ID"
// @Param   data body request.PaymentRequest true "request payment"
// @Success 200 {object} interface{}
// @Failure 400 "Error"
// @Failure 422 "Error"
// @Failure 500 "Error"
// @router /trx-srv/v1/wallets/{id}/pay [post]
func (c *walletController) Payment(ctx *gin.Context) {
	var req request.PaymentRequest
	if err := req.Validate(ctx); err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	err := c.usecaseModule.WalletUsecase.Payment(ctx, req)
	if err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	c.pkgresponse.HTTPSuccess(
		ctx,
		constants.RESPONSE_UPDATE_SUCCESS,
		nil,
		nil,
		http.StatusOK,
	)
}

// Transfer implements IWalletController.
// @Title Transfer
// @Description Transfer antar wallet
// @Tags Wallet
// @Param 	Authorization header string true "Authorization Token"
// @Param   data body request.TransferRequest true "request transfer"
// @Success 200 {object} interface{}
// @Failure 400 "Error"
// @Failure 422 "Error"
// @Failure 500 "Error"
// @router /trx-srv/v1/wallets/transfer [post]
func (c *walletController) Transfer(ctx *gin.Context) {
	var req request.TransferRequest
	if err := req.Validate(ctx); err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	err := c.usecaseModule.WalletUsecase.Transfer(ctx, req)
	if err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	c.pkgresponse.HTTPSuccess(
		ctx,
		constants.RESPONSE_UPDATE_SUCCESS,
		nil,
		nil,
		http.StatusOK,
	)
}

// Suspend implements IWalletController.
// @Title Suspend Wallet
// @Description Menonaktifkan wallet
// @Tags Wallet
// @Param 	Authorization header string true "Authorization Token"
// @Param   id path int true "Wallet ID"
// @Success 200 {object} interface{}
// @Failure 400 "Error"
// @Failure 422 "Error"
// @Failure 500 "Error"
// @router /trx-srv/v1/wallets/{id}/suspend [post]
func (c *walletController) Suspend(ctx *gin.Context) {
	var req request.SuspendRequest
	if err := req.Validate(ctx); err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	err := c.usecaseModule.WalletUsecase.Suspend(ctx, req)
	if err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	c.pkgresponse.HTTPSuccess(
		ctx,
		constants.RESPONSE_UPDATE_SUCCESS,
		nil,
		nil,
		http.StatusOK,
	)
}

// GetWallet implements IWalletController.
// @Title Get Wallet Status
// @Description Mengambil informasi saldo dan currency
// @Tags Wallet
// @Param 	Authorization header string true "Authorization Token"
// @Param   id path int true "Wallet ID"
// @Success 200 {object} interface{}
// @Failure 400 "Error"
// @Failure 422 "Error"
// @Failure 500 "Error"
// @router /trx-srv/v1/wallets/{id} [get]
func (c *walletController) GetWallet(ctx *gin.Context) {
	var req request.GetWalletRequest
	if err := req.Validate(ctx); err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	res, err := c.usecaseModule.WalletUsecase.GetWallet(ctx, req)
	if err != nil {
		c.pkgresponse.HTTPError(ctx, err)
		return
	}

	c.pkgresponse.HTTPSuccess(
		ctx,
		constants.RESPONSE_GET_SUCCESS,
		response.TransformGetWalletResponse(res),
		nil,
		http.StatusOK,
	)
}

func NewWalletController(
	usecaseModule usecase.Usecases,
	pkgresponse pkgresponse.IResponse,
) IWalletController {
	return &walletController{
		usecaseModule: usecaseModule,
		pkgresponse:   pkgresponse,
	}
}
