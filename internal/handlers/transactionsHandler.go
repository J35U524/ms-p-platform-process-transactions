//Handler of proyect.
//
// Author: Jesús Cruz

package handlers

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"ms-p-platform-process-transactions/internal/constants"
	"ms-p-platform-process-transactions/internal/model"
	"ms-p-platform-process-transactions/internal/service"
	"net/http"
	"strconv"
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
			respondError(http.StatusBadRequest, constants.FILE_READ_ERROR+err.Error())
			return
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			respondError(http.StatusBadRequest, err.Error())
			return
		}

		if err := validateCSV(data, constants.INT_SEVEN); err != nil {
			respondError(http.StatusBadRequest, err.Error())
			return
		}

		transactionsRequest := model.TransactionsRequest{
			File: data,
		}

		response, err := fileInterface.SaveTransactionFileToDirectory(transactionsRequest)
		if err != nil {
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

// validateCSV CSV Validator.
func validateCSV(data []byte, expectedCols int) error {
	reader := csv.NewReader(bytes.NewReader(data))
	rowNum := constants.INT_ZERO

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.New(constants.INVALID_CSV + err.Error())
		}

		if expectedCols > constants.INT_ZERO && len(record) != expectedCols {
			return errors.New(
				constants.ROW + strconv.Itoa(rowNum+constants.INT_ONE) + constants.INVALID_COLUMNS,
			)
		}
		rowNum++
	}

	if rowNum == 0 {
		return errors.New(constants.CSV_EMPTY)
	}

	return nil
}
