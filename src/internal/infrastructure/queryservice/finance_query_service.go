package queryservice

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"platform-go/internal/infrastructure/dbmodel"
	"platform-go/internal/infrastructure/qsdto"
)

type FinanceQueryService struct {
	db *gorm.DB
}

func NewFinanceQueryService(db *gorm.DB) *FinanceQueryService {
	return &FinanceQueryService{db: db}
}

// ExistsFinanceMemberByID reports whether an active (non soft-deleted) finance member exists.
func (qs *FinanceQueryService) ExistsFinanceMemberByID(ctx context.Context, memberID int64) (bool, error) {
	var count int64
	err := qs.db.WithContext(ctx).
		Model(&dbmodel.FinanceMember{}).
		Where("id = ?", memberID).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (qs *FinanceQueryService) FetchTransactionsByMonthAndMember(
	ctx context.Context,
	startDate time.Time,
	endDateExclusive time.Time,
	memberID int64,
) ([]qsdto.FinanceTransactionDto, error) {
	var results []qsdto.FinanceTransactionDto
	err := qs.db.WithContext(ctx).
		Model(&dbmodel.FinanceTransaction{}).
		Select("id, type, amount, category, transaction_date, note").
		Where("member_id = ?", memberID).
		Where("transaction_date >= ? AND transaction_date < ?", startDate.Format(time.DateOnly), endDateExclusive.Format(time.DateOnly)).
		Where("deleted_at IS NULL").
		Order("transaction_date ASC, id ASC").
		Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (qs *FinanceQueryService) FetchBudgetByMonthAndMember(
	ctx context.Context,
	monthStart time.Time,
	memberID int64,
) (*qsdto.FinanceBudgetDto, error) {
	var budget qsdto.FinanceBudgetDto

	err := qs.db.WithContext(ctx).
		Model(&dbmodel.FinanceBudget{}).
		Select("id, member_id, monthly_limit").
		Where("member_id = ?", memberID).
		Where("budget_month = ?", monthStart.Format(time.DateOnly)).
		First(&budget).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &budget, nil
}

func (qs *FinanceQueryService) FetchMonthlySummaryByMember(
	ctx context.Context,
	startDate time.Time,
	endDateExclusive time.Time,
	memberID int64,
) (qsdto.FinanceMonthlySummaryDto, error) {
	var summary qsdto.FinanceMonthlySummaryDto

	err := qs.db.WithContext(ctx).
		Model(&dbmodel.FinanceTransaction{}).
		Select(`
            COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) AS total_expense,
            COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) AS total_income,
            COUNT(*) AS transaction_count
        `).
		Where("member_id = ?", memberID).
		Where(
			"transaction_date >= ? AND transaction_date < ?",
			startDate.Format(time.DateOnly),
			endDateExclusive.Format(time.DateOnly),
		).
		Scan(&summary).Error

	if err != nil {
		return qsdto.FinanceMonthlySummaryDto{}, err
	}

	return summary, nil
}

func (qs *FinanceQueryService) FetchExpenseCategoryBreakdownByMonthAndMember(
	ctx context.Context,
	startDate time.Time,
	endDateExclusive time.Time,
	memberID int64,
) ([]qsdto.FinanceCategoryBreakdownDto, error) {
	var results []qsdto.FinanceCategoryBreakdownDto
	err := qs.db.WithContext(ctx).
		Model(&dbmodel.FinanceTransaction{}).
		Select("category, COALESCE(SUM(amount), 0) AS total_amount, COUNT(*) AS transaction_count").
		Where("member_id = ?", memberID).
		Where("type = ?", "expense").
		Where(
			"transaction_date >= ? AND transaction_date < ?",
			startDate.Format(time.DateOnly),
			endDateExclusive.Format(time.DateOnly),
		).
		Group("category").
		Order("total_amount DESC, category ASC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (qs *FinanceQueryService) FetchRecentTransactionsByMonthAndMember(
	ctx context.Context,
	startDate time.Time,
	endDateExclusive time.Time,
	memberID int64,
	transactionType string,
	limit int,
) ([]qsdto.FinanceRecentTransactionDto, error) {
	var results []qsdto.FinanceRecentTransactionDto
	err := qs.db.WithContext(ctx).
		Model(&dbmodel.FinanceTransaction{}).
		Select("type, amount, category, note, transaction_date, created_at").
		Where("member_id = ?", memberID).
		Where("type = ?", transactionType).
		Where(
			"transaction_date >= ? AND transaction_date < ?",
			startDate.Format(time.DateOnly),
			endDateExclusive.Format(time.DateOnly),
		).
		Order("transaction_date DESC, created_at DESC, id DESC").
		Limit(limit).
		Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}
