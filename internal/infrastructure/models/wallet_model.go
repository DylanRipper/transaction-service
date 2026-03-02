package models

import (
	"transaction-service/internal/domain/entities"
	"transaction-service/internal/domain/enums"

	"github.com/shopspring/decimal"
)

type Wallet struct {
	Base
	ID       uint64          `gorm:"column:id;primaryKey"`
	UserID   uint64          `gorm:"column:user_id"`
	Currency string          `gorm:"column:currency"`
	Balance  decimal.Decimal `gorm:"column:balance"`
	Status   string          `gorm:"column:status"`

	// Relationship
	LedgerEntries []LedgerEntry `gorm:"foreignKey:WalletID;references:ID"`
}

func (m *Wallet) TableName() string {
	return "wallet"
}

func (m *Wallet) ToEntity() *entities.WalletEntity {

	e := entities.WalletEntity{
		BaseEntity: m.Base.ToEntity(),
		ID:         m.ID,
		UserID:     m.UserID,
		Balance:    m.Balance,
	}

	status, _ := enums.GetStatusWalletEnum(m.Status)
	if status != nil {
		e.Status = *status
	}

	currency, _ := enums.GetCurrencyEnum(m.Currency)
	if currency != nil {
		e.Currency = *currency
	}

	if m.LedgerEntries != nil {
		for _, item := range m.LedgerEntries {
			e.LedgerEntries = append(e.LedgerEntries, *item.ToEntity())
		}
	}

	return &e
}

func ToModelWallet(e entities.WalletEntity) Wallet {
	m := Wallet{
		Base: Base{
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
		},
		ID:       e.ID,
		UserID:   e.UserID,
		Currency: e.Currency.GetCode(),
		Balance:  e.Balance,
		Status:   e.Status.GetCode(),
	}

	if e.LedgerEntries != nil {
		for _, item := range e.LedgerEntries {
			m.LedgerEntries = append(m.LedgerEntries, ToModelLedgerEntry(item))
		}
	}

	return m
}
