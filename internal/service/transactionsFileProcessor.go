// Interface containing the methods for business logic.
//
// Author: Jesús Cruz

package service

// TransactionsFileProcessor for processing file.
type TransactionsFileProcessor interface {
	ProcessTransactionsFile(path string) error
}
