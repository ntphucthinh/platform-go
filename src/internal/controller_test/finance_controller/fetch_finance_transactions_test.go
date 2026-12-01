package finance_controller_test

import (
	"context"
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
	"platform-go/internal/pkg/cvalidator"
	"platform-go/tests/factory"
)

func TestFinanceController_FetchFinanceTransactions(t *testing.T) {
	t.Run("Normal_GetTransactionsGroupedByDateAndMonthlyStats", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member1 := factory.NewFinanceMemberFactory().
			WithName("Hảo").
			MustInsert(shared.TestDB)

		member2 := factory.NewFinanceMemberFactory().
			WithName("Thịnh").
			MustInsert(shared.TestDB)

		dateNov06 := time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC)
		dateNov10 := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
		dateNov15 := time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)
		dateOct31 := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
		dateDec01 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

		tx1 := factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(45000).
			WithCategory("food").
			WithTransactionDate(dateNov06).
			WithNote("Cà phê muối cùng đồng nghiệp").
			MustInsert(shared.TestDB)

		tx2 := factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(55000).
			WithCategory("food").
			WithTransactionDate(dateNov06).
			WithNote("Phở bò ăn sáng + trà đá").
			MustInsert(shared.TestDB)

		tx3 := factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(45000).
			WithCategory("food").
			WithTransactionDate(dateNov10).
			WithoutNote().
			MustInsert(shared.TestDB)

		tx4 := factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("income").
			WithAmount(500000).
			WithCategory("bonus").
			WithTransactionDate(dateNov10).
			WithNote("Thưởng doanh thu").
			MustInsert(shared.TestDB)

		// Soft-deleted transaction in same month (must be excluded)
		deletedTx := factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(900000).
			WithCategory("shopping").
			WithTransactionDate(dateNov15).
			MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(deletedTx).Error)

		// Boundary transactions in adjacent months (must be excluded)
		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("expense").
			WithAmount(300000).
			WithCategory("utilities").
			WithTransactionDate(dateOct31).
			MustInsert(shared.TestDB)

		factory.NewFinanceTransactionFactory().
			WithMemberID(member1.ID).
			WithType("income").
			WithAmount(700000).
			WithCategory("salary").
			WithTransactionDate(dateDec01).
			MustInsert(shared.TestDB)

		// Another member's transaction in same month (must be excluded)
		factory.NewFinanceTransactionFactory().
			WithMemberID(member2.ID).
			WithType("expense").
			WithAmount(888000).
			WithCategory("shopping").
			WithTransactionDate(dateNov06).
			MustInsert(shared.TestDB)

		path := fmt.Sprintf("/finance/transactions?yearMonth=2026-11&memberId=%d", member1.ID)
		req := shared.NewRequest(t, admin, http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var res api.FetchFinanceTransactionsResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))

		assert.Equal(t, "2026-11", res.Data.SelectedMonth)
		assert.Equal(t, int64(145000), res.Data.MonthlyStats.TotalExpense)
		assert.Equal(t, int64(500000), res.Data.MonthlyStats.TotalIncome)
		require.Len(t, res.Data.CalendarData, 2)

		day06, ok := res.Data.CalendarData["2026-11-06"]
		require.True(t, ok)
		assert.Equal(t, int64(100000), day06.Summary.ExpenseAmount)
		assert.Equal(t, int64(0), day06.Summary.IncomeAmount)
		assert.Equal(t, 2, day06.Summary.TransactionCount)
		require.Len(t, day06.Transactions, 2)
		assert.Equal(t, tx1.ID, day06.Transactions[0].Id)
		assert.Equal(t, api.FinanceTransactionTypeExpense, day06.Transactions[0].Type)
		assert.Equal(t, int64(45000), day06.Transactions[0].Amount)
		assert.Equal(t, api.FinanceTransactionCategoryFood, day06.Transactions[0].Category)
		require.NotNil(t, day06.Transactions[0].Note)
		assert.Equal(t, "Cà phê muối cùng đồng nghiệp", *day06.Transactions[0].Note)

		assert.Equal(t, tx2.ID, day06.Transactions[1].Id)
		assert.Equal(t, int64(55000), day06.Transactions[1].Amount)

		day10, ok := res.Data.CalendarData["2026-11-10"]
		require.True(t, ok)
		assert.Equal(t, int64(45000), day10.Summary.ExpenseAmount)
		assert.Equal(t, int64(500000), day10.Summary.IncomeAmount)
		assert.Equal(t, 2, day10.Summary.TransactionCount)
		require.Len(t, day10.Transactions, 2)
		assert.Equal(t, tx3.ID, day10.Transactions[0].Id)
		assert.Nil(t, day10.Transactions[0].Note)
		assert.Equal(t, tx4.ID, day10.Transactions[1].Id)
		assert.Equal(t, api.FinanceTransactionTypeIncome, day10.Transactions[1].Type)
		assert.Equal(t, int64(500000), day10.Transactions[1].Amount)
		assert.Equal(t, api.FinanceTransactionCategoryBonus, day10.Transactions[1].Category)
		require.NotNil(t, day10.Transactions[1].Note)
		assert.Equal(t, "Thưởng doanh thu", *day10.Transactions[1].Note)
	})

	t.Run("Normal_EmptyMonthReturnsEmptyCalendarDataObject", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().
			WithName("Hảo").
			MustInsert(shared.TestDB)

		path := fmt.Sprintf("/finance/transactions?yearMonth=2026-11&memberId=%d", member.ID)
		req := shared.NewRequest(t, admin, http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), `"calendarData":{}`)

		var res api.FetchFinanceTransactionsResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Equal(t, "2026-11", res.Data.SelectedMonth)
		assert.Equal(t, int64(0), res.Data.MonthlyStats.TotalExpense)
		assert.Equal(t, int64(0), res.Data.MonthlyStats.TotalIncome)
		assert.Empty(t, res.Data.CalendarData)
	})

	t.Run("Error_MissingRequiredParams", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)

		// Missing yearMonth
		req1 := shared.NewRequest(t, admin, http.MethodGet, fmt.Sprintf("/finance/transactions?memberId=%d", member.ID), nil)
		w1 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w1, req1)
		assert.Equal(t, http.StatusBadRequest, w1.Code)

		// Missing memberId
		req2 := shared.NewRequest(t, admin, http.MethodGet, "/finance/transactions?yearMonth=2026-11", nil)
		w2 := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w2, req2)
		assert.Equal(t, http.StatusBadRequest, w2.Code)
	})

	t.Run("Error_InvalidYearMonthOrMemberId", func(t *testing.T) {
		shared.SetupTestEnvironment(t)
		admin := shared.CreateLoginUser()

		member := factory.NewFinanceMemberFactory().MustInsert(shared.TestDB)

		for _, invalidYM := range []string{"2026-13", "2026-00", "2026/11", "2026-1", "invalid"} {
			req := shared.NewRequest(t, admin, http.MethodGet, fmt.Sprintf("/finance/transactions?yearMonth=%s&memberId=%d", invalidYM, member.ID), nil)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code, "yearMonth=%s body=%s", invalidYM, w.Body.String())
		}

		deletedMember := factory.NewFinanceMemberFactory().WithName("Deleted").MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(deletedMember).Error)

		for _, invalidID := range []int64{0, -1, 999999, deletedMember.ID} {
			req := shared.NewRequest(t, admin, http.MethodGet, fmt.Sprintf("/finance/transactions?yearMonth=2026-11&memberId=%d", invalidID), nil)
			w := httptest.NewRecorder()
			shared.TestRouter.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code, "memberId=%d body=%s", invalidID, w.Body.String())
			assert.Contains(t, w.Body.String(), "the specified finance member ID is invalid")
		}
	})

	t.Run("CustomValidator_ValidateFinanceMemberID_SingleIDOnly", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		validMember := factory.NewFinanceMemberFactory().WithName("Valid").MustInsert(shared.TestDB)
		deletedMember := factory.NewFinanceMemberFactory().WithName("Deleted").MustInsert(shared.TestDB)
		require.NoError(t, shared.TestDB.Delete(deletedMember).Error)

		type singleIDStruct struct {
			MemberID int64 `binding:"required,validateFinanceMemberID" json:"memberId"`
		}
		require.NoError(t, cvalidator.Validator().StructCtx(context.Background(), singleIDStruct{MemberID: validMember.ID}))

		errDeleted := cvalidator.Validator().StructCtx(context.Background(), singleIDStruct{MemberID: deletedMember.ID})
		require.Error(t, errDeleted)
		assert.Equal(t, "The specified finance member ID is invalid.", cvalidator.TranslateError(errDeleted)["memberId"])

		errMissing := cvalidator.Validator().StructCtx(context.Background(), singleIDStruct{MemberID: 999999})
		require.Error(t, errMissing)

		// Must reject slice/array types
		type sliceIDStruct struct {
			MemberIDs []int64 `binding:"validateFinanceMemberID" json:"memberIds"`
		}
		require.Error(t, cvalidator.Validator().StructCtx(context.Background(), sliceIDStruct{MemberIDs: []int64{validMember.ID}}))
	})

	t.Run("Error_Unauthorized", func(t *testing.T) {
		shared.SetupTestEnvironment(t)

		req := shared.NewUnAuthRequest(t, http.MethodGet, "/finance/transactions?yearMonth=2026-11&memberId=1", nil)
		w := httptest.NewRecorder()
		shared.TestRouter.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
