// Package entities is for representation of models
package entities

import (
	"time"
	"transaction-service/configs/constants"
)

type BaseEntity struct {
	CreatedAt time.Time
	UpdatedAt *time.Time
}

func NewBaseEntity() BaseEntity {
	now := time.Now()
	return BaseEntity{
		CreatedAt: now,
	}
}

func MakeBaseEntity(
	CreatedAt time.Time,
	UpdatedAt *time.Time,
) BaseEntity {
	return BaseEntity{
		CreatedAt: CreatedAt,
		UpdatedAt: UpdatedAt,
	}
}

func (e *BaseEntity) SetCreatedAt(val time.Time) {
	e.CreatedAt = time.Now()
}

func (e *BaseEntity) CreatedAtAsISOString() string {
	return e.CreatedAt.UTC().Format(constants.ISODateTimeFormat)
}

func (e *BaseEntity) CreatedAtAsSQLTimestampFormat() string {
	return e.CreatedAt.UTC().Format(constants.SQLTimestampFormat)
}

func (e *BaseEntity) SetUpdatedAt() {
	now := time.Now()
	e.UpdatedAt = &now
}

func (e *BaseEntity) UpdatedAtISOString() string {
	return e.UpdatedAt.UTC().Format(constants.ISODateTimeFormat)
}
