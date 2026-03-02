package entities

import "time"

type UserEntity struct {
	BaseEntity
	ID       uint64
	Username string
	Email    string
	Password string

	// Relationship
	Wallets []WalletEntity
}

func CreateUserEntity(
	Username string,
	Email string,
	Password string,
	CreatedAt time.Time,
) *UserEntity {
	return &UserEntity{
		BaseEntity: BaseEntity{
			CreatedAt: CreatedAt,
		},
		Username: Username,
		Email:    Email,
		Password: Password,
	}
}
