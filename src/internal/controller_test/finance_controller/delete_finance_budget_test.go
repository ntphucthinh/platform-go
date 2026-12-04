package finance_controller_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	api "platform-go/generated/api"
	"platform-go/internal/controller_test/shared"
	financebudget "platform-go/internal/domain/finance_budget"
	"platform-go/internal/infrastructure/dbmodel"
	financeusecase "platform-go/internal/usecases/finance/usecase"
	"platform-go/tests/factory"
)

func TestFinanceController_DeleteFinanceBudget(t *testing.T) {
	t.Run("Normal_DeleteFinanceBudgetSuccess", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)
		budget := factory.NewFinanceBudgetFactory().WithMemberID(member.ID).MustInsert(shared.TestDB)

		path := fmt.Sprintf("/finance/budgets/%d?memberId=%d", budget.ID, member.ID)
		req := shared.NewRequest(t, admin, http.MethodDelete, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var res api.MessageOnlyResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Equal(t, financeusecase.DeleteFinanceBudgetUseCaseSuccessMessage, res.Message)

		var check dbmodel.FinanceBudget
		err := shared.TestDB.First(&check, budget.ID).Error
		assert.Error(t, err, "budget should be soft-deleted")

		var unscoped dbmodel.FinanceBudget
		require.NoError(t, shared.TestDB.Unscoped().First(&unscoped, budget.ID).Error)
		assert.True(t, unscoped.DeletedAt.Valid)
	})

	t.Run("Error_CannotDeleteBudgetBelongingToAnotherMember", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member1 := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)
		member2 := factory.NewFinanceMemberFactory().WithName("Thịnh").MustInsert(shared.TestDB)
		budgetOfMember2 := factory.NewFinanceBudgetFactory().WithMemberID(member2.ID).MustInsert(shared.TestDB)

		path := fmt.Sprintf("/finance/budgets/%d?memberId=%d", budgetOfMember2.ID, member1.ID)
		req := shared.NewRequest(t, admin, http.MethodDelete, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), financebudget.ErrBudgetMemberMismatch.Error())

		var check dbmodel.FinanceBudget
		require.NoError(t, shared.TestDB.First(&check, budgetOfMember2.ID).Error)
	})

	t.Run("Error_MissingOrInvalidMemberId", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)
		budget := factory.NewFinanceBudgetFactory().WithMemberID(member.ID).MustInsert(shared.TestDB)

		reqMissing := shared.NewRequest(t, admin, http.MethodDelete, fmt.Sprintf("/finance/budgets/%d", budget.ID), nil)
		wMissing := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wMissing, reqMissing)
		assert.Equal(t, http.StatusBadRequest, wMissing.Code)

		for _, badMemberID := range []int64{0, -1, 999999} {
			reqBad := shared.NewRequest(t, admin, http.MethodDelete, fmt.Sprintf("/finance/budgets/%d?memberId=%d", budget.ID, badMemberID), nil)
			wBad := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(wBad, reqBad)
			assert.Equal(t, http.StatusBadRequest, wBad.Code)
		}
	})

	t.Run("Error_NotFound_NonExistentOrAlreadyDeleted", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)
		budget := factory.NewFinanceBudgetFactory().WithMemberID(member.ID).MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(budget).Error)

		for _, id := range []int64{999999, budget.ID, -1} {
			req := shared.NewRequest(t, admin, http.MethodDelete, fmt.Sprintf("/finance/budgets/%d?memberId=%d", id, member.ID), nil)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			assert.Equal(t, http.StatusNotFound, w.Code, "id=%d", id)
		}
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		req := shared.NewUnAuthRequest(t, http.MethodDelete, "/finance/budgets/1?memberId=1", nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
