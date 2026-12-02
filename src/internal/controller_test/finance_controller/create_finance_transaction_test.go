package finance_controller_test

import (
	"encoding/json"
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
	"platform-go/tests/factory"
)

func TestFinanceController_CreateFinanceTransaction(t *testing.T) {
	t.Run("Normal_CreateExpenseAndIncomeTransactions_AllCategories", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().
			WithName("Hảo").
			MustInsert(shared.TestDB)

		txDate := openapi_types.Date{Time: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}

		expenseCategories := []api.FinanceTransactionCategory{
			api.FinanceTransactionCategoryFood,
			api.FinanceTransactionCategoryShopping,
			api.FinanceTransactionCategoryUtilities,
			api.FinanceTransactionCategoryHealthcare,
			api.FinanceTransactionCategoryEntertainment,
			api.FinanceTransactionCategoryTransport,
			api.FinanceTransactionCategoryOtherExpense,
		}

		for i, cat := range expenseCategories {
			note := "  Ghi chú chi tiêu  "
			payload := api.CreateFinanceTransactionRequest{
				MemberId:        member.ID,
				Type:            api.FinanceTransactionTypeExpense,
				Amount:          int64((i + 1) * 15000),
				Category:        cat,
				TransactionDate: txDate,
				Note:            &note,
			}

			req := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", payload)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code, "category=%s body=%s", cat, w.Body.String())

			var res api.MessageOnlyResponse
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
			assert.Equal(t, "Create new finance transaction successfully", res.Message)
		}

		incomeCategories := []api.FinanceTransactionCategory{
			api.FinanceTransactionCategorySalary,
			api.FinanceTransactionCategoryBonus,
			api.FinanceTransactionCategoryInvestment,
			api.FinanceTransactionCategoryOtherIncome,
		}

		for i, cat := range incomeCategories {
			var notePtr *string
			if i == 0 {
				blank := "   "
				notePtr = &blank
			}
			payload := api.CreateFinanceTransactionRequest{
				MemberId:        member.ID,
				Type:            api.FinanceTransactionTypeIncome,
				Amount:          int64((i + 1) * 1000000),
				Category:        cat,
				TransactionDate: txDate,
				Note:            notePtr,
			}

			req := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", payload)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code, "category=%s body=%s", cat, w.Body.String())
		}

		var saved []dbmodel.FinanceTransaction
		require.NoError(t, shared.TestDB.Order("id ASC").Find(&saved).Error)
		require.Len(t, saved, len(expenseCategories)+len(incomeCategories))

		// Verify trimmed note on expense and nil note on blank string
		require.NotNil(t, saved[0].Note)
		assert.Equal(t, "Ghi chú chi tiêu", *saved[0].Note)
		assert.Equal(t, "2026-11-26", saved[0].TransactionDate.Format(time.DateOnly))
		assert.Nil(t, saved[len(expenseCategories)].Note)
	})

	t.Run("Error_InvalidEnumTypeOrCategory", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)

		// Invalid type enum
		invalidTypeBody := map[string]any{
			"memberId":        member.ID,
			"type":            "transfer",
			"amount":          45000,
			"category":        "food",
			"transactionDate": "2026-11-26",
		}
		req1 := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", invalidTypeBody)
		w1 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w1, req1)
		assert.Equal(t, http.StatusBadRequest, w1.Code, w1.Body.String())
		assert.Contains(t, w1.Body.String(), `"type"`)

		// Invalid category enum
		invalidCategoryBody := map[string]any{
			"memberId":        member.ID,
			"type":            "expense",
			"amount":          45000,
			"category":        "crypto",
			"transactionDate": "2026-11-26",
		}
		req2 := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", invalidCategoryBody)
		w2 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w2, req2)
		assert.Equal(t, http.StatusBadRequest, w2.Code, w2.Body.String())
		assert.Contains(t, w2.Body.String(), `"category"`)
	})

	t.Run("Error_CategoryMismatchWithTypeGroup", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)
		txDate := openapi_types.Date{Time: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}

		// Expense type paired with income categories -> must fail
		for _, incomeCat := range []api.FinanceTransactionCategory{
			api.FinanceTransactionCategorySalary,
			api.FinanceTransactionCategoryBonus,
			api.FinanceTransactionCategoryInvestment,
			api.FinanceTransactionCategoryOtherIncome,
		} {
			payload := api.CreateFinanceTransactionRequest{
				MemberId:        member.ID,
				Type:            api.FinanceTransactionTypeExpense,
				Amount:          50000,
				Category:        incomeCat,
				TransactionDate: txDate,
			}
			req := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", payload)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			require.Equal(t, http.StatusBadRequest, w.Code, "expense+%s body=%s", incomeCat, w.Body.String())
			assert.Contains(t, w.Body.String(), financetransaction.ErrCategoryTypeMismatch.Error())
		}

		// Income type paired with expense categories -> must fail
		for _, expenseCat := range []api.FinanceTransactionCategory{
			api.FinanceTransactionCategoryFood,
			api.FinanceTransactionCategoryShopping,
			api.FinanceTransactionCategoryUtilities,
			api.FinanceTransactionCategoryHealthcare,
			api.FinanceTransactionCategoryEntertainment,
			api.FinanceTransactionCategoryTransport,
			api.FinanceTransactionCategoryOtherExpense,
		} {
			payload := api.CreateFinanceTransactionRequest{
				MemberId:        member.ID,
				Type:            api.FinanceTransactionTypeIncome,
				Amount:          500000,
				Category:        expenseCat,
				TransactionDate: txDate,
			}
			req := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", payload)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			require.Equal(t, http.StatusBadRequest, w.Code, "income+%s body=%s", expenseCat, w.Body.String())
			assert.Contains(t, w.Body.String(), financetransaction.ErrCategoryTypeMismatch.Error())
		}

		var count int64
		shared.TestDB.Model(&dbmodel.FinanceTransaction{}).Count(&count)
		assert.Zero(t, count)
	})

	t.Run("Error_InvalidFinanceMemberID", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		deletedMember := factory.NewFinanceMemberFactory().WithName("Deleted").MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(deletedMember).Error)

		txDate := openapi_types.Date{Time: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}

		for _, invalidID := range []int64{999999, deletedMember.ID, -1} {
			payload := api.CreateFinanceTransactionRequest{
				MemberId:        invalidID,
				Type:            api.FinanceTransactionTypeExpense,
				Amount:          45000,
				Category:        api.FinanceTransactionCategoryFood,
				TransactionDate: txDate,
			}
			req := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", payload)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			require.Equal(t, http.StatusBadRequest, w.Code, "memberId=%d body=%s", invalidID, w.Body.String())
			assert.Contains(t, w.Body.String(), "The specified finance member ID is invalid.")
		}
	})

	t.Run("Error_InvalidAmountDateOrNoteTooLong", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)
		txDate := openapi_types.Date{Time: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}

		// Amount <= 0
		reqZeroAmt := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", map[string]any{
			"memberId":        member.ID,
			"type":            "expense",
			"amount":          0,
			"category":        "food",
			"transactionDate": "2026-11-26",
		})
		wZeroAmt := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wZeroAmt, reqZeroAmt)
		assert.Equal(t, http.StatusBadRequest, wZeroAmt.Code)

		// Invalid date format
		reqBadDate := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", map[string]any{
			"memberId":        member.ID,
			"type":            "expense",
			"amount":          45000,
			"category":        "food",
			"transactionDate": "2026-13-40",
		})
		wBadDate := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wBadDate, reqBadDate)
		assert.Equal(t, http.StatusBadRequest, wBadDate.Code)

		// Note > 500 characters
		tooLongNote := strings.Repeat("a", 501)
		reqLongNote := shared.NewRequest(t, admin, http.MethodPost, "/finance/transactions", api.CreateFinanceTransactionRequest{
			MemberId:        member.ID,
			Type:            api.FinanceTransactionTypeExpense,
			Amount:          45000,
			Category:        api.FinanceTransactionCategoryFood,
			TransactionDate: txDate,
			Note:            &tooLongNote,
		})
		wLongNote := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(wLongNote, reqLongNote)
		assert.Equal(t, http.StatusBadRequest, wLongNote.Code)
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
		req := shared.NewUnAuthRequest(t, http.MethodPost, "/finance/transactions", payload)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Domain_FinanceTransactionEntityInvariants", func(t *testing.T) {
		validDate := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)

		_, err := financetransaction.NewFinanceTransaction(0, "expense", 1000, "food", validDate, nil)
		assert.ErrorIs(t, err, financetransaction.ErrInvalidMemberID)

		_, err = financetransaction.NewFinanceTransaction(1, "unknown", 1000, "food", validDate, nil)
		assert.ErrorIs(t, err, financetransaction.ErrInvalidTransactionType)

		_, err = financetransaction.NewFinanceTransaction(1, "expense", 1000, "unknown", validDate, nil)
		assert.ErrorIs(t, err, financetransaction.ErrInvalidTransactionCategory)

		_, err = financetransaction.NewFinanceTransaction(1, "expense", 1000, "salary", validDate, nil)
		assert.ErrorIs(t, err, financetransaction.ErrCategoryTypeMismatch)

		_, err = financetransaction.NewFinanceTransaction(1, "income", 1000, "food", validDate, nil)
		assert.ErrorIs(t, err, financetransaction.ErrCategoryTypeMismatch)

		_, err = financetransaction.NewFinanceTransaction(1, "expense", 0, "food", validDate, nil)
		assert.ErrorIs(t, err, financetransaction.ErrInvalidAmount)

		_, err = financetransaction.NewFinanceTransaction(1, "expense", 1000, "food", time.Time{}, nil)
		assert.ErrorIs(t, err, financetransaction.ErrInvalidTransactionDate)

		longNote := strings.Repeat("n", 501)
		_, err = financetransaction.NewFinanceTransaction(1, "expense", 1000, "food", validDate, &longNote)
		assert.ErrorIs(t, err, financetransaction.ErrNoteTooLong)
	})
}
