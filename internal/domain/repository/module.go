package repository

import (
	"transaction-service/configs/database"
)

type RepositoryModule struct {
	User   IUserRepository
	Wallet IWalletRepository
}

func NewRepositoryModule(
	conn *database.ConnDB,
) RepositoryModule {
	return RepositoryModule{
		User:   newUserRepository(conn.Gorm()),
		Wallet: newWalletRepository(conn.Gorm()),
	}
}
