package usecase

import (
	"context"
	"time"

	api "platform-go/generated/api"
	financequeryservice "platform-go/internal/usecases/finance/queryservice"
)

type FetchFinanceBudgetsUseCase struct {
	queryService financequeryservice.FinanceQueryService
}

func NewFetchFinanceBudgetsUseCase(queryService financequeryservice.FinanceQueryService) *FetchFinanceBudgetsUseCase {
	return &FetchFinanceBudgetsUseCase{
		queryService: queryService,
	}
}

func (uc *FetchFinanceBudgetsUseCase) Execute(
	ctx context.Context,
	month string,
	memberID int64,
) (*api.FetchFinanceBudgetsResponse, error) {
	parsedMonth, err := uc.validateParams(ctx, month, memberID)
	if err != nil {
		return nil, err
	}

	monthStart := time.Date(parsedMonth.Year(), parsedMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	nextMonth := monthStart.AddDate(0, 1, 0)

	budgetDto, err := uc.queryService.FetchBudgetByMonthAndMember(ctx, monthStart, memberID)
	if err != nil {
		return nil, err
	}

	summaryDto, err := uc.queryService.FetchMonthlySummaryByMember(ctx, monthStart, nextMonth, memberID)
	if err != nil {
		return nil, err
	}

	var budget *api.FetchFinanceBudgetsResponseDataBudget
	if budgetDto != nil {
		budget = &api.FetchFinanceBudgetsResponseDataBudget{
			Id:           budgetDto.ID,
			MemberId:     budgetDto.MemberID,
			MonthlyLimit: int64(budgetDto.MonthlyLimit),
		}
	}

	return &api.FetchFinanceBudgetsResponse{
		Data: api.FetchFinanceBudgetsResponseData{
			Month:  month,
			Budget: budget,
			Summary: api.FetchFinanceBudgetsResponseDataSummary{
				TotalExpense: summaryDto.TotalExpense,
				TotalIncome:  summaryDto.TotalIncome,
			},
		},
	}, nil
}

func (uc *FetchFinanceBudgetsUseCase) validateParams(
	ctx context.Context,
	month string,
	memberID int64,
) (time.Time, error) {
	if len(month) != 7 {
		return time.Time{}, ErrInvalidYearMonth
	}

	parsedMonth, err := time.Parse("2006-01", month)
	if err != nil || parsedMonth.Format("2006-01") != month {
		return time.Time{}, ErrInvalidYearMonth
	}

	if memberID <= 0 {
		return time.Time{}, ErrInvalidMemberID
	}

	exists, err := uc.queryService.ExistsFinanceMemberByID(ctx, memberID)
	if err != nil {
		return time.Time{}, err
	}
	if !exists {
		return time.Time{}, ErrInvalidMemberID
	}

	return parsedMonth, nil
}
