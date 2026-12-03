package financetransaction

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	TypeExpense = "expense"
	TypeIncome  = "income"

	CategoryFood          = "food"
	CategoryShopping      = "shopping"
	CategoryUtilities     = "utilities"
	CategoryHealthcare    = "healthcare"
	CategoryEntertainment = "entertainment"
	CategoryTransport     = "transport"
	CategoryOtherExpense  = "other_expense"

	CategorySalary      = "salary"
	CategoryBonus       = "bonus"
	CategoryInvestment  = "investment"
	CategoryOtherIncome = "other_income"

	maxNoteLength = 500
)

var (
	ErrInvalidMemberID            = errors.New("invalid finance member ID")
	ErrTransactionMemberMismatch  = errors.New("finance transaction does not belong to the specified member")
	ErrInvalidTransactionType     = errors.New("invalid finance transaction type")
	ErrInvalidTransactionCategory = errors.New("invalid finance transaction category")
	ErrCategoryTypeMismatch       = errors.New("transaction category does not match transaction type")
	ErrInvalidAmount              = errors.New("transaction amount must be greater than zero")
	ErrInvalidTransactionDate     = errors.New("transaction date is required")
	ErrNoteTooLong                = errors.New("transaction note must not exceed 500 characters")
)

var expenseCategories = map[string]struct{}{
	CategoryFood:          {},
	CategoryShopping:      {},
	CategoryUtilities:     {},
	CategoryHealthcare:    {},
	CategoryEntertainment: {},
	CategoryTransport:     {},
	CategoryOtherExpense:  {},
}

var incomeCategories = map[string]struct{}{
	CategorySalary:      {},
	CategoryBonus:       {},
	CategoryInvestment:  {},
	CategoryOtherIncome: {},
}

type FinanceTransaction struct {
	ID              int64
	MemberID        int64
	Type            string
	Amount          uint64
	Category        string
	TransactionDate time.Time
	Note            *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewFinanceTransaction(
	memberID int64,
	txType string,
	amount int64,
	category string,
	transactionDate time.Time,
	note *string,
) (FinanceTransaction, error) {
	if memberID <= 0 {
		return FinanceTransaction{}, ErrInvalidMemberID
	}

	tx := FinanceTransaction{
		MemberID: memberID,
	}
	if err := tx.Update(txType, amount, category, transactionDate, note); err != nil {
		return FinanceTransaction{}, err
	}

	return tx, nil
}

func (t *FinanceTransaction) EnsureBelongsToMember(memberID int64) error {
	if memberID <= 0 {
		return ErrInvalidMemberID
	}
	if t.MemberID != memberID {
		return ErrTransactionMemberMismatch
	}
	return nil
}

func (t *FinanceTransaction) Update(
	txType string,
	amount int64,
	category string,
	transactionDate time.Time,
	note *string,
) error {
	normalizedType := strings.TrimSpace(txType)
	normalizedCategory := strings.TrimSpace(category)

	if err := validateTypeAndCategory(normalizedType, normalizedCategory); err != nil {
		return err
	}

	if amount <= 0 {
		return ErrInvalidAmount
	}

	if transactionDate.IsZero() {
		return ErrInvalidTransactionDate
	}

	normalizedNote := trimOptionalString(note)
	if normalizedNote != nil &&
		utf8.RuneCountInString(*normalizedNote) > maxNoteLength {
		return ErrNoteTooLong
	}

	t.Type = normalizedType
	t.Amount = uint64(amount)
	t.Category = normalizedCategory
	t.TransactionDate = time.Date(
		transactionDate.Year(),
		transactionDate.Month(),
		transactionDate.Day(),
		0, 0, 0, 0,
		time.UTC,
	)
	t.Note = normalizedNote

	return nil
}

func validateTypeAndCategory(txType, category string) error {
	if txType != TypeExpense && txType != TypeIncome {
		return ErrInvalidTransactionType
	}

	_, isExpenseCat := expenseCategories[category]
	_, isIncomeCat := incomeCategories[category]
	if !isExpenseCat && !isIncomeCat {
		return ErrInvalidTransactionCategory
	}

	if txType == TypeExpense && !isExpenseCat {
		return ErrCategoryTypeMismatch
	}
	if txType == TypeIncome && !isIncomeCat {
		return ErrCategoryTypeMismatch
	}

	return nil
}

func trimOptionalString(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
