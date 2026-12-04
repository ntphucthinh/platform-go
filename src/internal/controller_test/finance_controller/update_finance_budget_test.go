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
	financebudget "platform-go/internal/domain/finance_budget"
	"platform-go/internal/infrastructure/dbmodel"
	financeusecase "platform-go/internal/usecases/finance/usecase"
	"platform-go/tests/factory"
)

func TestFinanceController_UpdateFinanceBudget(t *testing.T) {
	t.Run("Normal_UpdateBudgetSuccess", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)
		budget := factory.NewFinanceBudgetFactory().
			WithMemberID(member.ID).
			WithBudgetMonth(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)).
			WithMonthlyLimit(10000000).
			MustInsert(shared.TestDB)

		payload := api.UpdateFinanceBudgetRequest{
			MemberId:     member.ID,
			MonthlyLimit: 20000000,
		}

		req := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/budgets/%d", budget.ID), payload)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var res api.MessageOnlyResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Equal(t, financeusecase.UpdateFinanceBudgetUseCaseSuccessMessage, res.Message)

		var updated dbmodel.FinanceBudget
		require.NoError(t, shared.TestDB.First(&updated, budget.ID).Error)
		assert.Equal(t, member.ID, updated.MemberID)
		assert.Equal(t, uint64(20000000), updated.MonthlyLimit)
	})

	t.Run("Error_CannotUpdateBudgetBelongingToAnotherMember", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member1 := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)
		member2 := factory.NewFinanceMemberFactory().WithName("Thịnh").MustInsert(shared.TestDB)

		budgetOfMember2 := factory.NewFinanceBudgetFactory().
			WithMemberID(member2.ID).
			WithMonthlyLimit(12000000).
			MustInsert(shared.TestDB)

		payload := api.UpdateFinanceBudgetRequest{
			MemberId:     member1.ID,
			MonthlyLimit: 99999999,
		}

		req := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/budgets/%d", budgetOfMember2.ID), payload)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), financebudget.ErrBudgetMemberMismatch.Error())

		var check dbmodel.FinanceBudget
		require.NoError(t, shared.TestDB.First(&check, budgetOfMember2.ID).Error)
		assert.Equal(t, uint64(12000000), check.MonthlyLimit)
	})

	t.Run("Error_NotFound_NonExistentOrDeletedBudget", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)
		deletedBudget := factory.NewFinanceBudgetFactory().WithMemberID(member.ID).MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(deletedBudget).Error)

		payload := api.UpdateFinanceBudgetRequest{
			MemberId:     member.ID,
			MonthlyLimit: 15000000,
		}

		for _, id := range []int64{999999, deletedBudget.ID, -1} {
			req := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/budgets/%d", id), payload)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			assert.Equal(t, http.StatusNotFound, w.Code, "id=%d", id)
		}
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		req := shared.NewUnAuthRequest(t, http.MethodPut, "/finance/budgets/1", map[string]any{
			"memberId":     1,
			"monthlyLimit": 15000000,
		})
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
