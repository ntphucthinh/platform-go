package financebudget

import (
	"errors"
	"time"
)

var (
	ErrFinanceBudgetNotFound = errors.New("finance budget not found")
	ErrInvalidMemberID       = errors.New("invalid finance member ID")
	ErrBudgetMemberMismatch   = errors.New("finance budget does not belong to the specified member")
	ErrInvalidBudgetMonth     = errors.New("invalid budget month format, expected YYYY-MM")
	ErrInvalidMonthlyLimit    = errors.New("monthly limit must be greater than zero")
	ErrBudgetAlreadyExists    = errors.New("finance budget for this member and month already exists")
)

type FinanceBudget struct {
	ID           int64
	MemberID     int64
	BudgetMonth  time.Time
	MonthlyLimit uint64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewFinanceBudget(
	memberID int64,
	budgetMonth time.Time,
	monthlyLimit int64,
) (FinanceBudget, error) {
	if memberID <= 0 {
		return FinanceBudget{}, ErrInvalidMemberID
	}
	if budgetMonth.IsZero() {
		return FinanceBudget{}, ErrInvalidBudgetMonth
	}

	budget := FinanceBudget{
		MemberID:    memberID,
		BudgetMonth: time.Date(budgetMonth.Year(), budgetMonth.Month(), 1, 0, 0, 0, 0, time.UTC),
	}
	if err := budget.Update(monthlyLimit); err != nil {
		return FinanceBudget{}, err
	}

	return budget, nil
}

func (b *FinanceBudget) EnsureBelongsToMember(memberID int64) error {
	if memberID <= 0 {
		return ErrInvalidMemberID
	}
	if b.MemberID != memberID {
		return ErrBudgetMemberMismatch
	}
	return nil
}

func (b *FinanceBudget) Update(monthlyLimit int64) error {
	if monthlyLimit <= 0 {
		return ErrInvalidMonthlyLimit
	}
	b.MonthlyLimit = uint64(monthlyLimit)
	return nil
}
