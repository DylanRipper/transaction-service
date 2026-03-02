package routers

import (
	"net/http"
	"os"
	"transaction-service/configs/config"
	"transaction-service/configs/middleware"
	apicontrollers "transaction-service/internal/interface/controllers"
	pkgresponse "transaction-service/pkg/response"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func DefaultRoute(route *gin.RouterGroup) {

	route.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	route.GET("/", func(context *gin.Context) {
		context.JSON(200, struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}{
			Name:    os.Getenv("APP_NAME"),
			Version: os.Getenv("APP_VERSION"),
		})
	})
	route.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, "online!")
	})
}

func RegisterRoutes(
	ctrl apicontrollers.Controllers,
	g *gin.Engine,
	pkgResponse pkgresponse.IResponse,
	conf config.Configs,
) {

	baseRoute := g.Group("trx-srv/v1")
	baseRoute.Use(middleware.CORSMiddleware())
	baseRoute.Use(middleware.IsSuspiciousRequest(pkgResponse))
	DefaultRoute(baseRoute)

	// User
	{
		userApp := baseRoute.Group("/auth")
		userApp.POST("/create-user", ctrl.UserController.CreateUser)
		userApp.POST("/login", ctrl.UserController.Login)
	}

	// Wallet
	{
		walletApp := baseRoute.Group("/wallets")
		walletApp.Use(middleware.JWTTokenValidation(conf, pkgResponse))
		walletApp.POST("/", ctrl.WalletController.CreateWallet)
		walletApp.POST("/:id/topup", ctrl.WalletController.TopUp)
		walletApp.POST("/:id/pay", ctrl.WalletController.Payment)
		walletApp.POST("/transfer", ctrl.WalletController.Transfer)
		walletApp.POST("/:id/suspend", ctrl.WalletController.Suspend)
		walletApp.GET("/:id", ctrl.WalletController.GetWallet)
	}
}
