// Interface  containing methods for file saving.
//
// Author: Jesús Cruz

package service

import (
	"ms-p-platform-process-transactions/internal/model"
)

// TransactionsFileSaver with methods for file management.
type TransactionsFileSaver interface {
	SaveTransactionFileToDirectory(request model.TransactionsRequest) (model.TransactionsResponse, error)
}
