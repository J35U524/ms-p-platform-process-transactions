// Implementation of the TransactionsFileProcessor that contains the  logic for  file processing.
//
// Author: Jesús Cruz

package business

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"ms-p-platform-process-transactions/internal/constants"
	"ms-p-platform-process-transactions/internal/entity"
	"ms-p-platform-process-transactions/internal/model"
	"ms-p-platform-process-transactions/internal/service"
	"ms-p-platform-process-transactions/internal/util"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"html/template"
)

type LocalTransactionsFileProcessor struct {
	filePath string
	repo     service.TransactionRepository
	email    service.TransactionEmailSender
}

// NewLocalTransactionsFileProcessor Constructor for dependency injection.
func NewLocalTransactionsFileProcessor(r service.TransactionRepository, e service.TransactionEmailSender) service.TransactionsFileProcessor {
	return &LocalTransactionsFileProcessor{
		repo:  r,
		email: e,
	}
}

// ProcessTransactionsFile in charge of processing the file
func (s *LocalTransactionsFileProcessor) ProcessTransactionsFile(fullPath string) error {

	fileName := filepath.Base(fullPath)
	filePath := filepath.Dir(fullPath)
	batchId := strings.TrimSuffix(strings.TrimPrefix(fileName, constants.FILE_PREFIX), constants.FILE_EXTENSION)

	log.Println(constants.START_PROCESS)

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf(constants.READ_OS_FILE_ERROR, err)
	}

	if err := util.ValidateCSV(data, constants.INT_SEVEN); err != nil {
		return err
	}

	records, err := util.ReadFile(fileName, filePath)
	if err != nil {
		return err
	}

	log.Printf(constants.TOTAL_READ_REGISTER, len(records)-1)

	printRecords(records)

	accountSummary := buildAccountSummary(records)

	log.Printf(constants.ACCOUNT_SUMMARY, accountSummary)

	recordsToSave := s.buildRecordsToSave(records)

	log.Println(constants.REGISTER_TO_INSERT)

	printRecords(recordsToSave)

	log.Printf(constants.TOTAL_INSERT, len(recordsToSave))

	if len(recordsToSave) > 0 {
		var transactions = buildTransactionsList(recordsToSave, batchId)

		_, err = s.SaveTransactions(transactions)

		if err != nil {
			return err
		}
	}

	email := records[constants.INT_ONE][constants.INT_SIX]

	if err := util.ValidateEmail(email); err != nil {
		log.Printf(constants.SKIP_MAIL, err)
		return err
	}

	templateAsString, err := util.LoadTemplate(constants.TEMPLATE_NAME)

	if err != nil {
		return err
	}

	htmlBody, err := renderTemplate(templateAsString, accountSummary)

	if err != nil {
		return err
	}

	if err = s.email.SendEmail(email, constants.ACCOUNT_SUMMARY_SUBJECT, htmlBody); err != nil {
		return err
	}

	return err
}

// buildRecordsToSave Builds a slice with those records that are not present in the db.
func (s *LocalTransactionsFileProcessor) buildRecordsToSave(records [][]string) [][]string {

	var recordsToSave [][]string

	for i, record := range records {

		if i == 0 {
			continue
		}

		recordsToSave = append(recordsToSave, record)
	}

	return recordsToSave
}

// SaveTransactions saves all transactions.
func (s *LocalTransactionsFileProcessor) SaveTransactions(transactions []entity.Transaction) (int64, error) {

	insertedCount, err := s.repo.SaveAll(transactions)

	if err != nil {
		return 0, err
	}

	log.Printf(constants.TOTAL_REGISTER_INSERTED, insertedCount)

	return int64(insertedCount), err

}

// buildTransactionsList builds the list of entities of type Transaction.
func buildTransactionsList(records [][]string, batchId string) []entity.Transaction {

	var transactions []entity.Transaction

	for _, record := range records {

		id, _ := strconv.Atoi(record[0])
		amount, _ := strconv.ParseFloat(record[5], 64)
		transactionType := constants.CREDIT_CONSTANT

		if amount < 0 {
			transactionType = constants.DEBIT_CONSTANT
		}

		t := entity.Transaction{
			Id:              int64(id),
			Account:         record[1],
			TransactionDate: record[2],
			TransactionTime: record[3],
			TransactionType: transactionType,
			Reference:       record[4],
			Amount:          math.Abs(amount),
			BatchId:         batchId,
		}

		transactions = append(transactions, t)

	}

	return transactions
}

// buildAccountSummary to build the account summary
func buildAccountSummary(records [][]string) model.AccountSummary {

	accountSummary := model.AccountSummary{
		Account: records[1][1],
	}

	monthMap := make(map[string]int)

	for i, record := range records {

		if i == 0 {
			continue
		}

		date, err := time.Parse(constants.DATE_FORMAT, record[2])

		if err != nil {
			log.Printf(constants.PARSING_DATE_ERROR, err)
		}

		month := date.Format(constants.MONTH_FORMAT)

		amount, _ := strconv.ParseFloat(record[5], 64)

		if amount < 0 {
			accountSummary.AverageDebitAmount += amount
			accountSummary.TotalDebitTransactions++
		} else {
			accountSummary.AverageCreditAmount += amount
			accountSummary.TotalCreditTransactions++
		}

		accountSummary.Balance += amount
		monthMap[month]++

	}

	if accountSummary.TotalDebitTransactions > 0 {
		accountSummary.AverageDebitAmount /= float64(accountSummary.TotalDebitTransactions)
	}

	if accountSummary.TotalCreditTransactions > 0 {
		accountSummary.AverageCreditAmount /= float64(accountSummary.TotalCreditTransactions)
	}

	accountSummary.TransactionsByMonth = orderedMonths(monthMap)

	return accountSummary
}

// printRecords imprime la lista de transacciones.
func printRecords(records [][]string) {
	for _, record := range records {
		log.Printf(
			constants.ACCOUNT_TRANSACTIONS_FMT,
			record[0], record[1], record[2], record[3], record[4], record[5], record[6],
		)
	}
}

// renderTemplate para renderizar el body del correo.
func renderTemplate(tmpl *template.Template, data interface{}) (string, error) {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return constants.EMPTY, fmt.Errorf(constants.RENDER_TEMPLATE_ERROR, err)
	}
	return buf.String(), nil
}

// orderedMonths sorts transactions by month order
func orderedMonths(transactions map[string]int) []model.MonthCount {

	var monthOrder = []string{
		constants.JANUARY, constants.FEBRUARY, constants.MARCH, constants.APRIL, constants.MAY, constants.JUNE, constants.JULY, constants.AUGUST, constants.SEPTEMBER,
		constants.OCTOBER, constants.NOVEMBER, constants.DECEMBER,
	}

	orderedMonths := []model.MonthCount{}
	for _, month := range monthOrder {
		if count, ok := transactions[month]; ok {
			orderedMonths = append(orderedMonths, model.MonthCount{Month: month, Count: count})
		}
	}
	return orderedMonths

}
