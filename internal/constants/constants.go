//This file contains the constants needed for the application.
//
// Author: Jesús Cruz

package constants

const (
	START_SAVING_PROCESS      = "Starting file saving"
	PATH                      = "FILE_PATH"
	FILE_PREFIX               = "FILE_"
	FILE_EXTENSION            = ".csv"
	FILE_SAVE_ERROR           = "could not save file %s: %w"
	DIRECTORY_CREATE_ERROR    = "could not create directory %s: %w"
	INVALID                   = "INVALID"
	METHOD_NOT_ALLOWED        = "Method not allowed"
	ERROR                     = "ERROR"
	CONTENT_TYPE              = "Content-Type"
	APPLICATION_JSON          = "application/json"
	JSON_SERIALIZE_ERROR      = "error serializing JSON response"
	FILE_ACCEPTED_AND_PROCESS = "File accepted and is being processed."

	PERMISSIONS_FILE                = 0644
	BASE_URI_PATH                   = "/api"
	API_URI_CONTEXT_LEVEL_VERSION   = "/private/v1"
	API_URI_CONTEXT_RESOURCE        = "/transactions/upload"
	API_URI_CONTEXT_PROCESS_MAPPING = BASE_URI_PATH + API_URI_CONTEXT_LEVEL_VERSION + API_URI_CONTEXT_RESOURCE
	SERVER_STARTED_MSG              = "Server listening at http://localhost:8080"
	APP_PORT                        = ":8080"
	SERVER_STARTED_ERROR            = "Error starting server: "
	EMPTY                           = ""
	FILE_SAVED                      = "File saved successfully: %s\n"
	INVALID_CSV_FORMAT              = "invalid CSV format: "
	CSV_EMPTY                       = "CSV file is empty"
	ROW                             = "row "
	INVALID_COLUMNS                 = " has invalid number of columns"
	EMAIL                           = "email"
	FILE                            = "file"
	EMPTY_MAIL                      = "email cannot be empty"
	FILE_READ_ERROR                 = "failed to read file: "
	MULTIPART_ERROR                 = "failed to parse multipart form: "
	INT_ONE                         = 1
	INT_ZERO                        = 0
	INT_SIX                         = 6
	INT_SEVEN                       = 7
	INT_TEN                         = 10
	INT_TWENTY                      = 20
	SWAGGER                         = "/swagger/"
	WATCHING_DIRECTORY              = "watching directory:"
	NEW_FILE_DETECTED               = "New file detected:"
	WATCHER_ERROR                   = "watcher error: %w"
	ADD_DIRECTORY_ERROR             = "add directory error: %w"
	WATCHER_CREATE_ERROR            = "failed to create watcher: %w"
	WATCHER_FAILED                  = "error: %v"
	INT_FIVE_HUNDRED                = 500

	EMAIL_USERNAME     = "EMAIL_USERNAME"
	EMAIL_PASSWORD     = "EMAIL_PASSWORD"
	SMTP_HOST          = "SMTP_HOST"
	SMTP_PORT          = "SMTP_PORT"
	START_SEND_EMAIL   = "Starting email sending"
	FROM               = "From"
	TO                 = "To"
	SUBJECT            = "Subject"
	SEND_MAIL_TO       = "Sending email to:"
	SEND_MAIL_ERROR    = "error sending email: %w"
	TEXT_HTML          = "text/html"
	STORI_LOGO_PATH    = "static/img/stori-logo.png"
	CONTENT_ID         = "Content-ID"
	STORI_LOGO         = "<stori-logo>"
	SUCCESS_EMAIL_SEND = "email sent successfully"

	DRIVER_NAME        = "mysql"
	DB_USERNAME        = "DB_USERNAME"
	DB_PASSWORD        = "DB_PASSWORD"
	DB_HOST            = "DB_HOST"
	DB_PORT            = "DB_PORT"
	DB_NAME            = "DB_NAME"
	HANDLER_ERROR      = "error opening connection: "
	CONNECTION_ERROR   = "could not establish connection with db: "
	CONNECTION_SUCCESS = "successful connection "

	TRANSACTION_BEGIN_ERROR = "error starting transaction: %w"
	ERROR_PREPARE_STATEMENT = "error preparing statement: %w"
	ERROR_INSERT_STATEMENT  = "insert error: %w"
	ROLLBACK_ERROR          = "rollback error: %w"
	INSERT_STATEMENT        = `
		INSERT INTO transactions 
		(id, account, transaction_date, transaction_time, transaction_type, reference, amount, batchId) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	ERROR_END_COMMIT         = "error committing transaction: %w"
	OPEN_FILE_ERROR          = "could not open file %s: %w"
	READ_FILE_ERROR          = "could not read file %s: %w"
	EMAIL_TEXT               = "email"
	START_PROCESS            = "Starting file processing "
	ERROR_MSG                = "error - %v"
	TOTAL_READ_REGISTER      = "records readed: %d\n"
	ACCOUNT_SUMMARY          = "Account  summary: %+v\n"
	REGISTER_TO_INSERT       = "records to insert"
	TOTAL_INSERT             = "total records to insert: %d\n"
	TEMPLATE_NAME            = "templates/template.html"
	ACCOUNT_SUMMARY_SUBJECT  = "Stori"
	TOTAL_REGISTER_INSERTED  = "Total records inserted: %d\n"
	CREDIT_CONSTANT          = "credit"
	DEBIT_CONSTANT           = "debit"
	DATE_FORMAT              = "2006-01-02"
	MONTH_FORMAT             = "January"
	PARSING_DATE_ERROR       = "Error parsing date: %v"
	ACCOUNT_TRANSACTIONS_FMT = "Id: %s, Account: %s, TransactionDate: %s, TransactionTime: %s,  Reference: %s, Amount:  %s, BatchId: %s\n"

	JANUARY   = "January"
	FEBRUARY  = "February"
	MARCH     = "March"
	APRIL     = "April"
	MAY       = "May"
	JUNE      = "June"
	JULY      = "July"
	AUGUST    = "August"
	SEPTEMBER = "September"
	OCTOBER   = "October"
	NOVEMBER  = "November"
	DECEMBER  = "December"

	READ_OS_FILE_ERROR    = "Error reading file for validation: %v"
	RENDER_TEMPLATE_ERROR = "Error render template: %v"
	EMAIL_ERROR           = "invalid email address: %w"
	SKIP_MAIL             = "skipping email send"
)
