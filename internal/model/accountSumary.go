//Model for account  summary.
//
// Author: Jesús Cruz

package model

// Month count.
type MonthCount struct {
	Month string
	Count int
}

// AccountSummary Summary account.
type AccountSummary struct {
	Account                 string
	Balance                 float64
	AverageDebitAmount      float64
	AverageCreditAmount     float64
	TransactionsByMonth     []MonthCount
	TotalDebitTransactions  int
	TotalCreditTransactions int
}
