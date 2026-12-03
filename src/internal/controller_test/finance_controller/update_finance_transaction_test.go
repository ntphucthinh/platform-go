package finance_controller_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	api "platform-go/generated/api"
	"platform-go/internal/controller_test/shared"
	financetransaction "platform-go/internal/domain/finance_transaction"
	"platform-go/internal/infrastructure/dbmodel"
	financeusecase "platform-go/internal/usecases/finance/usecase"
	"platform-go/tests/factory"
)

func TestFinanceController_UpdateFinanceTransaction(t *testing.T) {
	t.Run("Normal_UpdateTransactionFieldsAndClearNote", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member1 := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)

		tx := factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(45000).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)).
			WithNote("Ghi chú cũ").
			MustInsert(shared.TestDB)

		// 1. Update fields with matching memberId
		newNote := "  Thưởng cuối năm  "
		updatePayload := api.UpdateFinanceTransactionRequest{
			MemberId:        member1.ID,
			Type:            api.FinanceTransactionTypeIncome,
			Amount:          5000000,
			Category:        api.FinanceTransactionCategoryBonus,
			TransactionDate: openapi_types.Date{Time: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)},
			Note:            &newNote,
		}

		req := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/transactions/%d", tx.ID), updatePayload)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var res api.MessageOnlyResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Equal(t, financeusecase.UpdateFinanceTransactionUseCaseSuccessMessage, res.Message)

		var updated dbmodel.FinanceTransaction
		require.NoError(t, shared.TestDB.First(&updated, tx.ID).Error)
		assert.Equal(t, member1.ID, updated.MemberID)
		assert.Equal(t, "income", updated.Type)
		assert.Equal(t, uint64(5000000), updated.Amount)
		assert.Equal(t, "bonus", updated.Category)
		assert.Equal(t, "2026-11-20", updated.TransactionDate.Format(time.DateOnly))
		require.NotNil(t, updated.Note)
		assert.Equal(t, "Thưởng cuối năm", *updated.Note)

		// 2. Update clearing note to nil -> DB note must become NULL
		clearNotePayload := api.UpdateFinanceTransactionRequest{
			MemberId:        member1.ID,
			Type:            api.FinanceTransactionTypeIncome,
			Amount:          6000000,
			Category:        api.FinanceTransactionCategorySalary,
			TransactionDate: openapi_types.Date{Time: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)},
			Note:            nil,
		}
		req2 := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/transactions/%d", tx.ID), clearNotePayload)
		w2 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w2, req2)
		require.Equal(t, http.StatusOK, w2.Code, w2.Body.String())

		var cleared dbmodel.FinanceTransaction
		require.NoError(t, shared.TestDB.First(&cleared, tx.ID).Error)
		assert.Equal(t, member1.ID, cleared.MemberID)
		assert.Nil(t, cleared.Note)
		assert.Equal(t, uint64(6000000), cleared.Amount)
		assert.Equal(t, "salary", cleared.Category)
	})

	t.Run("Error_CannotUpdateTransactionBelongingToAnotherMember", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member1 := factory.NewFinanceMemberFactory().WithName("Hảo").MustInsert(shared.TestDB)
		member2 := factory.NewFinanceMemberFactory().WithName("Thịnh").MustInsert(shared.TestDB)

		txOfMember2 := factory.NewFinanceTransactionFactory().
			WithMemberID(member2.ID).
			WithType("expense").
			WithAmount(45000).
			WithCategory("food").
			WithTransactionDate(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)).
			MustInsert(shared.TestDB)

		// Member 1 tries to update transaction owned by Member 2 -> must return 400 Bad Request
		payload := api.UpdateFinanceTransactionRequest{
			MemberId:        member1.ID,
			Type:            api.FinanceTransactionTypeExpense,
			Amount:          999000,
			Category:        api.FinanceTransactionCategoryShopping,
			TransactionDate: openapi_types.Date{Time: time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)},
		}

		req := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/transactions/%d", txOfMember2.ID), payload)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), financetransaction.ErrTransactionMemberMismatch.Error())

		// Verify Member 2's transaction is completely untouched
		var check dbmodel.FinanceTransaction
		require.NoError(t, shared.TestDB.First(&check, txOfMember2.ID).Error)
		assert.Equal(t, member2.ID, check.MemberID)
		assert.Equal(t, uint64(45000), check.Amount)
		assert.Equal(t, "food", check.Category)
	})

	t.Run("Error_NotFound_NonExistentOrDeletedTransaction", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)
		deletedTx := factory.NewFinanceTransactionFactory().
			WithMemberID(member.ID).
			MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(deletedTx).Error)

		payload := api.UpdateFinanceTransactionRequest{
			MemberId:        member.ID,
			Type:            api.FinanceTransactionTypeExpense,
			Amount:          50000,
			Category:        api.FinanceTransactionCategoryFood,
			TransactionDate: openapi_types.Date{Time: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)},
		}

		for _, id := range []int64{999999, deletedTx.ID, -1} {
			req := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/transactions/%d", id), payload)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			assert.Equal(t, http.StatusNotFound, w.Code, "id=%d body=%s", id, w.Body.String())
		}
	})

	t.Run("Error_ValidationFailure_MemberID_CategoryGroup_Note", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)
		tx := factory.NewFinanceTransactionFactory().
			WithMemberID(member.ID).
			WithType("expense").
			WithAmount(45000).
			WithCategory("food").
			MustInsert(shared.TestDB)

		txDate := openapi_types.Date{Time: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}

		// Non-existent memberId
		badMemberPayload := api.UpdateFinanceTransactionRequest{
			MemberId:        999999,
			Type:            api.FinanceTransactionTypeExpense,
			Amount:          100000,
			Category:        api.FinanceTransactionCategoryFood,
			TransactionDate: txDate,
		}
		reqBadMember := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/transactions/%d", tx.ID), badMemberPayload)
		wBadMember := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wBadMember, reqBadMember)
		require.Equal(t, http.StatusBadRequest, wBadMember.Code, wBadMember.Body.String())
		assert.Contains(t, wBadMember.Body.String(), "The specified finance member ID is invalid.")

		// Category mismatch: expense + salary
		mismatchPayload := api.UpdateFinanceTransactionRequest{
			MemberId:        member.ID,
			Type:            api.FinanceTransactionTypeExpense,
			Amount:          100000,
			Category:        api.FinanceTransactionCategorySalary,
			TransactionDate: txDate,
		}
		reqMismatch := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/transactions/%d", tx.ID), mismatchPayload)
		wMismatch := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wMismatch, reqMismatch)
		require.Equal(t, http.StatusBadRequest, wMismatch.Code, wMismatch.Body.String())
		assert.Contains(t, wMismatch.Body.String(), financetransaction.ErrCategoryTypeMismatch.Error())

		// Note > 500 chars
		longNote := strings.Repeat("x", 501)
		longNotePayload := api.UpdateFinanceTransactionRequest{
			MemberId:        member.ID,
			Type:            api.FinanceTransactionTypeExpense,
			Amount:          100000,
			Category:        api.FinanceTransactionCategoryFood,
			TransactionDate: txDate,
			Note:            &longNote,
		}
		reqLong := shared.NewRequest(t, admin, http.MethodPut, fmt.Sprintf("/finance/transactions/%d", tx.ID), longNotePayload)
		wLong := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wLong, reqLong)
		assert.Equal(t, http.StatusBadRequest, wLong.Code)
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		payload := map[string]any{
			"memberId":        1,
			"type":            "expense",
			"amount":          45000,
			"category":        "food",
			"transactionDate": "2026-11-26",
		}
		req := shared.NewUnAuthRequest(t, http.MethodPut, "/finance/transactions/1", payload)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
