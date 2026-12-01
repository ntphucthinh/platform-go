package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	api "platform-go/generated/api"
	"platform-go/internal/common"
	financeusecase "platform-go/internal/usecases/finance/usecase"
)

type FinanceController interface {
	FetchFinanceTransactions(c *gin.Context, params api.FetchFinanceTransactionsParams)
}

type financeController struct {
	fetchFinanceTransactionsUseCase *financeusecase.FetchFinanceTransactionsUseCase
}

func NewFinanceController(
	fetchFinanceTransactionsUseCase *financeusecase.FetchFinanceTransactionsUseCase,
) FinanceController {
	return &financeController{
		fetchFinanceTransactionsUseCase: fetchFinanceTransactionsUseCase,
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
