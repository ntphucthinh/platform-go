package usecase

import (
	"context"
	"time"

	"gorm.io/gorm"

	api "platform-go/generated/api"
	financebudget "platform-go/internal/domain/finance_budget"
	"platform-go/internal/infrastructure/repository"
)

const CreateFinanceBudgetUseCaseSuccessMessage = "Create new finance budget successfully"

type CreateFinanceBudgetUseCase struct {
	db                repository.DBInterface
	financeBudgetRepo financebudget.FinanceBudgetRepository
}

func NewCreateFinanceBudgetUseCase(
	db repository.DBInterface,
	financeBudgetRepo financebudget.FinanceBudgetRepository,
) *CreateFinanceBudgetUseCase {
	return &CreateFinanceBudgetUseCase{
		db:                db,
		financeBudgetRepo: financeBudgetRepo,
	}
}

func (uc *CreateFinanceBudgetUseCase) Execute(
	ctx context.Context,
	req api.CreateFinanceBudgetRequest,
) (*api.MessageOnlyResponse, error) {
	if len(req.Month) != 7 {
		return nil, financebudget.ErrInvalidBudgetMonth
	}

	parsedMonth, err := time.Parse("2006-01", req.Month)
	if err != nil || parsedMonth.Format("2006-01") != req.Month {
		return nil, financebudget.ErrInvalidBudgetMonth
	}

	monthStart := time.Date(parsedMonth.Year(), parsedMonth.Month(), 1, 0, 0, 0, 0, time.UTC)

	entity, err := financebudget.NewFinanceBudget(req.MemberId, monthStart, req.MonthlyLimit)
	if err != nil {
		return nil, err
	}

	err = uc.db.Transaction(ctx, func(tx *gorm.DB) error {
		txCtx := repository.WithTx(ctx, tx)

		memberExists, err := uc.financeBudgetRepo.ExistsFinanceMemberByID(txCtx, req.MemberId)
		if err != nil {
			return err
		}
		if !memberExists {
			return financebudget.ErrInvalidMemberID
		}

		exists, err := uc.financeBudgetRepo.ExistsBudgetByMonthAndMember(txCtx, monthStart, req.MemberId)
		if err != nil {
			return err
		}
		if exists {
			return financebudget.ErrBudgetAlreadyExists
		}

		return uc.financeBudgetRepo.CreateFinanceBudget(
			txCtx,
			&entity,
		)
	})
	if err != nil {
		return nil, err
	}

	return &api.MessageOnlyResponse{
		Message: CreateFinanceBudgetUseCaseSuccessMessage,
	}, nil
}
