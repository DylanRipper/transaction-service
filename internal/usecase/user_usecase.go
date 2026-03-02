package usecase

import (
	"encoding/json"
	"time"
	configjwt "transaction-service/configs/jwt"
	contentjwt "transaction-service/configs/jwt/content"
	"transaction-service/internal/domain/entities"
	"transaction-service/internal/domain/repository"
	"transaction-service/internal/infrastructure/errors"
	"transaction-service/internal/interface/presenters/request"
	pkgerror "transaction-service/pkg/errors"

	"github.com/gin-gonic/gin"
)

type IUserUsecase interface {
	CreateUser(ctx *gin.Context, req request.CreateUserRequest) error
	LoginUser(ctx *gin.Context, req request.LoginRequest) (*contentjwt.AuthAccessToken, error)
}

type userUsecase struct {
	userRepo   repository.IUserRepository
	walletRepo repository.IWalletRepository
	jwtConfig  configjwt.IJWTConfig
}

func (u *userUsecase) CreateUser(ctx *gin.Context, req request.CreateUserRequest) error {
	en := entities.CreateUserEntity(
		req.Username,
		req.Email,
		req.Password,
		time.Now(),
	)

	err := u.userRepo.Persist(
		ctx.Request.Context(),
		*en,
	)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_SAVE_ERROR, nil)
	}

	return nil
}

func (u *userUsecase) LoginUser(ctx *gin.Context, req request.LoginRequest) (*contentjwt.AuthAccessToken, error) {
	enUser, err := u.userRepo.FindOne(
		ctx.Request.Context(),
		repository.UserRepoFilter{
			Username: req.Username,
			Password: req.Password,
		},
	)
	if err != nil {
		return nil, pkgerror.NewError(errors.REPOSITORY_GET_ERROR, nil)
	}

	if enUser == nil {
		return nil, pkgerror.NewError(errors.REPOSITORY_DATA_NOT_FOUND, nil)
	}

	payloadMarshal, _ := json.Marshal(configjwt.JWTContent{
		ID:       enUser.ID,
		Username: enUser.Username,
		Email:    enUser.Email,
	})

	accessTokenEntity, err := u.jwtConfig.GenerateToken(
		string(payloadMarshal),
	)
	if err != nil {
		return nil, err
	}

	return accessTokenEntity, nil
}

func NewUserUsecase(
	r repository.RepositoryModule,
	jwtConfig configjwt.IJWTConfig,
) IUserUsecase {
	return &userUsecase{
		userRepo:   r.User,
		walletRepo: r.Wallet,
		jwtConfig:  jwtConfig,
	}
}
