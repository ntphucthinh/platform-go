package queryservice

import (
	"context"
	"time"

	"platform-go/internal/infrastructure/qsdto"
)

type FinanceQueryService interface {
	ExistsFinanceMemberByID(ctx context.Context, memberID int64) (bool, error)
	FetchTransactionsByMonthAndMember(ctx context.Context, startDate time.Time, endDateExclusive time.Time, memberID int64) ([]qsdto.FinanceTransactionDto, error)
	FetchBudgetByMonthAndMember(ctx context.Context, monthStart time.Time, memberID int64) (*qsdto.FinanceBudgetDto, error)
	FetchMonthlySummaryByMember(ctx context.Context, startDate time.Time, endDateExclusive time.Time, memberID int64) (qsdto.FinanceMonthlySummaryDto, error)
	FetchExpenseCategoryBreakdownByMonthAndMember(ctx context.Context, startDate time.Time, endDateExclusive time.Time, memberID int64) ([]qsdto.FinanceCategoryBreakdownDto, error)
	FetchRecentTransactionsByMonthAndMember(ctx context.Context, startDate time.Time, endDateExclusive time.Time, memberID int64, transactionType string, limit int) ([]qsdto.FinanceRecentTransactionDto, error)
}
