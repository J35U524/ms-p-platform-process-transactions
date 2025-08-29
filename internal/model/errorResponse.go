//File model for  error response.
//
// Author: Jesús Cruz

package model

// TransactionsResponse representing the response model.
type ErrorResponse struct {
	ErrorType string
	Code      int
	Details   string
	Location  string
}
