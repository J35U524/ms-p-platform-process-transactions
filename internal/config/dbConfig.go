// This file handles the configuration for the connection to the db.
//
// Author: Jesús Cruz

package config

import (
	"fmt"
	"ms-p-platform-process-transactions/internal/constants"
	"os"
)

// DBConfig contains the connection data.
type DBConfig struct {
	User string
	Pass string
	Name string
	Host string
	Port string
}

// GetDbConfig returns the connection data, read from environment variables.
func GetDbConfig() DBConfig {
	return DBConfig{
		User: os.Getenv(constants.DB_USERNAME),
		Pass: os.Getenv(constants.DB_PASSWORD),
		Host: os.Getenv(constants.DB_HOST),
		Port: os.Getenv(constants.DB_PORT),
		Name: os.Getenv(constants.DB_NAME),
	}
}

// DSN returns the connection string.
func (dbConfig DBConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbConfig.User, dbConfig.Pass, dbConfig.Host, dbConfig.Port, dbConfig.Name)
}
