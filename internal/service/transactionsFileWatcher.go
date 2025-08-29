// Interface  containing methods directory watcher.
//
// Author: Jesús Cruz

package service

// TransactionsFileWatcher with methods for directory watcher.
type TransactionsFileWatcher interface {
	StartTransactionsFileWatcher() error
}
