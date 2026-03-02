package repository

import (
	"context"
	"transaction-service/internal/domain/entities"
	apihelpers "transaction-service/internal/infrastructure/helpers"
	"transaction-service/internal/infrastructure/models"

	"gorm.io/gorm"
)

type (
	IUserRepository interface {
		Persist(ctx context.Context, data entities.UserEntity) error
		FindOne(ctx context.Context, param UserRepoFilter) (*entities.UserEntity, error)
	}

	userRepository struct {
		conn *gorm.DB
	}

	UserRepoFilter struct {
		ID         uint64
		WalletID   uint64
		Username   string
		Password   string
		WithWallet bool
	}
)

func (r *userRepository) Persist(ctx context.Context, data entities.UserEntity) error {
	var (
		saveModel = models.ToModelUser(data)
		err       error
	)

	gormSession := &gorm.Session{PrepareStmt: true, FullSaveAssociations: true}
	tx := r.conn.Session(gormSession).WithContext(ctx).Begin()

	defer func() {
		apihelpers.TransactionRelease(tx, err)
	}()

	err = tx.Save(&saveModel).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *userRepository) FindOne(ctx context.Context, param UserRepoFilter) (*entities.UserEntity, error) {
	var getModel *models.User

	gormSession := &gorm.Session{PrepareStmt: true, QueryFields: true}
	query := r.conn.Session(gormSession).WithContext(ctx)

	if param.WalletID != 0 {
		query = query.Joins("INNER JOIN wallet w ON w.user_id = user.id").
			Where("w.id = ?", param.WalletID)
	}

	if param.ID != 0 {
		query = query.Where("user.id = ?", param.ID)
	}

	if param.Username != "" {
		query = query.Where("username = ?", param.Username)
	}

	if param.Password != "" {
		query = query.Where("password = ?", param.Password)
	}

	if param.WithWallet {
		query = query.Preload("Wallets")
	}

	if err := query.First(&getModel).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}

		return nil, err
	}

	return getModel.ToEntity(), nil

}

func newUserRepository(conn *gorm.DB) IUserRepository {
	return &userRepository{
		conn: conn,
	}
}
