package entities

import (
	"transaction-service/internal/domain/enums"

	"github.com/shopspring/decimal"
)

type LedgerEntryEntity struct {
	BaseEntity
	ID             uint64
	WalletID       uint64
	IdempotencyKey string
	Amount         decimal.Decimal
	EntryType      enums.EntryTypeEnum
	BalanceBefore  decimal.Decimal
	BalanceAfter   decimal.Decimal
}
