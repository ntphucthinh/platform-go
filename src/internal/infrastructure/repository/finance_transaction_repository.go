package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	financetransaction "platform-go/internal/domain/finance_transaction"
	"platform-go/internal/infrastructure/dbmodel"
)

type financeTransactionRepository struct {
	db DBInterface
}

func NewFinanceTransactionRepository(db DBInterface) financetransaction.FinanceTransactionRepository {
	return &financeTransactionRepository{db: db}
}

func (r *financeTransactionRepository) ExistsFinanceMemberByID(ctx context.Context, memberID int64) (bool, error) {
	var count int64
	if err := r.db.GetDBByCtx(ctx).
		Model(&dbmodel.FinanceMember{}).
		Where("id = ?", memberID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *financeTransactionRepository) FindFinanceTransactionByID(ctx context.Context, id int64) (*financetransaction.FinanceTransaction, error) {
	var model dbmodel.FinanceTransaction
	if err := r.db.GetDBByCtx(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &financetransaction.FinanceTransaction{
		ID:              model.ID,
		MemberID:        model.MemberID,
		Type:            model.Type,
		Amount:          model.Amount,
		Category:        model.Category,
		TransactionDate: model.TransactionDate,
		Note:            model.Note,
		CreatedAt:       model.CreatedAt,
		UpdatedAt:       model.UpdatedAt,
	}, nil
}

func (r *financeTransactionRepository) CreateFinanceTransaction(ctx context.Context, tx *financetransaction.FinanceTransaction) error {
	model := dbmodel.FinanceTransaction{
		MemberID:        tx.MemberID,
		Type:            tx.Type,
		Amount:          tx.Amount,
		Category:        tx.Category,
		TransactionDate: tx.TransactionDate,
		Note:            tx.Note,
	}
	if err := r.db.GetDBByCtx(ctx).Create(&model).Error; err != nil {
		return err
	}

	tx.ID = model.ID
	tx.CreatedAt = model.CreatedAt
	tx.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *financeTransactionRepository) UpdateFinanceTransaction(ctx context.Context, tx *financetransaction.FinanceTransaction) error {
	updates := map[string]interface{}{
		"type":             tx.Type,
		"amount":           tx.Amount,
		"category":         tx.Category,
		"transaction_date": tx.TransactionDate,
		"note":             tx.Note,
	}
	return r.db.GetDBByCtx(ctx).
		Model(&dbmodel.FinanceTransaction{}).
		Where("id = ? AND member_id = ?", tx.ID, tx.MemberID).
		Updates(updates).Error
}

func (r *financeTransactionRepository) DeleteFinanceTransactionByID(ctx context.Context, id int64) error {
	return r.db.GetDBByCtx(ctx).
		Where("id = ?", id).
		Delete(&dbmodel.FinanceTransaction{}).Error
}
