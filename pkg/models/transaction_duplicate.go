package models

// Duplicate check for imported statements (fork addition)

// TRANSACTION_DUPLICATE_CHECK_MAX_ITEMS is the maximum number of rows checked in one request
const TRANSACTION_DUPLICATE_CHECK_MAX_ITEMS = 1000

// TRANSACTION_DUPLICATE_CHECK_TIME_WINDOW_SECONDS is how far apart (before or after) two dates may be and still count as the same transaction,
// because a statement often shows the posting date, a few days after the purchase was recorded
const TRANSACTION_DUPLICATE_CHECK_TIME_WINDOW_SECONDS int64 = 3 * 24 * 60 * 60

// TransactionDuplicateCheckItem represents one row to compare with the transactions that already exist
type TransactionDuplicateCheckItem struct {
	Type                 TransactionType `json:"type" binding:"required,min=1,max=4"`
	Time                 int64           `json:"time" binding:"required,min=1"`
	SourceAccountId      int64           `json:"sourceAccountId,string" binding:"min=0"`
	SourceAmount         int64           `json:"sourceAmount"`
	DestinationAccountId int64           `json:"destinationAccountId,string" binding:"min=0"`
	DestinationAmount    int64           `json:"destinationAmount"`
}

// TransactionDuplicateCheckRequest represents all parameters of checking rows for possible duplicates
type TransactionDuplicateCheckRequest struct {
	Items []*TransactionDuplicateCheckItem `json:"items" binding:"required,max=1000,dive"`
}
