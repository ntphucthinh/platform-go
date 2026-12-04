package usecase

import (
	"context"

	"gorm.io/gorm"

	api "platform-go/generated/api"
	financebudget "platform-go/internal/domain/finance_budget"
	"platform-go/internal/infrastructure/repository"
)

const DeleteFinanceBudgetUseCaseSuccessMessage = "Delete finance budget successfully"

type DeleteFinanceBudgetUseCase struct {
	db                repository.DBInterface
	financeBudgetRepo financebudget.FinanceBudgetRepository
}

func NewDeleteFinanceBudgetUseCase(
	db repository.DBInterface,
	financeBudgetRepo financebudget.FinanceBudgetRepository,
) *DeleteFinanceBudgetUseCase {
	return &DeleteFinanceBudgetUseCase{
		db:                db,
		financeBudgetRepo: financeBudgetRepo,
	}
}

func (uc *DeleteFinanceBudgetUseCase) Execute(
	ctx context.Context,
	budgetID int64,
	memberID int64,
) (*api.MessageOnlyResponse, error) {
	if budgetID <= 0 {
		return nil, ErrFinanceBudgetNotFound
	}

	err := uc.db.Transaction(ctx, func(tx *gorm.DB) error {
		txCtx := repository.WithTx(ctx, tx)

		if err := uc.validateMemberID(txCtx, memberID); err != nil {
			return err
		}

		existing, err := uc.financeBudgetRepo.FindFinanceBudgetByID(txCtx, budgetID)
		if err != nil {
			return err
		}
		if existing == nil {
			return ErrFinanceBudgetNotFound
		}

		if err := existing.EnsureBelongsToMember(memberID); err != nil {
			return err
		}

		return uc.financeBudgetRepo.DeleteFinanceBudgetByID(txCtx, budgetID, memberID)
	})
	if err != nil {
		return nil, err
	}

	return &api.MessageOnlyResponse{
		Message: DeleteFinanceBudgetUseCaseSuccessMessage,
	}, nil
}

func (uc *DeleteFinanceBudgetUseCase) validateMemberID(ctx context.Context, memberID int64) error {
	if memberID <= 0 {
		return ErrInvalidMemberID
	}

	exists, err := uc.financeBudgetRepo.ExistsFinanceMemberByID(ctx, memberID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrInvalidMemberID
	}

	return nil
}
