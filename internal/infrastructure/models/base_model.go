package models

import (
	"time"
	"transaction-service/internal/domain/entities"

	"gorm.io/gorm"
)

type Base struct {
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt *time.Time     `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (m *Base) ToEntity() entities.BaseEntity {
	return entities.BaseEntity{
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func TransformBaseModel(createdAt time.Time, updatedAt *time.Time) Base {
	return Base{
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}
