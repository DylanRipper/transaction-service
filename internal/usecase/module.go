package usecase

import (
	"transaction-service/configs/config"
	configjwt "transaction-service/configs/jwt"
	"transaction-service/internal/domain/repository"

	"github.com/sirupsen/logrus"
)

type (
	Usecases struct {
		UserUsecase   IUserUsecase
		WalletUsecase IWalletUsecase
	}
)

func RegisterUsecases(
	repoModule repository.RepositoryModule,
	logger *logrus.Logger,
	configs config.Configs,
	jwtConfig configjwt.IJWTConfig,
) Usecases {
	return Usecases{
		UserUsecase:   NewUserUsecase(repoModule, jwtConfig),
		WalletUsecase: NewWalletUsecase(repoModule),
	}
}
