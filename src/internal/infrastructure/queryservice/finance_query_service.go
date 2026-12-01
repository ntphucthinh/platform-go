package queryservice

import (
	"context"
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
