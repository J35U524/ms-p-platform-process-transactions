// This file handles the connection to the database.
//
// Author: Jesús Cruz

package db

import (
	"database/sql"
	"log"

	"ms-p-platform-process-transactions/internal/config"
	"ms-p-platform-process-transactions/internal/constants"

	_ "github.com/go-sql-driver/mysql"
)

// InitConnection Inicia la conexión con la db.
func InitConnection() *sql.DB {

	dbCfg := config.GetDbConfig()

	dB, err := sql.Open(constants.DRIVER_NAME, dbCfg.DSN())

	if err != nil {
		log.Fatal(constants.HANDLER_ERROR, err)
	}

	pingErr := dB.Ping()
	if pingErr != nil {
		log.Fatal(constants.CONNECTION_ERROR, pingErr)
	}

	log.Println(constants.CONNECTION_SUCCESS)

	return dB
}
