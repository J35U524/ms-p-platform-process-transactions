// Interface for repository.
//
// Author: Jesús Cruz

package service

import (
	"ms-p-platform-process-transactions/internal/entity"
)

// TransactionRepository for data access.
type TransactionRepository interface {
	SaveAll(transactions []entity.Transaction) (int64, error)
}
