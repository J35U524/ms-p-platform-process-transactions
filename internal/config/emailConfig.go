// Este archivo maneja la configuración para la conexion hacia el servidor smtp.

package config

import (
	"ms-p-platform-process-transactions/internal/constants"
	"os"
	"strconv"
)

// SMTPConfig contiene los datos de conexion.
type SMTPConfig struct {
	User string
	Pass string
	Host string
	Port int
}

// GetSMTPConfig devuelve los datos de conexion para el envio de correos.
func GetSMTPConfig() SMTPConfig {

	port, _ := strconv.Atoi(os.Getenv(constants.SMTP_PORT))

	return SMTPConfig{
		User: os.Getenv(constants.EMAIL_USERNAME),
		Pass: os.Getenv(constants.EMAIL_PASSWORD),
		Host: os.Getenv(constants.SMTP_HOST),
		Port: port,
	}
}
