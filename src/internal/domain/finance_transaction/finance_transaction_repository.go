package financetransaction

import "context"

type FinanceTransactionRepository interface {
	FindFinanceTransactionByID(ctx context.Context, id int64) (*FinanceTransaction, error)
	CreateFinanceTransaction(ctx context.Context, tx *FinanceTransaction) error
	DeleteFinanceTransactionByID(ctx context.Context, id int64) error
}
