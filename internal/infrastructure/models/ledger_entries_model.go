package models

import (
	"transaction-service/internal/domain/entities"
	"transaction-service/internal/domain/enums"

	"github.com/shopspring/decimal"
)

type LedgerEntry struct {
	Base
	ID             uint64          `gorm:"column:id;primaryKey"`
	WalletID       uint64          `gorm:"column:wallet_id"`
	IdempotencyKey string          `gorm:"column:idempotency_key"`
	Amount         decimal.Decimal `gorm:"column:amount"`
	EntryType      string          `gorm:"column:entry_type"`
	BalanceBefore  decimal.Decimal `gorm:"column:balance_before"`
	BalanceAfter   decimal.Decimal `gorm:"column:balance_after"`
}

func (m *LedgerEntry) TableName() string {
	return "ledger_entries"
}

func (m *LedgerEntry) ToEntity() *entities.LedgerEntryEntity {
	e := entities.LedgerEntryEntity{
		BaseEntity:     m.Base.ToEntity(),
		ID:             m.ID,
		WalletID:       m.WalletID,
		IdempotencyKey: m.IdempotencyKey,
		Amount:         m.Amount,
		BalanceBefore:  m.BalanceBefore,
		BalanceAfter:   m.BalanceAfter,
	}

	entryType, _ := enums.GetEntryTypeEnum(m.EntryType)

	if entryType != nil {
		e.EntryType = *entryType
	}

	return &e
}

func ToModelLedgerEntry(e entities.LedgerEntryEntity) LedgerEntry {
	return LedgerEntry{
		Base: Base{
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
		},
		ID:             e.ID,
		WalletID:       e.WalletID,
		IdempotencyKey: e.IdempotencyKey,
		Amount:         e.Amount,
		EntryType:      e.EntryType.GetCode(),
		BalanceBefore:  e.BalanceBefore,
		BalanceAfter:   e.BalanceAfter,
	}
}
