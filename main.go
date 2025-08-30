//Main of the proyect.
//
//Author: Jesús Cruz

package main

import (
	"log"
	"ms-p-platform-process-transactions/internal/config"
	"ms-p-platform-process-transactions/internal/db"
	"ms-p-platform-process-transactions/internal/repository"
	"ms-p-platform-process-transactions/internal/watcher"
	"net/http"
	"os"

	_ "ms-p-platform-process-transactions/docs"

	"ms-p-platform-process-transactions/internal/business"
	"ms-p-platform-process-transactions/internal/constants"
	"ms-p-platform-process-transactions/internal/handlers"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Transactions Processing API
// @version 1.0.0
// @description API that processes a debit/credit transactions file and sends summary information via email.
// @contact.name Jesús Cruz
// @contact.email jehecruz@esimez.mx
// @host
// @BasePath /api
func main() {

	connection := db.InitConnection()
	smtpConfig := config.GetSMTPConfig()
	emailService := business.NewTransactionEmailService(smtpConfig)
	repo := repository.NewTransactionRepository(connection)

	filePath := os.Getenv(constants.PATH)
	txService := business.NewLocalTransactionsFileSaver(filePath)
	txProcessor := business.NewLocalTransactionsFileProcessor(repo, emailService)

	fileWatcher := watcher.NewLocalTransactionsFileWatcher(txProcessor, filePath)

	go func() {
		err := fileWatcher.StartTransactionsFileWatcher()
		if err != nil {
			log.Fatalf(constants.WATCHER_FAILED, err)
		}
	}()

	http.HandleFunc(constants.API_URI_CONTEXT_PROCESS_MAPPING, handlers.ProcessTransactionsHandler(txService))
	http.Handle(constants.SWAGGER, httpSwagger.WrapHandler)
	log.Println(constants.SERVER_STARTED_MSG)
	if err := http.ListenAndServe(constants.APP_PORT, nil); err != nil {
		log.Println(constants.SERVER_STARTED_ERROR, err)
	}

}
