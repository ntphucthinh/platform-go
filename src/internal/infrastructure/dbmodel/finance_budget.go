package dbmodel

import (
	"time"

	"gorm.io/gorm"
)

// FinanceBudget represents the finance_budgets table in the database.
type FinanceBudget struct {
	ID           int64          `gorm:"primaryKey;autoIncrement"`
	MemberID     int64          `gorm:"column:member_id;not null;index:idx_finance_budgets_member_id"`
	BudgetMonth  time.Time      `gorm:"column:budget_month;type:date;not null"`
	MonthlyLimit uint64         `gorm:"column:monthly_limit;not null"`
	Note         *string        `gorm:"column:note;size:500"`
	CreatedAt    time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the table name for FinanceBudget.
func (FinanceBudget) TableName() string {
	return "finance_budgets"
}
