package financetransaction

import "context"

type FinanceTransactionRepository interface {
	ExistsFinanceMemberByID(ctx context.Context, memberID int64) (bool, error)
	FindFinanceTransactionByID(ctx context.Context, id int64) (*FinanceTransaction, error)
	CreateFinanceTransaction(ctx context.Context, tx *FinanceTransaction) error
	UpdateFinanceTransaction(ctx context.Context, tx *FinanceTransaction) error
	DeleteFinanceTransactionByID(ctx context.Context, id int64) error
}
