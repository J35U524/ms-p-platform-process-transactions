//Handler of proyect.
//
// Author: Jesús Cruz

package handlers

import (
	"encoding/json"
	"io"
	"log"
	"ms-p-platform-process-transactions/internal/constants"
	"ms-p-platform-process-transactions/internal/model"
	"ms-p-platform-process-transactions/internal/service"
	"ms-p-platform-process-transactions/internal/util"
	"net/http"
)

// ProcessTransactionsHandler godoc
// @Summary Upload transactions file
// @Description Upload a CSV transaction file, process the file asynchronously, and send a summary report.
// @Accept  multipart/form-data
// @Produce json
// @Param Date header string false "Device or server date"
// @Param Accept header string false "Media type that are accepted in the request"
// @Param Authorization header string false "Authorization token"
// @Param Content-Type header string false "content-type"
// @Param Host header string false "Application host"
// @Param Content-Language header string false "Application language"
// @Param UUID header string false "UUID generated for each session"
// @Param file formData file true "Transactions CSV file"
// @Success 202 {object} model.TransactionsResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /private/v1/transactions/upload [post]
// @Tags ms-p-platform-process-transactions
// ProcessTransactionsHandler http handler.
func ProcessTransactionsHandler(fileInterface service.TransactionsFileSaver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		respondError := func(status int, details string) {
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(model.ErrorResponse{
				ErrorType: constants.ERROR,
				Code:      status,
				Details:   details,
				Location:  r.RequestURI,
			})
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method != http.MethodPost {
			respondError(http.StatusMethodNotAllowed, constants.METHOD_NOT_ALLOWED)
			return
		}

		if err := r.ParseMultipartForm(constants.INT_TEN << constants.INT_TWENTY); err != nil {
			respondError(http.StatusBadRequest, constants.MULTIPART_ERROR+err.Error())
			return
		}

		file, _, err := r.FormFile(constants.FILE)
		if err != nil {
			log.Printf(constants.ERROR_MSG, err)
			respondError(http.StatusBadRequest, constants.FILE_READ_ERROR+err.Error())
			return
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			log.Printf(constants.ERROR_MSG, err)
			respondError(http.StatusBadRequest, err.Error())
			return
		}

		if err := util.ValidateCSV(data, constants.INT_SEVEN); err != nil {
			log.Printf(constants.ERROR_MSG, err)
			respondError(http.StatusBadRequest, err.Error())
			return
		}

		transactionsRequest := model.TransactionsRequest{
			File: data,
		}

		response, err := fileInterface.SaveTransactionFileToDirectory(transactionsRequest)
		if err != nil {
			log.Printf(constants.ERROR_MSG, err)
			respondError(http.StatusForbidden, err.Error())
			return
		}

		w.Header().Set(constants.CONTENT_TYPE, constants.APPLICATION_JSON)
		w.WriteHeader(http.StatusAccepted)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, constants.JSON_SERIALIZE_ERROR, http.StatusInternalServerError)
		}

	}
}
