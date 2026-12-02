package usecase

import (
	"context"

	"gorm.io/gorm"

	api "platform-go/generated/api"
	financetransaction "platform-go/internal/domain/finance_transaction"
	"platform-go/internal/infrastructure/repository"
)

const CreateFinanceTransactionUseCaseSuccessMessage = "Create new finance transaction successfully"

type CreateFinanceTransactionUseCase struct {
	db                     repository.DBInterface
	financeTransactionRepo financetransaction.FinanceTransactionRepository
}

func NewCreateFinanceTransactionUseCase(
	db repository.DBInterface,
	financeTransactionRepo financetransaction.FinanceTransactionRepository,
) *CreateFinanceTransactionUseCase {
	return &CreateFinanceTransactionUseCase{
		db:                     db,
		financeTransactionRepo: financeTransactionRepo,
	}
}

func (uc *CreateFinanceTransactionUseCase) Execute(
	ctx context.Context,
	req api.CreateFinanceTransactionRequest,
) (*api.MessageOnlyResponse, error) {
	entity, err := financetransaction.NewFinanceTransaction(
		req.MemberId,
		string(req.Type),
		req.Amount,
		string(req.Category),
		req.TransactionDate.Time,
		req.Note,
	)
	if err != nil {
		return nil, err
	}

	err = uc.db.Transaction(ctx, func(tx *gorm.DB) error {
		txCtx := repository.WithTx(ctx, tx)

		return uc.financeTransactionRepo.CreateFinanceTransaction(
			txCtx,
			&entity,
		)
	})
	if err != nil {
		return nil, err
	}

	return &api.MessageOnlyResponse{
		Message: CreateFinanceTransactionUseCaseSuccessMessage,
	}, nil
}
