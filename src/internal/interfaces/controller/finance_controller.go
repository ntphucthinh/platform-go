package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	api "platform-go/generated/api"
	"platform-go/internal/common"
	financetransaction "platform-go/internal/domain/finance_transaction"
	financeusecase "platform-go/internal/usecases/finance/usecase"
)

type FinanceController interface {
	FetchFinanceTransactions(c *gin.Context, params api.FetchFinanceTransactionsParams)
	CreateFinanceTransaction(c *gin.Context)
	DeleteFinanceTransaction(c *gin.Context, transactionID int64)
}

type financeController struct {
	fetchFinanceTransactionsUseCase *financeusecase.FetchFinanceTransactionsUseCase
	createFinanceTransactionUseCase *financeusecase.CreateFinanceTransactionUseCase
	deleteFinanceTransactionUseCase *financeusecase.DeleteFinanceTransactionUseCase
}

func NewFinanceController(
	fetchFinanceTransactionsUseCase *financeusecase.FetchFinanceTransactionsUseCase,
	createFinanceTransactionUseCase *financeusecase.CreateFinanceTransactionUseCase,
	deleteFinanceTransactionUseCase *financeusecase.DeleteFinanceTransactionUseCase,
) FinanceController {
	return &financeController{
		fetchFinanceTransactionsUseCase: fetchFinanceTransactionsUseCase,
		createFinanceTransactionUseCase: createFinanceTransactionUseCase,
		deleteFinanceTransactionUseCase: deleteFinanceTransactionUseCase,
	}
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
		if errors.Is(err, financetransaction.ErrInvalidMemberID) ||
			errors.Is(err, financetransaction.ErrInvalidTransactionType) ||
			errors.Is(err, financetransaction.ErrInvalidTransactionCategory) ||
			errors.Is(err, financetransaction.ErrCategoryTypeMismatch) ||
			errors.Is(err, financetransaction.ErrInvalidAmount) ||
			errors.Is(err, financetransaction.ErrInvalidTransactionDate) ||
			errors.Is(err, financetransaction.ErrNoteTooLong) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to create finance transaction")
		return
	}

	c.JSON(http.StatusOK, res)
}

// Delete a finance transaction
// (DELETE /finance/transactions/{transactionID})
func (con *financeController) DeleteFinanceTransaction(c *gin.Context, transactionID int64) {
	res, err := con.deleteFinanceTransactionUseCase.Execute(c.Request.Context(), transactionID)
	if err != nil {
		if errors.Is(err, financeusecase.ErrFinanceTransactionNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Finance transaction not found"})
			return
		}
		common.IsErrorWithMessage(c, err, "Failed to delete finance transaction")
		return
	}

	c.JSON(http.StatusOK, res)
}
