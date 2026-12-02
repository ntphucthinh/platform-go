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
	"platform-go/internal/infrastructure/dbmodel"
	financeusecase "platform-go/internal/usecases/finance/usecase"
	"platform-go/tests/factory"
)

func TestFinanceController_DeleteFinanceTransaction(t *testing.T) {
	t.Run("Normal_DeleteFinanceTransactionSuccess", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().
			WithName("Hảo").
			MustInsert(shared.TestDB)

		tx := factory.NewFinanceTransactionFactory().
			WithMemberID(member.ID).
			WithType("expense").
			WithAmount(45000).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)).
			WithNote("Cà phê muối").
			MustInsert(shared.TestDB)

		req := shared.NewRequest(t, admin, http.MethodDelete, fmt.Sprintf("/finance/transactions/%d", tx.ID), nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var res api.MessageOnlyResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Equal(t, financeusecase.DeleteFinanceTransactionUseCaseSuccessMessage, res.Message)

		// Active lookup must fail
		var check dbmodel.FinanceTransaction
		err := shared.TestDB.First(&check, tx.ID).Error
		assert.Error(t, err, "transaction should be soft-deleted")

		// Unscoped lookup must confirm deleted_at is populated
		var unscoped dbmodel.FinanceTransaction
		require.NoError(t, shared.TestDB.Unscoped().First(&unscoped, tx.ID).Error)
		assert.True(t, unscoped.DeletedAt.Valid)
	})

	t.Run("Error_NotFound_NonExistentOrAlreadyDeleted", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)
		tx := factory.NewFinanceTransactionFactory().
			WithMemberID(member.ID).
			MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(tx).Error)

		for _, id := range []int64{999999, tx.ID, -1} {
			req := shared.NewRequest(t, admin, http.MethodDelete, fmt.Sprintf("/finance/transactions/%d", id), nil)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			assert.Equal(t, http.StatusNotFound, w.Code, "id=%d body=%s", id, w.Body.String())
		}
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		req := shared.NewUnAuthRequest(t, http.MethodDelete, "/finance/transactions/1", nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
