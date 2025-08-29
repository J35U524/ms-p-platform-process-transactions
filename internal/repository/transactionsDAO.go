// This file handle db transactions.
//
// Author: Jesús Cruz

package repository

import (
	"database/sql"
	"fmt"

	"ms-p-platform-process-transactions/internal/constants"
	"ms-p-platform-process-transactions/internal/entity"
	"ms-p-platform-process-transactions/internal/service"
)

type TransactionDAO struct {
	DB *sql.DB
}

// Constructor for dependecy injection.
func NewTransactionRepository(db *sql.DB) service.TransactionRepository {
	return &TransactionDAO{DB: db}
}

// Method for transactions saving.
func (r *TransactionDAO) SaveAll(transactions []entity.Transaction) (int64, error) {

	tx, err := r.DB.Begin()
	if err != nil {
		return 0, fmt.Errorf(constants.TRANSACTION_BEGIN_ERROR, err)
	}

	stmt, err := tx.Prepare(constants.INSERT_STATEMENT)
	if err != nil {
		err := tx.Rollback()
		if err != nil {
			return 0, fmt.Errorf(constants.ROLLBACK_ERROR, err)
		}
		return 0, fmt.Errorf(constants.ERROR_PREPARE_STATEMENT, err)
	}

	insertedCount := 0

	for i := range transactions {

		_, err := stmt.Exec(
			transactions[i].Id,
			transactions[i].Account,
			transactions[i].TransactionDate,
			transactions[i].TransactionTime,
			transactions[i].TransactionType,
			transactions[i].Reference,
			transactions[i].Amount,
			transactions[i].BatchId,
		)
		if err != nil {
			err := tx.Rollback()
			if err != nil {
				return 0, fmt.Errorf(constants.ROLLBACK_ERROR, err)
			}
			return 0, fmt.Errorf(constants.ERROR_INSERT_STATEMENT, err)
		}

		insertedCount++
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf(constants.ERROR_END_COMMIT, err)
	}

	return int64(insertedCount), err
}
