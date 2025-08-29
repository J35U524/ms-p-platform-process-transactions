// Implementation of GMailTransactionEmailSender.
//
// Author: Jesús Cruz

package business

import (
	"fmt"
	"log"
	"ms-p-platform-process-transactions/internal/config"
	"ms-p-platform-process-transactions/internal/constants"
	"ms-p-platform-process-transactions/internal/service"

	"gopkg.in/gomail.v2"
)

type GMailTransactionEmailSender struct {
	smtpConfig config.SMTPConfig
}

// Constructor for dependency injection.
func NewTransactionEmailService(c config.SMTPConfig) service.TransactionEmailSender {
	return &GMailTransactionEmailSender{smtpConfig: c}
}

func (s *GMailTransactionEmailSender) SendEmail(to string, subject string, htmlBody string) error {

	log.Println(constants.START_SEND_EMAIL)

	log.Println(constants.SEND_MAIL_TO, to)

	m := gomail.NewMessage()
	m.SetHeader(constants.FROM, s.smtpConfig.User)
	m.SetHeader(constants.TO, to)
	m.SetHeader(constants.SUBJECT, subject)

	m.SetBody(constants.TEXT_HTML, htmlBody)

	m.Embed(constants.STORI_LOGO_PATH, gomail.SetHeader(map[string][]string{
		constants.CONTENT_ID: {constants.STORI_LOGO},
	}))

	d := gomail.NewDialer(s.smtpConfig.Host, s.smtpConfig.Port, s.smtpConfig.User, s.smtpConfig.Pass)

	err := d.DialAndSend(m)

	if err != nil {
		return fmt.Errorf(constants.SEND_MAIL_ERROR, err)
	}

	log.Println(constants.SUCCESS_EMAIL_SEND)

	return err
}
