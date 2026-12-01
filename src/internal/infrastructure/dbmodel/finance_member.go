package dbmodel

import (
	"time"

	"gorm.io/gorm"
)

// FinanceMember represents the finance_members table in the database.
type FinanceMember struct {
	ID        int64          `gorm:"primaryKey;autoIncrement"`
	Name      string         `gorm:"column:name;size:255;not null"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the table name for FinanceMember.
func (FinanceMember) TableName() string {
	return "finance_members"
}
