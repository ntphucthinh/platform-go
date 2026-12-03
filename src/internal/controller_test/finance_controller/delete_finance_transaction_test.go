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
	financetransaction "platform-go/internal/domain/finance_transaction"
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

		path := fmt.Sprintf("/finance/transactions/%d?memberId=%d", tx.ID, member.ID)
		req := shared.NewRequest(t, admin, http.MethodDelete, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var res api.MessageOnlyResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Equal(t, financeusecase.DeleteFinanceTransactionUseCaseSuccessMessage, res.Message)

		var check dbmodel.FinanceTransaction
		err := shared.TestDB.First(&check, tx.ID).Error
		assert.Error(t, err, "transaction should be soft-deleted")

		var unscoped dbmodel.FinanceTransaction
		require.NoError(t, shared.TestDB.Unscoped().First(&unscoped, tx.ID).Error)
		assert.True(t, unscoped.DeletedAt.Valid)
	})

	t.Run("Error_CannotDeleteTransactionBelongingToAnotherMember", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member1 := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)
		member2 := factory.NewFinanceMemberFactory().WithName("Thịnh").MustInsert(shared.TestDB)

		txOfMember2 := factory.NewFinanceTransactionFactory().
			WithMemberID(member2.ID).
			WithAmount(55000).
			MustInsert(shared.TestDB)

		// Member 1 attempts to delete Member 2's transaction -> must fail with 400 Bad Request
		path := fmt.Sprintf("/finance/transactions/%d?memberId=%d", txOfMember2.ID, member1.ID)
		req := shared.NewRequest(t, admin, http.MethodDelete, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), financetransaction.ErrTransactionMemberMismatch.Error())

		// Verify transaction still exists
		var check dbmodel.FinanceTransaction
		require.NoError(t, shared.TestDB.First(&check, txOfMember2.ID).Error)
	})

	t.Run("Error_MissingOrInvalidMemberId", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)
		tx := factory.NewFinanceTransactionFactory().WithMemberID(member.ID).MustInsert(shared.TestDB)

		// Missing memberId query param
		reqMissing := shared.NewRequest(t, admin, http.MethodDelete, fmt.Sprintf("/finance/transactions/%d", tx.ID), nil)
		wMissing := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wMissing, reqMissing)
		assert.Equal(t, http.StatusBadRequest, wMissing.Code)

		// Invalid / non-existent memberId
		for _, badMemberID := range []int64{0, -1, 999999} {
			reqBad := shared.NewRequest(t, admin, http.MethodDelete, fmt.Sprintf("/finance/transactions/%d?memberId=%d", tx.ID, badMemberID), nil)
			wBad := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(wBad, reqBad)
			assert.Equal(t, http.StatusBadRequest, wBad.Code)
		}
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
			req := shared.NewRequest(t, admin, http.MethodDelete, fmt.Sprintf("/finance/transactions/%d?memberId=%d", id, member.ID), nil)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			assert.Equal(t, http.StatusNotFound, w.Code, "id=%d body=%s", id, w.Body.String())
		}
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		req := shared.NewUnAuthRequest(t, http.MethodDelete, "/finance/transactions/1?memberId=1", nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
