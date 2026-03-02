package rest

import (
	"fmt"
	"log"
	"net/http"
	"transaction-service/configs/config"
	"transaction-service/configs/database"
	configjwt "transaction-service/configs/jwt"
	"transaction-service/internal/domain/repository"
	"transaction-service/internal/interface/controllers"
	"transaction-service/internal/usecase"
	pkgresponse "transaction-service/pkg/response"
	"transaction-service/rest/routers"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Server struct {
	httpServer *http.Server
}

func New(
	server *gin.Engine,
	configs config.Configs,
	dbConn *database.ConnDB,
	logger *logrus.Logger,
) *Server {
	var (
		jwt         = configjwt.NewJWTConfig(*configs.JwtConfig())
		pkgResponse = pkgresponse.New(logger)
		repoModule  = repository.NewRepositoryModule(
			dbConn,
		)
		apiUsecase = usecase.RegisterUsecases(
			repoModule,
			logger,
			configs,
			jwt,
		)
		apiControllers = controllers.RegisterControllers(
			pkgResponse,
			apiUsecase,
		)
	)

	routers.RegisterRoutes(
		apiControllers,
		server,
		pkgResponse,
		configs,
	)

	serv := Server{
		httpServer: &http.Server{
			Addr:    fmt.Sprintf(":%s", configs.AppConfig().AppPort()),
			Handler: server.Handler(),
		},
	}

	return &serv
}

func (s *Server) Start() {
	// service connections
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %s\n", err)
	}
}
