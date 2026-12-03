package usecase

import (
	"context"
	"errors"

	"gorm.io/gorm"

	api "platform-go/generated/api"
	financetransaction "platform-go/internal/domain/finance_transaction"
	"platform-go/internal/infrastructure/repository"
)

const DeleteFinanceTransactionUseCaseSuccessMessage = "Delete finance transaction successfully"

var ErrFinanceTransactionNotFound = errors.New("finance transaction not found")

type DeleteFinanceTransactionUseCase struct {
	db                     repository.DBInterface
	financeTransactionRepo financetransaction.FinanceTransactionRepository
}

func NewDeleteFinanceTransactionUseCase(
	db repository.DBInterface,
	financeTransactionRepo financetransaction.FinanceTransactionRepository,
) *DeleteFinanceTransactionUseCase {
	return &DeleteFinanceTransactionUseCase{
		db:                     db,
		financeTransactionRepo: financeTransactionRepo,
	}
}

func (uc *DeleteFinanceTransactionUseCase) Execute(
	ctx context.Context,
	transactionID int64,
	memberID int64,
) (*api.MessageOnlyResponse, error) {
	if transactionID <= 0 {
		return nil, ErrFinanceTransactionNotFound
	}

	err := uc.db.Transaction(ctx, func(tx *gorm.DB) error {
		txCtx := repository.WithTx(ctx, tx)

		if err := uc.validateMemberID(txCtx, memberID); err != nil {
			return err
		}

		existing, err := uc.financeTransactionRepo.FindFinanceTransactionByID(txCtx, transactionID)
		if err != nil {
			return err
		}
		if existing == nil {
			return ErrFinanceTransactionNotFound
		}

		if err := existing.EnsureBelongsToMember(memberID); err != nil {
			return err
		}

		return uc.financeTransactionRepo.DeleteFinanceTransactionByID(txCtx, transactionID)
	})
	if err != nil {
		return nil, err
	}

	return &api.MessageOnlyResponse{
		Message: DeleteFinanceTransactionUseCaseSuccessMessage,
	}, nil
}

func (uc *DeleteFinanceTransactionUseCase) validateMemberID(ctx context.Context, memberID int64) error {
	if memberID <= 0 {
		return ErrInvalidMemberID
	}

	exists, err := uc.financeTransactionRepo.ExistsFinanceMemberByID(ctx, memberID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrInvalidMemberID
	}

	return nil
}
