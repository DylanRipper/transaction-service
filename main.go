package main

import (
	"os"
	"transaction-service/configs/config"
	"transaction-service/configs/database"
	"transaction-service/configs/log"
	_ "transaction-service/docs"
	apihelpers "transaction-service/internal/infrastructure/helpers"
	pkgerror "transaction-service/pkg/errors"
	"transaction-service/rest"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

//	@title			API Transaction Service
//	@version		1.0.0
//	@description	This is a API for Transaction Service
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

//	@securityDefinitions.basic	BasicAuth

// @externalDocs.description	OpenAPI
// @externalDocs.url			https://swagger.io/resources/open-api/

func main() {

	conf := config.LoadConfig()
	logger := logrus.New()

	log.InitLogger(*conf.LogConfig())
	os.Setenv("ID", "Asia/Jakarta")

	connDB, err := database.NewConnectionManager(*conf).Connect()
	if err != nil {
		panic(err)
	}

	pkgerror.RegisterDicts(
		apihelpers.PopulateErrorDicts(),
	)

	ginServer := gin.Default()
	ginServer.Use(gin.Recovery())

	rest.New(
		ginServer,
		*conf,
		connDB,
		logger,
	).Start()
}
