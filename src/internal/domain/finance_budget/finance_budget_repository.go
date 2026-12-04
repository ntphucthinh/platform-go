package financebudget

import (
	"context"
	"time"
)

type FinanceBudgetRepository interface {
	ExistsFinanceMemberByID(ctx context.Context, memberID int64) (bool, error)
	ExistsBudgetByMonthAndMember(ctx context.Context, budgetMonth time.Time, memberID int64) (bool, error)
	FindFinanceBudgetByID(ctx context.Context, id int64) (*FinanceBudget, error)
	CreateFinanceBudget(ctx context.Context, budget *FinanceBudget) error
	UpdateFinanceBudget(ctx context.Context, budget *FinanceBudget) error
	DeleteFinanceBudgetByID(ctx context.Context, id int64, memberID int64) error
}
