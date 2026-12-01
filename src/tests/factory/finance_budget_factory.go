package factory

import (
	"time"

	"gorm.io/gorm"

	"platform-go/internal/infrastructure/dbmodel"
)

// FinanceBudgetFactory generates FinanceBudget dbmodel instances for seeders and tests.
type FinanceBudgetFactory struct {
	memberID     int64
	budgetMonth  time.Time
	monthlyLimit uint64
	note         *string
}

func NewFinanceBudgetFactory() *FinanceBudgetFactory {
	now := time.Now()
	note := "Ngân sách chi tiêu hàng tháng"
	return &FinanceBudgetFactory{
		memberID:     1,
		budgetMonth:  time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local),
		monthlyLimit: 10000000,
		note:         &note,
	}
}

func (f *FinanceBudgetFactory) WithMemberID(memberID int64) *FinanceBudgetFactory {
	f.memberID = memberID
	return f
}

func (f *FinanceBudgetFactory) WithBudgetMonth(month time.Time) *FinanceBudgetFactory {
	f.budgetMonth = time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, month.Location())
	return f
}

func (f *FinanceBudgetFactory) WithMonthlyLimit(limit uint64) *FinanceBudgetFactory {
	f.monthlyLimit = limit
	return f
}

func (f *FinanceBudgetFactory) WithNote(note string) *FinanceBudgetFactory {
	f.note = &note
	return f
}

func (f *FinanceBudgetFactory) WithoutNote() *FinanceBudgetFactory {
	f.note = nil
	return f
}

func (f *FinanceBudgetFactory) Build() *dbmodel.FinanceBudget {
	return &dbmodel.FinanceBudget{
		MemberID:     f.memberID,
		BudgetMonth:  f.budgetMonth,
		MonthlyLimit: f.monthlyLimit,
		Note:         f.note,
	}
}

func (f *FinanceBudgetFactory) Insert(db *gorm.DB) (*dbmodel.FinanceBudget, error) {
	budget := f.Build()
	if err := db.Create(budget).Error; err != nil {
		return nil, err
	}
	return budget, nil
}

func (f *FinanceBudgetFactory) MustInsert(db *gorm.DB) *dbmodel.FinanceBudget {
	budget, err := f.Insert(db)
	if err != nil {
		panic(err)
	}
	return budget
}
