// Interface para repostory.
//
// Autor: Jesús Cruz

package service

import (
	"ms-p-platform-process-transactions/internal/entity"
)

// TransactionRepository para el acceso a datos.
type TransactionRepositoryInterface interface {
	GetTransactionsIdByAccount(account string) ([]int64, error)
	SaveAll(transactions []entity.Transaction) (int64, error)
}
