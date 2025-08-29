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
	INVALID_CSV                     = "invalid CSV format: "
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
)
