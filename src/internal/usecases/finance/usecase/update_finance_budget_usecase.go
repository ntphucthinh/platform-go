package usecase

import (
	"context"

	"gorm.io/gorm"

	api "platform-go/generated/api"
	financebudget "platform-go/internal/domain/finance_budget"
	"platform-go/internal/infrastructure/repository"
)

const UpdateFinanceBudgetUseCaseSuccessMessage = "Update finance budget successfully"

var ErrFinanceBudgetNotFound = financebudget.ErrFinanceBudgetNotFound

type UpdateFinanceBudgetUseCase struct {
	db                repository.DBInterface
	financeBudgetRepo financebudget.FinanceBudgetRepository
}

func NewUpdateFinanceBudgetUseCase(
	db repository.DBInterface,
	financeBudgetRepo financebudget.FinanceBudgetRepository,
) *UpdateFinanceBudgetUseCase {
	return &UpdateFinanceBudgetUseCase{
		db:                db,
		financeBudgetRepo: financeBudgetRepo,
	}
}

func (uc *UpdateFinanceBudgetUseCase) Execute(ctx context.Context, budgetID int64, req api.UpdateFinanceBudgetRequest) (*api.MessageOnlyResponse, error) {
	if budgetID <= 0 {
		return nil, ErrFinanceBudgetNotFound
	}

	err := uc.db.Transaction(ctx, func(tx *gorm.DB) error {
		txCtx := repository.WithTx(ctx, tx)

		existing, err := uc.financeBudgetRepo.FindFinanceBudgetByID(txCtx, budgetID)
		if err != nil {
			return err
		}
		if existing == nil {
			return ErrFinanceBudgetNotFound
		}

		if err := existing.EnsureBelongsToMember(req.MemberId); err != nil {
			return err
		}

		if err := existing.Update(req.MonthlyLimit); err != nil {
			return err
		}

		return uc.financeBudgetRepo.UpdateFinanceBudget(
			txCtx,
			existing,
		)
	})
	if err != nil {
		return nil, err
	}

	return &api.MessageOnlyResponse{
		Message: UpdateFinanceBudgetUseCaseSuccessMessage,
	}, nil
}
