package finance_controller_test

import (
	"encoding/json"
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

func TestFinanceController_CreateFinanceBudget(t *testing.T) {
	t.Run("Normal_CreateBudgetSuccess", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)

		payload := api.CreateFinanceBudgetRequest{
			MemberId:     member.ID,
			Month:        "2026-12",
			MonthlyLimit: 15000000,
		}

		req := shared.NewRequest(t, admin, http.MethodPost, "/finance/budgets", payload)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var res api.MessageOnlyResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Equal(t, financeusecase.CreateFinanceBudgetUseCaseSuccessMessage, res.Message)

		var saved dbmodel.FinanceBudget
		require.NoError(t, shared.TestDB.First(&saved).Error)
		assert.Equal(t, member.ID, saved.MemberID)
		assert.Equal(t, "2026-12-01", saved.BudgetMonth.Format(time.DateOnly))
		assert.Equal(t, uint64(15000000), saved.MonthlyLimit)
	})

	t.Run("Error_DuplicateBudgetInSameMonthForMember", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)
		factory.NewFinanceBudgetFactory().
			WithMemberID(member.ID).
			WithBudgetMonth(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)).
			WithMonthlyLimit(10000000).
			MustInsert(shared.TestDB)

		payload := api.CreateFinanceBudgetRequest{
			MemberId:     member.ID,
			Month:        "2026-12",
			MonthlyLimit: 15000000,
		}

		req := shared.NewRequest(t, admin, http.MethodPost, "/finance/budgets", payload)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), financebudget.ErrBudgetAlreadyExists.Error())
	})

	t.Run("Error_InvalidMonth_MemberID_MonthlyLimit", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)

		// Invalid month format
		reqBadMonth := shared.NewRequest(t, admin, http.MethodPost, "/finance/budgets", api.CreateFinanceBudgetRequest{
			MemberId:     member.ID,
			Month:        "2026-13",
			MonthlyLimit: 100000,
		})
		wBadMonth := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wBadMonth, reqBadMonth)
		assert.Equal(t, http.StatusBadRequest, wBadMonth.Code)

		// Invalid memberId
		reqBadMember := shared.NewRequest(t, admin, http.MethodPost, "/finance/budgets", api.CreateFinanceBudgetRequest{
			MemberId:     999999,
			Month:        "2026-12",
			MonthlyLimit: 100000,
		})
		wBadMember := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wBadMember, reqBadMember)
		assert.Equal(t, http.StatusBadRequest, wBadMember.Code)
		assert.Contains(t, wBadMember.Body.String(), "The specified finance member ID is invalid.")

		// MonthlyLimit <= 0
		reqZeroLimit := shared.NewRequest(t, admin, http.MethodPost, "/finance/budgets", map[string]any{
			"memberId":     member.ID,
			"month":        "2026-12",
			"monthlyLimit": 0,
		})
		wZeroLimit := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wZeroLimit, reqZeroLimit)
		assert.Equal(t, http.StatusBadRequest, wZeroLimit.Code)
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		req := shared.NewUnAuthRequest(t, http.MethodPost, "/finance/budgets", map[string]any{
			"memberId":     1,
			"month":        "2026-12",
			"monthlyLimit": 150000,
		})
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
