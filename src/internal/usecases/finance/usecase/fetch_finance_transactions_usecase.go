package usecase

import (
	"context"
	"errors"
	"time"

	api "platform-go/generated/api"
	financequeryservice "platform-go/internal/usecases/finance/queryservice"
)

var (
	ErrInvalidYearMonth = errors.New("invalid yearMonth format, expected YYYY-MM")
	ErrInvalidMemberID  = errors.New("the specified finance member ID is invalid")
)

type FetchFinanceTransactionsUseCase struct {
	queryService financequeryservice.FinanceQueryService
}

func NewFetchFinanceTransactionsUseCase(queryService financequeryservice.FinanceQueryService) *FetchFinanceTransactionsUseCase {
	return &FetchFinanceTransactionsUseCase{
		queryService: queryService,
	}
}

func (uc *FetchFinanceTransactionsUseCase) Execute(
	ctx context.Context,
	yearMonth string,
	memberID int64,
) (*api.FetchFinanceTransactionsResponse, error) {
	parsedMonth, err := uc.validateParams(ctx, yearMonth, memberID)
	if err != nil {
		return nil, err
	}

	startDate := time.Date(parsedMonth.Year(), parsedMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	endDateExclusive := startDate.AddDate(0, 1, 0)

	rows, err := uc.queryService.FetchTransactionsByMonthAndMember(ctx, startDate, endDateExclusive, memberID)
	if err != nil {
		return nil, err
	}

	var totalExpense int64
	var totalIncome int64
	calendarData := make(map[string]api.FetchFinanceTransactionsResponseDataCalendarDataValue, len(rows))

	for _, row := range rows {
		dateKey := row.TransactionDate.Format(time.DateOnly)
		amount := int64(row.Amount)
		txType := api.FinanceTransactionType(row.Type)

		group, exists := calendarData[dateKey]
		if !exists {
			group = api.FetchFinanceTransactionsResponseDataCalendarDataValue{
				Transactions: make([]api.FetchFinanceTransactionsResponseDataCalendarDataValueTransactionsInner, 0),
			}
		}

		switch txType {
		case api.FinanceTransactionTypeExpense:
			totalExpense += amount
			group.Summary.ExpenseAmount += amount
		case api.FinanceTransactionTypeIncome:
			totalIncome += amount
			group.Summary.IncomeAmount += amount
		}
		group.Summary.TransactionCount++

		group.Transactions = append(group.Transactions, api.FetchFinanceTransactionsResponseDataCalendarDataValueTransactionsInner{
			Id:       row.ID,
			Type:     txType,
			Amount:   amount,
			Category: api.FinanceTransactionCategory(row.Category),
			Note:     row.Note,
		})

		calendarData[dateKey] = group
	}

	return &api.FetchFinanceTransactionsResponse{
		Data: api.FetchFinanceTransactionsResponseData{
			SelectedMonth: yearMonth,
			MonthlyStats: api.FetchFinanceTransactionsResponseDataMonthlyStats{
				TotalExpense: totalExpense,
				TotalIncome:  totalIncome,
			},
			CalendarData: calendarData,
		},
	}, nil
}

// validateParams validates the yearMonth format (YYYY-MM) and ensures memberId
// refers to an existing, non soft-deleted record in finance_members.
func (uc *FetchFinanceTransactionsUseCase) validateParams(
	ctx context.Context,
	yearMonth string,
	memberID int64,
) (time.Time, error) {
	if len(yearMonth) != 7 {
		return time.Time{}, ErrInvalidYearMonth
	}

	parsedMonth, err := time.Parse("2006-01", yearMonth)
	if err != nil || parsedMonth.Format("2006-01") != yearMonth {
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
