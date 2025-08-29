//Interface for defining mail delivery.
//
// Author: Jesús Cruz

package service

// TransactionEmailSender contains the methods for sending email.
type TransactionEmailSender interface {
	SendEmail(to string, subject string, htmlBody string) error
}
