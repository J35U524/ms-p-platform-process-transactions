//Main of the proyect.
//
//Author: Jesús Cruz

package main

import (
	"log"
	"net/http"
	"os"

	"ms-p-platform-process-transactions/internal/business"

	"ms-p-platform-process-transactions/internal/constants"

	"ms-p-platform-process-transactions/internal/handlers"
)

func main() {

	filePath := os.Getenv(constants.PATH)
	txService := business.NewLocalTransactionsFileSaver(filePath)

	http.HandleFunc(constants.API_URI_CONTEXT_PROCESS_MAPPING, handlers.ProcessTransactionsHandler(txService))
	log.Println(constants.SERVER_STARTED_MSG)
	if err := http.ListenAndServe(constants.APP_PORT, nil); err != nil {
		log.Println(constants.SERVER_STARTED_ERROR, err)
	}

}
