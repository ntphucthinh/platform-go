package usecase

import (
	"context"
	"time"

	api "platform-go/generated/api"
	"platform-go/internal/infrastructure/qsdto"
	financequeryservice "platform-go/internal/usecases/finance/queryservice"
)

const recentTransactionsLimit = 5

type recentTransactionItem struct {
	Amount    int64
	Category  api.FinanceTransactionCategory
	CreatedAt string
	Date      string
	Note      *string
	Type      api.FinanceTransactionType
}

func mapRecentTransactions(rows []qsdto.FinanceRecentTransactionDto) []recentTransactionItem {
	items := make([]recentTransactionItem, len(rows))
	for i, row := range rows {
		items[i] = recentTransactionItem{
			Type:      api.FinanceTransactionType(row.Type),
			Amount:    int64(row.Amount),
			Category:  api.FinanceTransactionCategory(row.Category),
			Note:      row.Note,
			Date:      row.TransactionDate.Format(time.DateOnly),
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339),
		}
	}
	return items
}

type FetchFinanceOverviewUseCase struct {
	queryService financequeryservice.FinanceQueryService
}

func NewFetchFinanceOverviewUseCase(queryService financequeryservice.FinanceQueryService) *FetchFinanceOverviewUseCase {
	return &FetchFinanceOverviewUseCase{
		queryService: queryService,
	}
}

func (uc *FetchFinanceOverviewUseCase) Execute(
	ctx context.Context,
	month string,
	memberID int64,
) (*api.FetchFinanceOverviewResponse, error) {
	parsedMonth, err := uc.validateParams(ctx, month, memberID)
	if err != nil {
		return nil, err
	}

	monthStart := time.Date(parsedMonth.Year(), parsedMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	nextMonth := monthStart.AddDate(0, 1, 0)

	summaryDto, err := uc.queryService.FetchMonthlySummaryByMember(ctx, monthStart, nextMonth, memberID)
	if err != nil {
		return nil, err
	}

	budgetDto, err := uc.queryService.FetchBudgetByMonthAndMember(ctx, monthStart, memberID)
	if err != nil {
		return nil, err
	}

	breakdownRows, err := uc.queryService.FetchExpenseCategoryBreakdownByMonthAndMember(ctx, monthStart, nextMonth, memberID)
	if err != nil {
		return nil, err
	}

	recentIncomeRows, err := uc.queryService.FetchRecentTransactionsByMonthAndMember(ctx, monthStart, nextMonth, memberID, "income", recentTransactionsLimit)
	if err != nil {
		return nil, err
	}
	recentExpenseRows, err := uc.queryService.FetchRecentTransactionsByMonthAndMember(ctx, monthStart, nextMonth, memberID, "expense", recentTransactionsLimit)
	if err != nil {
		return nil, err
	}

	budget := api.FetchFinanceOverviewResponseDataBudget{
		HasBudget:       false,
		MonthlyLimit:    nil,
		SpentAmount:     summaryDto.TotalExpense,
		RemainingAmount: nil,
	}
	if budgetDto != nil {
		limit := int64(budgetDto.MonthlyLimit)
		remaining := limit - summaryDto.TotalExpense
		budget.HasBudget = true
		budget.MonthlyLimit = &limit
		budget.RemainingAmount = &remaining
	}

	categoryBreakdown := make([]api.FetchFinanceOverviewResponseDataCategoryBreakdownInner, len(breakdownRows))
	for i, row := range breakdownRows {
		categoryBreakdown[i] = api.FetchFinanceOverviewResponseDataCategoryBreakdownInner{
			Category:         api.FinanceTransactionCategory(row.Category),
			TotalAmount:      row.TotalAmount,
			TransactionCount: row.TransactionCount,
		}
	}

	recentIncomeItems := mapRecentTransactions(recentIncomeRows)
	recentIncome := make([]api.FetchFinanceOverviewResponseDataRecentIncomeInner, len(recentIncomeItems))
	for i, item := range recentIncomeItems {
		recentIncome[i] = api.FetchFinanceOverviewResponseDataRecentIncomeInner(item)
	}
	recentExpenseItems := mapRecentTransactions(recentExpenseRows)
	recentExpense := make([]api.FetchFinanceOverviewResponseDataRecentExpenseInner, len(recentExpenseItems))
	for i, item := range recentExpenseItems {
		recentExpense[i] = api.FetchFinanceOverviewResponseDataRecentExpenseInner(item)
	}

	return &api.FetchFinanceOverviewResponse{
		Data: api.FetchFinanceOverviewResponseData{
			Month: month,
			Summary: api.FetchFinanceOverviewResponseDataSummary{
				TotalExpense:     summaryDto.TotalExpense,
				TotalIncome:      summaryDto.TotalIncome,
				NetBalance:       summaryDto.TotalIncome - summaryDto.TotalExpense,
				TransactionCount: summaryDto.TransactionCount,
			},
			Budget:            budget,
			CategoryBreakdown: categoryBreakdown,
			RecentIncome:      recentIncome,
			RecentExpense:     recentExpense,
		},
	}, nil
}

func (uc *FetchFinanceOverviewUseCase) validateParams(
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
