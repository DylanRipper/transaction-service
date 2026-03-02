package entities

import (
	"transaction-service/internal/domain/enums"

	"github.com/shopspring/decimal"
)

type WalletEntity struct {
	BaseEntity
	ID       uint64
	UserID   uint64
	Currency enums.CurrencyEnum
	Balance  decimal.Decimal
	Status   enums.StatusWalletEnum

	// Relationship
	LedgerEntries []LedgerEntryEntity
}

func (e *WalletEntity) GetBalanceFloat64() float64 {
	balance, _ := e.Balance.Float64()
	return balance
}
