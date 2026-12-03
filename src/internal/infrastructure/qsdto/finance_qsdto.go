package qsdto

import "time"

type FinanceTransactionDto struct {
	ID              int64     `gorm:"column:id"`
	Type            string    `gorm:"column:type"`
	Amount          uint64    `gorm:"column:amount"`
	Category        string    `gorm:"column:category"`
	TransactionDate time.Time `gorm:"column:transaction_date"`
	Note            *string   `gorm:"column:note"`
}

type FinanceBudgetDto struct {
	ID           int64  `gorm:"column:id"`
	MemberID     int64  `gorm:"column:member_id"`
	MonthlyLimit uint64 `gorm:"column:monthly_limit"`
}

type FinanceMonthlySummaryDto struct {
	TotalExpense int64 `gorm:"column:total_expense"`
	TotalIncome  int64 `gorm:"column:total_income"`
}
