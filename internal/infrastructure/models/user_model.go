package models

import "transaction-service/internal/domain/entities"

type User struct {
	Base
	ID       uint64 `gorm:"column:id;primaryKey"`
	Username string `gorm:"column:username"`
	Email    string `gorm:"column:email"`
	Password string `gorm:"column:password"`

	// Relationship
	Wallets []Wallet `gorm:"foreignKey:UserID;references:ID"`
}

func (m *User) TableName() string {
	return "user"
}

func (m *User) ToEntity() *entities.UserEntity {
	e := entities.UserEntity{
		BaseEntity: m.Base.ToEntity(),
		ID:         m.ID,
		Username:   m.Username,
		Email:      m.Email,
		Password:   m.Password,
	}

	if m.Wallets != nil {
		for _, item := range m.Wallets {
			e.Wallets = append(e.Wallets, *item.ToEntity())
		}
	}

	return &e
}

func ToModelUser(e entities.UserEntity) User {
	m := User{
		Base: Base{
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
		},
		ID:       e.ID,
		Username: e.Username,
		Email:    e.Email,
		Password: e.Password,
	}

	if e.Wallets != nil {
		for _, item := range e.Wallets {
			m.Wallets = append(m.Wallets, ToModelWallet(item))
		}
	}

	return m
}
