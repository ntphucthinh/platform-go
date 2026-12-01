package factory

import (
	"time"

	"gorm.io/gorm"

	"platform-go/internal/infrastructure/dbmodel"
)

// FinanceTransactionFactory generates FinanceTransaction dbmodel instances for seeders and tests.
type FinanceTransactionFactory struct {
	memberID        int64
	txType          string
	amount          uint64
	category        string
	transactionDate time.Time
	note            *string
}

func NewFinanceTransactionFactory() *FinanceTransactionFactory {
	now := time.Now()
	note := "Chi tiêu hàng ngày"
	return &FinanceTransactionFactory{
		memberID:        1,
		txType:          "expense",
		amount:          100000,
		category:        "food",
		transactionDate: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local),
		note:            &note,
	}
}

func (f *FinanceTransactionFactory) WithMemberID(memberID int64) *FinanceTransactionFactory {
	f.memberID = memberID
	return f
}

func (f *FinanceTransactionFactory) WithType(txType string) *FinanceTransactionFactory {
	f.txType = txType
	return f
}

func (f *FinanceTransactionFactory) WithAmount(amount uint64) *FinanceTransactionFactory {
	f.amount = amount
	return f
}

func (f *FinanceTransactionFactory) WithCategory(category string) *FinanceTransactionFactory {
	f.category = category
	return f
}

func (f *FinanceTransactionFactory) WithTransactionDate(date time.Time) *FinanceTransactionFactory {
	f.transactionDate = date
	return f
}

func (f *FinanceTransactionFactory) WithNote(note string) *FinanceTransactionFactory {
	f.note = &note
	return f
}

func (f *FinanceTransactionFactory) WithoutNote() *FinanceTransactionFactory {
	f.note = nil
	return f
}

func (f *FinanceTransactionFactory) Build() *dbmodel.FinanceTransaction {
	return &dbmodel.FinanceTransaction{
		MemberID:        f.memberID,
		Type:            f.txType,
		Amount:          f.amount,
		Category:        f.category,
		TransactionDate: f.transactionDate,
		Note:            f.note,
	}
}

func (f *FinanceTransactionFactory) Insert(db *gorm.DB) (*dbmodel.FinanceTransaction, error) {
	tx := f.Build()
	if err := db.Create(tx).Error; err != nil {
		return nil, err
	}
	return tx, nil
}

func (f *FinanceTransactionFactory) MustInsert(db *gorm.DB) *dbmodel.FinanceTransaction {
	tx, err := f.Insert(db)
	if err != nil {
		panic(err)
	}
	return tx
}
