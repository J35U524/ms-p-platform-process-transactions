//This file contains the structure for the Transaction entity.
//
// Author: Jesús Cruz

package entity

// Transaction that represents the entity.
type Transaction struct {
	Id              int64
	Account         string
	TransactionDate string
	TransactionTime string
	TransactionType string
	Reference       string
	Amount          float64
	BatchId         string
}
