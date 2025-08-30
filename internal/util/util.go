// This file contains utility methods.
//
// Author: Jesús Cruz

package util

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"html/template"
	"io"
	"ms-p-platform-process-transactions/internal/constants"
	"net/mail"
	"os"
	"path/filepath"
	"strconv"
)

// ReadFile read any file.
func ReadFile(fileName string, path string) ([][]string, error) {
	fullPath := filepath.Join(path, fileName)

	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf(constants.OPEN_FILE_ERROR, err)
	}

	defer file.Close()
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf(constants.READ_FILE_ERROR, fileName, err)
	}

	return records, err
}

// LoadTemplate Load html template.
func LoadTemplate(filepath string) (*template.Template, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	tmpl, err := template.New(constants.EMAIL_TEXT).Parse(string(content))
	if err != nil {
		return nil, err
	}
	return tmpl, nil
}

// ValidateCSV CSV Validator.
func ValidateCSV(data []byte, expectedCols int) error {
	reader := csv.NewReader(bytes.NewReader(data))
	rowNum := constants.INT_ZERO

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.New(constants.INVALID_CSV_FORMAT + err.Error())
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

// ValidateEmail email validator.
func ValidateEmail(email string) error {
	_, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf(constants.EMAIL_ERROR, err)
	}
	return nil
}
