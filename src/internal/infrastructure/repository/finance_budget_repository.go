package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	financebudget "platform-go/internal/domain/finance_budget"
	"platform-go/internal/infrastructure/dbmodel"
)

type financeBudgetRepository struct {
	db DBInterface
}

func NewFinanceBudgetRepository(db DBInterface) financebudget.FinanceBudgetRepository {
	return &financeBudgetRepository{db: db}
}

func (r *financeBudgetRepository) ExistsFinanceMemberByID(ctx context.Context, memberID int64) (bool, error) {
	var count int64
	if err := r.db.GetDBByCtx(ctx).
		Model(&dbmodel.FinanceMember{}).
		Where("id = ?", memberID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *financeBudgetRepository) ExistsBudgetByMonthAndMember(ctx context.Context, budgetMonth time.Time, memberID int64) (bool, error) {
	var count int64
	if err := r.db.GetDBByCtx(ctx).
		Model(&dbmodel.FinanceBudget{}).
		Where("member_id = ? AND budget_month = ?", memberID, budgetMonth.Format(time.DateOnly)).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *financeBudgetRepository) FindFinanceBudgetByID(ctx context.Context, id int64) (*financebudget.FinanceBudget, error) {
	var model dbmodel.FinanceBudget
	if err := r.db.GetDBByCtx(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &financebudget.FinanceBudget{
		ID:           model.ID,
		MemberID:     model.MemberID,
		BudgetMonth:  model.BudgetMonth,
		MonthlyLimit: model.MonthlyLimit,
		CreatedAt:    model.CreatedAt,
		UpdatedAt:    model.UpdatedAt,
	}, nil
}

func (r *financeBudgetRepository) CreateFinanceBudget(ctx context.Context, budget *financebudget.FinanceBudget) error {
	model := dbmodel.FinanceBudget{
		MemberID:     budget.MemberID,
		BudgetMonth:  budget.BudgetMonth,
		MonthlyLimit: budget.MonthlyLimit,
	}
	if err := r.db.GetDBByCtx(ctx).Create(&model).Error; err != nil {
		return err
	}

	budget.ID = model.ID
	budget.CreatedAt = model.CreatedAt
	budget.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *financeBudgetRepository) UpdateFinanceBudget(ctx context.Context, budget *financebudget.FinanceBudget) error {
	updates := map[string]interface{}{
		"monthly_limit": budget.MonthlyLimit,
	}
	return r.db.GetDBByCtx(ctx).
		Model(&dbmodel.FinanceBudget{}).
		Where("id = ? AND member_id = ?", budget.ID, budget.MemberID).
		Updates(updates).Error
}

func (r *financeBudgetRepository) DeleteFinanceBudgetByID(ctx context.Context, id int64, memberID int64) error {
	result := r.db.GetDBByCtx(ctx).
		Where("id = ? AND member_id = ?", id, memberID).
		Delete(&dbmodel.FinanceBudget{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return financebudget.ErrFinanceBudgetNotFound
	}

	return nil
}
