// Implementation of the TransactionsFileSaver that contains the  logic for file saving.
//
// Author: Jesús Cruz

package business

import (
	"fmt"
	"github.com/google/uuid"
	"log"
	"ms-p-platform-process-transactions/internal/constants"
	"ms-p-platform-process-transactions/internal/model"
	"ms-p-platform-process-transactions/internal/service"
	"os"
	"path/filepath"
)

type LocalTransactionsFileSaver struct {
	filePath string
}

// NewLocalTransactionsFileSaver Constructor for dependency injection.
func NewLocalTransactionsFileSaver(path string) service.TransactionsFileSaver {
	return &LocalTransactionsFileSaver{
		filePath: path,
	}
}

// SaveTransactionFileToDirectory Method for saving file in directory.
func (s *LocalTransactionsFileSaver) SaveTransactionFileToDirectory(request model.TransactionsRequest) (model.TransactionsResponse, error) {

	log.Println(constants.START_SAVING_PROCESS)

	batchId := uuid.New().String()
	fileName := constants.FILE_PREFIX + batchId + constants.FILE_EXTENSION
	data := request.File

	if err := os.MkdirAll(s.filePath, os.ModePerm); err != nil {
		return model.TransactionsResponse{}, fmt.Errorf(constants.DIRECTORY_CREATE_ERROR, s.filePath, err)
	}

	fullPath := filepath.Join(s.filePath, fileName)

	if err := os.WriteFile(fullPath, data, constants.PERMISSIONS_FILE); err != nil {
		return model.TransactionsResponse{}, fmt.Errorf(constants.FILE_SAVE_ERROR, fullPath, err)
	}

	transactionsResponse := model.TransactionsResponse{
		Message: constants.FILE_ACCEPTED_AND_PROCESS,
		BatchId: batchId,
	}

	log.Printf(constants.FILE_SAVED, fullPath)

	return transactionsResponse, nil
}
