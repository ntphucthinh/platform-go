package dbmodel

import (
	"time"

	"gorm.io/gorm"
)

// FinanceTransaction represents the finance_transactions table in the database.
type FinanceTransaction struct {
	ID              int64          `gorm:"primaryKey;autoIncrement"`
	MemberID        int64          `gorm:"column:member_id;not null;index:idx_finance_transactions_member_id"`
	Type            string         `gorm:"column:type;type:enum('expense','income');not null"`
	Amount          uint64         `gorm:"column:amount;not null"`
	Category        string         `gorm:"column:category;type:enum('food','shopping','utilities','healthcare','entertainment','transport','other_expense','salary','bonus','investment','other_income');not null"`
	TransactionDate time.Time      `gorm:"column:transaction_date;type:date;not null;index:idx_finance_transactions_transaction_date"`
	Note            *string        `gorm:"column:note;size:500"`
	CreatedAt       time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt       gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the table name for FinanceTransaction.
func (FinanceTransaction) TableName() string {
	return "finance_transactions"
}
