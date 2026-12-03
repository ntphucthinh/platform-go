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

func TestFinanceController_FetchFinanceBudgets(t *testing.T) {
	t.Run("Normal_BudgetConfiguredWithTransactions", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member1 := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)
		member2 := factory.NewFinanceMemberFactory().WithName("Thịnh").MustInsert(shared.TestDB)

		budgetMonth := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		budget := factory.NewFinanceBudgetFactory().
			WithMemberID(member1.ID).
			WithBudgetMonth(budgetMonth).
			WithMonthlyLimit(150000).
			MustInsert(shared.TestDB)

		// Budget for another month (excluded)
		factory.NewFinanceBudgetFactory().
			WithMemberID(member1.ID).
			WithBudgetMonth(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)).
			WithMonthlyLimit(999000).
			MustInsert(shared.TestDB)

		// Transactions in 2026-12 for member1
		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(1355000).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(1000000).
			WithCategory("utilities").
			WithTransactionDate(time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("income").
			WithAmount(5000000).
			WithCategory("salary").
			WithTransactionDate(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)

		// Soft-deleted transaction (excluded)
		deletedTx := factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(500000).
			WithTransactionDate(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(deletedTx).Error)

		// Another member's transaction in 2026-12 (excluded)
		factory.NewFinanceTransactionFactory().
			WithMemberID(member2.ID).
			WithType("expense").
			WithAmount(300000).
			WithTransactionDate(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)

		path := fmt.Sprintf("/finance/budgets?month=2026-12&memberId=%d", member1.ID)
		req := shared.NewRequest(t, admin, http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var res api.FetchFinanceBudgetsResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))

		assert.Equal(t, "2026-12", res.Data.Month)
		require.NotNil(t, res.Data.Budget)
		assert.Equal(t, budget.ID, res.Data.Budget.Id)
		assert.Equal(t, member1.ID, res.Data.Budget.MemberId)
		assert.Equal(t, int64(150000), res.Data.Budget.MonthlyLimit)
		assert.Equal(t, int64(2355000), res.Data.Summary.TotalExpense)
		assert.Equal(t, int64(5000000), res.Data.Summary.TotalIncome)
	})

	t.Run("Normal_NoBudgetConfiguredReturnsNullBudget", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member.ID).
			WithType("expense").
			WithAmount(2355000).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member.ID).
			WithType("income").
			WithAmount(5000000).
			WithCategory("salary").
			WithTransactionDate(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)

		path := fmt.Sprintf("/finance/budgets?month=2026-12&memberId=%d", member.ID)
		req := shared.NewRequest(t, admin, http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"budget":null`)

		var res api.FetchFinanceBudgetsResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Equal(t, "2026-12", res.Data.Month)
		assert.Nil(t, res.Data.Budget)
		assert.Equal(t, int64(2355000), res.Data.Summary.TotalExpense)
		assert.Equal(t, int64(5000000), res.Data.Summary.TotalIncome)
	})

	t.Run("Error_MissingRequiredParams", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)

		req1 := shared.NewRequest(t, admin, http.MethodGet, fmt.Sprintf("/finance/budgets?memberId=%d", member.ID), nil)
		w1 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w1, req1)
		assert.Equal(t, http.StatusBadRequest, w1.Code)

		req2 := shared.NewRequest(t, admin, http.MethodGet, "/finance/budgets?month=2026-12", nil)
		w2 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w2, req2)
		assert.Equal(t, http.StatusBadRequest, w2.Code)
	})

	t.Run("Error_InvalidMonthOrMemberId", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)

		for _, badMonth := range []string{"2026-13", "2026-00", "2026/12", "2026-1", "invalid"} {
			req := shared.NewRequest(t, admin, http.MethodGet, fmt.Sprintf("/finance/budgets?month=%s&memberId=%d", badMonth, member.ID), nil)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code, "month=%s", badMonth)
		}

		for _, badMemberID := range []int64{0, -1, 999999} {
			req := shared.NewRequest(t, admin, http.MethodGet, fmt.Sprintf("/finance/budgets?month=2026-12&memberId=%d", badMemberID), nil)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code, "memberId=%d", badMemberID)
		}
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		req := shared.NewUnAuthRequest(t, http.MethodGet, "/finance/budgets?month=2026-12&memberId=1", nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
