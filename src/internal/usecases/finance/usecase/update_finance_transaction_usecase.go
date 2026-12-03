package usecase

import (
	"context"

	"gorm.io/gorm"

	api "platform-go/generated/api"
	financetransaction "platform-go/internal/domain/finance_transaction"
	"platform-go/internal/infrastructure/repository"
)

const UpdateFinanceTransactionUseCaseSuccessMessage = "Update finance transaction successfully"

type UpdateFinanceTransactionUseCase struct {
	db                     repository.DBInterface
	financeTransactionRepo financetransaction.FinanceTransactionRepository
}

func NewUpdateFinanceTransactionUseCase(
	db repository.DBInterface,
	financeTransactionRepo financetransaction.FinanceTransactionRepository,
) *UpdateFinanceTransactionUseCase {
	return &UpdateFinanceTransactionUseCase{
		db:                     db,
		financeTransactionRepo: financeTransactionRepo,
	}
}

func (uc *UpdateFinanceTransactionUseCase) Execute(
	ctx context.Context,
	transactionID int64,
	req api.UpdateFinanceTransactionRequest,
) (*api.MessageOnlyResponse, error) {
	if transactionID <= 0 {
		return nil, ErrFinanceTransactionNotFound
	}

	err := uc.db.Transaction(ctx, func(tx *gorm.DB) error {
		txCtx := repository.WithTx(ctx, tx)

		existing, err := uc.financeTransactionRepo.FindFinanceTransactionByID(txCtx, transactionID)
		if err != nil {
			return err
		}
		if existing == nil {
			return ErrFinanceTransactionNotFound
		}

		if err := existing.EnsureBelongsToMember(req.MemberId); err != nil {
			return err
		}

		if err := existing.Update(
			string(req.Type),
			req.Amount,
			string(req.Category),
			req.TransactionDate.Time,
			req.Note,
		); err != nil {
			return err
		}

		return uc.financeTransactionRepo.UpdateFinanceTransaction(txCtx, existing)
	})
	if err != nil {
		return nil, err
	}

	return &api.MessageOnlyResponse{
		Message: UpdateFinanceTransactionUseCaseSuccessMessage,
	}, nil
}
