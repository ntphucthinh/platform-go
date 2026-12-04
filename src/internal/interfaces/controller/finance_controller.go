package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	api "platform-go/generated/api"
	"platform-go/internal/common"
	financebudget "platform-go/internal/domain/finance_budget"
	financetransaction "platform-go/internal/domain/finance_transaction"
	financeusecase "platform-go/internal/usecases/finance/usecase"
)

type FinanceController interface {
	FetchFinanceOverview(c *gin.Context, params api.FetchFinanceOverviewParams)
	FetchFinanceTransactions(c *gin.Context, params api.FetchFinanceTransactionsParams)
	CreateFinanceTransaction(c *gin.Context)
	UpdateFinanceTransaction(c *gin.Context, transactionID int64)
	DeleteFinanceTransaction(c *gin.Context, transactionID int64, params api.DeleteFinanceTransactionParams)
	FetchFinanceBudgets(c *gin.Context, params api.FetchFinanceBudgetsParams)
	CreateFinanceBudget(c *gin.Context)
	UpdateFinanceBudget(c *gin.Context, budgetID int64)
	DeleteFinanceBudget(c *gin.Context, budgetID int64, params api.DeleteFinanceBudgetParams)
}

type financeController struct {
	fetchFinanceOverviewUseCase     *financeusecase.FetchFinanceOverviewUseCase
	fetchFinanceTransactionsUseCase *financeusecase.FetchFinanceTransactionsUseCase
	createFinanceTransactionUseCase *financeusecase.CreateFinanceTransactionUseCase
	updateFinanceTransactionUseCase *financeusecase.UpdateFinanceTransactionUseCase
	deleteFinanceTransactionUseCase *financeusecase.DeleteFinanceTransactionUseCase
	fetchFinanceBudgetsUseCase      *financeusecase.FetchFinanceBudgetsUseCase
	createFinanceBudgetUseCase      *financeusecase.CreateFinanceBudgetUseCase
	updateFinanceBudgetUseCase      *financeusecase.UpdateFinanceBudgetUseCase
	deleteFinanceBudgetUseCase      *financeusecase.DeleteFinanceBudgetUseCase
}

func NewFinanceController(
	fetchFinanceOverviewUseCase *financeusecase.FetchFinanceOverviewUseCase,
	fetchFinanceTransactionsUseCase *financeusecase.FetchFinanceTransactionsUseCase,
	createFinanceTransactionUseCase *financeusecase.CreateFinanceTransactionUseCase,
	updateFinanceTransactionUseCase *financeusecase.UpdateFinanceTransactionUseCase,
	deleteFinanceTransactionUseCase *financeusecase.DeleteFinanceTransactionUseCase,
	fetchFinanceBudgetsUseCase *financeusecase.FetchFinanceBudgetsUseCase,
	createFinanceBudgetUseCase *financeusecase.CreateFinanceBudgetUseCase,
	updateFinanceBudgetUseCase *financeusecase.UpdateFinanceBudgetUseCase,
	deleteFinanceBudgetUseCase *financeusecase.DeleteFinanceBudgetUseCase,
) FinanceController {
	return &financeController{
		fetchFinanceOverviewUseCase:     fetchFinanceOverviewUseCase,
		fetchFinanceTransactionsUseCase: fetchFinanceTransactionsUseCase,
		createFinanceTransactionUseCase: createFinanceTransactionUseCase,
		updateFinanceTransactionUseCase: updateFinanceTransactionUseCase,
		deleteFinanceTransactionUseCase: deleteFinanceTransactionUseCase,
		fetchFinanceBudgetsUseCase:      fetchFinanceBudgetsUseCase,
		createFinanceBudgetUseCase:      createFinanceBudgetUseCase,
		updateFinanceBudgetUseCase:      updateFinanceBudgetUseCase,
		deleteFinanceBudgetUseCase:      deleteFinanceBudgetUseCase,
	}
}

// Get finance overview for a month and member
// (GET /finance/overview)
func (con *financeController) FetchFinanceOverview(c *gin.Context, params api.FetchFinanceOverviewParams) {
	res, err := con.fetchFinanceOverviewUseCase.Execute(c.Request.Context(), params.Month, params.MemberId)
	if err != nil {
		if errors.Is(err, financeusecase.ErrInvalidYearMonth) ||
			errors.Is(err, financeusecase.ErrInvalidMemberID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to fetch finance overview")
		return
	}

	c.JSON(http.StatusOK, res)
}

// Get finance transactions by month and member
// (GET /finance/transactions)
func (con *financeController) FetchFinanceTransactions(c *gin.Context, params api.FetchFinanceTransactionsParams) {
	res, err := con.fetchFinanceTransactionsUseCase.Execute(c.Request.Context(), params.YearMonth, params.MemberId)
	if err != nil {
		if errors.Is(err, financeusecase.ErrInvalidYearMonth) ||
			errors.Is(err, financeusecase.ErrInvalidMemberID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to fetch finance transactions")
		return
	}

	c.JSON(http.StatusOK, res)
}

// Create a new finance transaction
// (POST /finance/transactions)
func (con *financeController) CreateFinanceTransaction(c *gin.Context) {
	var request api.CreateFinanceTransactionRequest
	if err := common.BindJSON(c, &request); err != nil {
		return
	}

	res, err := con.createFinanceTransactionUseCase.Execute(c.Request.Context(), request)
	if err != nil {
		if isDomainFinanceTransactionValidationError(err) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to create finance transaction")
		return
	}

	c.JSON(http.StatusOK, res)
}

// Update a finance transaction
// (PUT /finance/transactions/{transactionID})
func (con *financeController) UpdateFinanceTransaction(c *gin.Context, transactionID int64) {
	var request api.UpdateFinanceTransactionRequest
	if err := common.BindJSON(c, &request); err != nil {
		return
	}

	res, err := con.updateFinanceTransactionUseCase.Execute(c.Request.Context(), transactionID, request)
	if err != nil {
		if errors.Is(err, financeusecase.ErrFinanceTransactionNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Finance transaction not found"})
			return
		}
		if isDomainFinanceTransactionValidationError(err) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to update finance transaction")
		return
	}

	c.JSON(http.StatusOK, res)
}

// Delete a finance transaction
// (DELETE /finance/transactions/{transactionID})
func (con *financeController) DeleteFinanceTransaction(c *gin.Context, transactionID int64, params api.DeleteFinanceTransactionParams) {
	res, err := con.deleteFinanceTransactionUseCase.Execute(c.Request.Context(), transactionID, params.MemberId)
	if err != nil {
		if errors.Is(err, financeusecase.ErrFinanceTransactionNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Finance transaction not found"})
			return
		}
		if errors.Is(err, financeusecase.ErrInvalidMemberID) ||
			isDomainFinanceTransactionValidationError(err) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to delete finance transaction")
		return
	}

	c.JSON(http.StatusOK, res)
}

// Get finance budget and monthly summary
// (GET /finance/budgets)
func (con *financeController) FetchFinanceBudgets(c *gin.Context, params api.FetchFinanceBudgetsParams) {
	res, err := con.fetchFinanceBudgetsUseCase.Execute(c.Request.Context(), params.Month, params.MemberId)
	if err != nil {
		if errors.Is(err, financeusecase.ErrInvalidYearMonth) ||
			errors.Is(err, financeusecase.ErrInvalidMemberID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to fetch finance budgets")
		return
	}

	c.JSON(http.StatusOK, res)
}

// Create a finance budget
// (POST /finance/budgets)
func (con *financeController) CreateFinanceBudget(c *gin.Context) {
	var request api.CreateFinanceBudgetRequest
	if err := common.BindJSON(c, &request); err != nil {
		return
	}

	res, err := con.createFinanceBudgetUseCase.Execute(c.Request.Context(), request)
	if err != nil {
		if isDomainFinanceBudgetValidationError(err) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to create finance budget")
		return
	}

	c.JSON(http.StatusOK, res)
}

// Update a finance budget
// (PUT /finance/budgets/{budgetID})
func (con *financeController) UpdateFinanceBudget(c *gin.Context, budgetID int64) {
	var request api.UpdateFinanceBudgetRequest
	if err := common.BindJSON(c, &request); err != nil {
		return
	}

	res, err := con.updateFinanceBudgetUseCase.Execute(c.Request.Context(), budgetID, request)
	if err != nil {
		if errors.Is(err, financeusecase.ErrFinanceBudgetNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Finance budget not found"})
			return
		}
		if isDomainFinanceBudgetValidationError(err) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to update finance budget")
		return
	}

	c.JSON(http.StatusOK, res)
}

// Delete a finance budget
// (DELETE /finance/budgets/{budgetID})
func (con *financeController) DeleteFinanceBudget(c *gin.Context, budgetID int64, params api.DeleteFinanceBudgetParams) {
	res, err := con.deleteFinanceBudgetUseCase.Execute(c.Request.Context(), budgetID, params.MemberId)
	if err != nil {
		if errors.Is(err, financeusecase.ErrFinanceBudgetNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Finance budget not found"})
			return
		}
		if errors.Is(err, financeusecase.ErrInvalidMemberID) ||
			isDomainFinanceBudgetValidationError(err) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to delete finance budget")
		return
	}

	c.JSON(http.StatusOK, res)
}

func isDomainFinanceTransactionValidationError(err error) bool {
	return errors.Is(err, financetransaction.ErrInvalidMemberID) ||
		errors.Is(err, financetransaction.ErrTransactionMemberMismatch) ||
		errors.Is(err, financetransaction.ErrInvalidTransactionType) ||
		errors.Is(err, financetransaction.ErrInvalidTransactionCategory) ||
		errors.Is(err, financetransaction.ErrCategoryTypeMismatch) ||
		errors.Is(err, financetransaction.ErrInvalidAmount) ||
		errors.Is(err, financetransaction.ErrInvalidTransactionDate) ||
		errors.Is(err, financetransaction.ErrNoteTooLong)
}

func isDomainFinanceBudgetValidationError(err error) bool {
	return errors.Is(err, financebudget.ErrInvalidMemberID) ||
		errors.Is(err, financebudget.ErrBudgetMemberMismatch) ||
		errors.Is(err, financebudget.ErrInvalidBudgetMonth) ||
		errors.Is(err, financebudget.ErrInvalidMonthlyLimit) ||
		errors.Is(err, financebudget.ErrBudgetAlreadyExists)
}
