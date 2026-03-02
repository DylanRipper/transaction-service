package repository

import (
	"context"
	"transaction-service/internal/domain/entities"
	"transaction-service/internal/domain/enums"
	apihelpers "transaction-service/internal/infrastructure/helpers"
	"transaction-service/internal/infrastructure/models"

	"gorm.io/gorm"
)

type (
	IWalletRepository interface {
		Persist(ctx context.Context, data entities.WalletEntity) error
		PersistMany(ctx context.Context, data []entities.WalletEntity) error
		FindOne(ctx context.Context, param WalletRepoFilter) (*entities.WalletEntity, error)
		FindManyMap(ctx context.Context, param WalletRepoFilter) (map[uint64]entities.WalletEntity, error)
	}

	walletRepository struct {
		conn *gorm.DB
	}

	WalletRepoFilter struct {
		ID                uint64
		IDs               []uint64
		UserID            uint64
		LedgerID          uint64
		Currency          *enums.CurrencyEnum
		WithLedgerEntries bool
	}
)

func (r *walletRepository) Persist(ctx context.Context, data entities.WalletEntity) error {
	var (
		saveModel = models.ToModelWallet(data)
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

func (r *walletRepository) PersistMany(ctx context.Context, data []entities.WalletEntity) error {
	var (
		saveModels []models.Wallet
		err        error
	)

	for _, item := range data {
		saveModels = append(saveModels, models.ToModelWallet(item))
	}

	gormSession := &gorm.Session{PrepareStmt: true, FullSaveAssociations: true}
	tx := r.conn.Session(gormSession).WithContext(ctx).Begin()

	defer func() {
		apihelpers.TransactionRelease(tx, err)
	}()

	err = tx.Save(&saveModels).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *walletRepository) FindOne(ctx context.Context, param WalletRepoFilter) (*entities.WalletEntity, error) {
	var getModel *models.Wallet

	gormSession := &gorm.Session{PrepareStmt: true, QueryFields: true}
	query := r.conn.Session(gormSession).WithContext(ctx)

	if param.ID != 0 {
		query = query.Where("id = ?", param.ID)
	}

	if param.UserID != 0 {
		query = query.Where("user_id = ?", param.UserID)
	}

	if param.Currency != nil {
		query = query.Where("currency = ?", param.Currency.GetCode())
	}

	if param.WithLedgerEntries {
		query = query.Preload("LedgerEntries", func(db *gorm.DB) *gorm.DB {
			if param.LedgerID != 0 {
				db.Where("id = ?", param.LedgerID)
			}

			return db
		})
	}

	if err := query.First(&getModel).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}

		return nil, err
	}

	return getModel.ToEntity(), nil
}

func (r *walletRepository) FindManyMap(ctx context.Context, param WalletRepoFilter) (map[uint64]entities.WalletEntity, error) {
	var (
		getModel        []models.Wallet
		mapWalletEntity = make(map[uint64]entities.WalletEntity, 0)
	)

	gormSession := &gorm.Session{PrepareStmt: true, QueryFields: true}
	query := r.conn.Session(gormSession).WithContext(ctx)

	if param.ID != 0 {
		query = query.Where("id = ?", param.ID)
	}
	if param.IDs != nil {
		query = query.Where("id IN ?", param.IDs)
	}

	if param.UserID != 0 {
		query = query.Where("user_id = ?", param.UserID)
	}

	if param.Currency != nil {
		query = query.Where("currency = ?", param.Currency.GetCode())
	}

	if err := query.Find(&getModel).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}

		return nil, err
	}

	for _, item := range getModel {
		mapWalletEntity[item.ID] = *item.ToEntity()
	}

	return mapWalletEntity, nil
}

func newWalletRepository(conn *gorm.DB) IWalletRepository {
	return &walletRepository{
		conn: conn,
	}
}
