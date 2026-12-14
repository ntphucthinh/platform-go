package finance_controller_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	api "platform-go/generated/api"
	"platform-go/internal/controller_test/shared"
	"platform-go/tests/factory"
)

func TestFinanceController_FetchFinanceOverview(t *testing.T) {
	t.Run("Normal_OverviewWithBudgetAndCategoryBreakdownAndTop5RecentTransactions", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member1 := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)
		member2 := factory.NewFinanceMemberFactory().WithName("Thịnh").MustInsert(shared.TestDB)

		// Configure budget for 2026-11
		factory.NewFinanceBudgetFactory().
			WithMemberID(member1.ID).
			WithBudgetMonth(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)).
			WithMonthlyLimit(15000000).
			MustInsert(shared.TestDB)

		// Create transactions in 2026-11 for member1 (to test independent top-5 limits by type)
		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("income").
			WithAmount(32200000).
			WithCategory("salary").
			WithTransactionDate(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)).
			WithNote("Lương tháng 11").
			MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(2000000).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)).
			WithNote("Đi siêu thị").
			MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(2040000).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)).
			WithNote("Ăn uống").
			MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(3850000).
			WithCategory("utilities").
			WithTransactionDate(time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)).
			WithNote("Điện nước internet").
			MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(3000000).
			WithCategory("shopping").
			WithTransactionDate(time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)).
			WithNote("Mua sắm").
			MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(1740000).
			WithCategory("transport").
			WithTransactionDate(time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)).
			WithNote("Di chuyển").
			MustInsert(shared.TestDB)

		// Soft-deleted transaction (must be excluded)
		deletedTx := factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(999999).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(deletedTx).Error)

		// Another member's transaction (must be excluded)
		factory.NewFinanceTransactionFactory().
			WithMemberID(member2.ID).
			WithType("expense").
			WithAmount(500000).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)

		// Another month's transaction for member1 (must be excluded from summary and both recent lists)
		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(750000).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)).
			WithNote("Giao dịch tháng 12").
			MustInsert(shared.TestDB)

		path := fmt.Sprintf("/finance/overview?month=2026-11&memberId=%d", member1.ID)
		req := shared.NewRequest(t, admin, http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var res api.FetchFinanceOverviewResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))

		assert.Equal(t, "2026-11", res.Data.Month)
		assert.Equal(t, int64(12630000), res.Data.Summary.TotalExpense)
		assert.Equal(t, int64(32200000), res.Data.Summary.TotalIncome)
		assert.Equal(t, int64(19570000), res.Data.Summary.NetBalance)
		assert.Equal(t, 6, res.Data.Summary.TransactionCount)

		// Budget checks
		assert.True(t, res.Data.Budget.HasBudget)
		require.NotNil(t, res.Data.Budget.MonthlyLimit)
		assert.Equal(t, int64(15000000), *res.Data.Budget.MonthlyLimit)
		assert.Equal(t, int64(12630000), res.Data.Budget.SpentAmount)
		require.NotNil(t, res.Data.Budget.RemainingAmount)
		assert.Equal(t, int64(2370000), *res.Data.Budget.RemainingAmount)

		// Category breakdown (expense only, sorted by totalAmount DESC)
		require.Len(t, res.Data.CategoryBreakdown, 4)
		assert.Equal(t, api.FinanceTransactionCategoryFood, res.Data.CategoryBreakdown[0].Category)
		assert.Equal(t, int64(4040000), res.Data.CategoryBreakdown[0].TotalAmount)
		assert.Equal(t, 2, res.Data.CategoryBreakdown[0].TransactionCount)

		assert.Equal(t, api.FinanceTransactionCategoryUtilities, res.Data.CategoryBreakdown[1].Category)
		assert.Equal(t, int64(3850000), res.Data.CategoryBreakdown[1].TotalAmount)
		assert.Equal(t, 1, res.Data.CategoryBreakdown[1].TransactionCount)

		// Recent income and expense are independently limited to 5, newest first.
		require.Len(t, res.Data.RecentIncome, 1)
		assert.Equal(t, "2026-11-01", res.Data.RecentIncome[0].Date)
		assert.Equal(t, int64(32200000), res.Data.RecentIncome[0].Amount)
		require.Len(t, res.Data.RecentExpense, 5)
		assert.Equal(t, "2026-11-26", res.Data.RecentExpense[0].Date)
		assert.Equal(t, int64(1740000), res.Data.RecentExpense[0].Amount)
		assert.Equal(t, "2026-11-20", res.Data.RecentExpense[1].Date)
		assert.Equal(t, "2026-11-15", res.Data.RecentExpense[2].Date)
		assert.Equal(t, "2026-11-10", res.Data.RecentExpense[3].Date)
		assert.Equal(t, "2026-11-05", res.Data.RecentExpense[4].Date)
		_, parseErr := time.Parse(time.RFC3339, res.Data.RecentExpense[0].CreatedAt)
		assert.NoError(t, parseErr)
	})

	t.Run("Normal_NoBudgetConfiguredAndEmptyMonth", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)

		path := fmt.Sprintf("/finance/overview?month=2026-11&memberId=%d", member.ID)
		req := shared.NewRequest(t, admin, http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		raw := w.Body.String()
		assert.Contains(t, raw, `"monthlyLimit":null`)
		assert.Contains(t, raw, `"remainingAmount":null`)
		assert.Contains(t, raw, `"categoryBreakdown":[]`)
		assert.Contains(t, raw, `"recentIncome":[]`)
		assert.Contains(t, raw, `"recentExpense":[]`)

		var res api.FetchFinanceOverviewResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.False(t, res.Data.Budget.HasBudget)
		assert.Nil(t, res.Data.Budget.MonthlyLimit)
		assert.Nil(t, res.Data.Budget.RemainingAmount)
		assert.Equal(t, int64(0), res.Data.Budget.SpentAmount)
		assert.Equal(t, int64(0), res.Data.Summary.TotalExpense)
		assert.Equal(t, int64(0), res.Data.Summary.TotalIncome)
		assert.Equal(t, int64(0), res.Data.Summary.NetBalance)
		assert.Equal(t, 0, res.Data.Summary.TransactionCount)
	})

	t.Run("Error_MissingOrInvalidParams", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)

		// Missing month
		req1 := shared.NewRequest(t, admin, http.MethodGet, fmt.Sprintf("/finance/overview?memberId=%d", member.ID), nil)
		w1 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w1, req1)
		assert.Equal(t, http.StatusBadRequest, w1.Code)

		// Missing memberId
		req2 := shared.NewRequest(t, admin, http.MethodGet, "/finance/overview?month=2026-11", nil)
		w2 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w2, req2)
		assert.Equal(t, http.StatusBadRequest, w2.Code)

		// Invalid month
		req3 := shared.NewRequest(t, admin, http.MethodGet, fmt.Sprintf("/finance/overview?month=2026-13&memberId=%d", member.ID), nil)
		w3 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w3, req3)
		assert.Equal(t, http.StatusBadRequest, w3.Code)

		// Invalid memberId
		req4 := shared.NewRequest(t, admin, http.MethodGet, "/finance/overview?month=2026-11&memberId=999999", nil)
		w4 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w4, req4)
		assert.Equal(t, http.StatusBadRequest, w4.Code)
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		req := shared.NewUnAuthRequest(t, http.MethodGet, "/finance/overview?month=2026-11&memberId=1", nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
