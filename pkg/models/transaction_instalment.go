package models

import (
	"strconv"
	"strings"
	"time"
)

// TransactionInstalmentFrequencyType represents how often instalments are paid
type TransactionInstalmentFrequencyType byte

// Instalment frequency types
const (
	TRANSACTION_INSTALMENT_FREQUENCY_WEEKLY   TransactionInstalmentFrequencyType = 1
	TRANSACTION_INSTALMENT_FREQUENCY_BIWEEKLY TransactionInstalmentFrequencyType = 2
	TRANSACTION_INSTALMENT_FREQUENCY_MONTHLY  TransactionInstalmentFrequencyType = 3
	TRANSACTION_INSTALMENT_FREQUENCY_YEARLY   TransactionInstalmentFrequencyType = 4
	TRANSACTION_INSTALMENT_MIN_COUNT          int32                              = 2
	TRANSACTION_INSTALMENT_MAX_COUNT          int32                              = 60
	TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER  int32                              = 0
)

// IsValid returns whether the frequency type is supported
func (f TransactionInstalmentFrequencyType) IsValid() bool {
	return f >= TRANSACTION_INSTALMENT_FREQUENCY_WEEKLY && f <= TRANSACTION_INSTALMENT_FREQUENCY_YEARLY
}

// TransactionInstalmentPostingMode represents when the payments of an instalment plan are added as transactions
type TransactionInstalmentPostingMode byte

// Instalment posting modes
const (
	TRANSACTION_INSTALMENT_POSTING_MODE_DEFAULT     TransactionInstalmentPostingMode = 0
	TRANSACTION_INSTALMENT_POSTING_MODE_ALL_AT_ONCE TransactionInstalmentPostingMode = 1
	TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE TransactionInstalmentPostingMode = 2
)

// IsValid returns whether the posting mode is supported
func (m TransactionInstalmentPostingMode) IsValid() bool {
	return m == TRANSACTION_INSTALMENT_POSTING_MODE_ALL_AT_ONCE || m == TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE
}

// GetDefaultTransactionInstalmentPostingMode returns the posting mode used when none is chosen:
// credit cards and debts show everything owed at once, other accounts only lose money when a payment is due
func GetDefaultTransactionInstalmentPostingMode(accountCategory AccountCategory) TransactionInstalmentPostingMode {
	if accountCategory == ACCOUNT_CATEGORY_CREDIT_CARD || accountCategory == ACCOUNT_CATEGORY_DEBT {
		return TRANSACTION_INSTALMENT_POSTING_MODE_ALL_AT_ONCE
	}

	return TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE
}

// TransactionInstalmentPlan represents an expense split into several instalment payments.
// The plan id is the transaction id of the first payment.
// When the posting mode is "on due date", only the payments that are due have been added as transactions (PostedCount),
// and the account, category, tags and timing fields are used to add the rest later.
type TransactionInstalmentPlan struct {
	PlanId               int64                              `xorm:"PK"`
	Uid                  int64                              `xorm:"INDEX(IDX_transaction_instalment_plan_uid_deleted) NOT NULL"`
	Deleted              bool                               `xorm:"INDEX(IDX_transaction_instalment_plan_uid_deleted) NOT NULL"`
	TotalAmount          int64                              `xorm:"NOT NULL"`
	InstalmentCount      int32                              `xorm:"NOT NULL"`
	FrequencyType        TransactionInstalmentFrequencyType `xorm:"NOT NULL"`
	Comment              string                             `xorm:"VARCHAR(255) NOT NULL"`
	SettledTransactionId int64                              `xorm:"NOT NULL"`
	PostingMode          TransactionInstalmentPostingMode   `xorm:"NOT NULL DEFAULT 1"`
	PostedCount          int32                              `xorm:"NOT NULL DEFAULT 0"`
	AccountId            int64                              `xorm:"NOT NULL DEFAULT 0"`
	CategoryId           int64                              `xorm:"NOT NULL DEFAULT 0"`
	TagIds               string                             `xorm:"VARCHAR(255) NOT NULL DEFAULT ''"`
	HideAmount           bool                               `xorm:"NOT NULL DEFAULT false"`
	FirstUnixTime        int64                              `xorm:"NOT NULL DEFAULT 0"`
	UtcOffset            int16                              `xorm:"NOT NULL DEFAULT 0"`
	CreatedUnixTime      int64
	UpdatedUnixTime      int64
	DeletedUnixTime      int64
}

// IsPostingOnDueDate returns whether the payments of this plan are added one by one on their due dates
func (p *TransactionInstalmentPlan) IsPostingOnDueDate() bool {
	return p.PostingMode == TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE
}

// HasPaymentsWaitingToBePosted returns whether this plan still has payments that have not been added as transactions
func (p *TransactionInstalmentPlan) HasPaymentsWaitingToBePosted() bool {
	return !p.Deleted && p.IsPostingOnDueDate() && p.SettledTransactionId == 0 && p.PostedCount < p.InstalmentCount
}

// GetPaymentUnixTime returns the due time of the payment with the given number (starting from 1)
func (p *TransactionInstalmentPlan) GetPaymentUnixTime(number int32) int64 {
	return GetTransactionInstalmentUnixTime(p.FirstUnixTime, p.UtcOffset, p.FrequencyType, number-1)
}

// GetTagIdList returns the tag ids saved with the plan
func (p *TransactionInstalmentPlan) GetTagIdList() []int64 {
	var tagIds []int64

	for _, tagId := range strings.Split(p.TagIds, ",") {
		id, err := strconv.ParseInt(tagId, 10, 64)

		if err == nil && id > 0 {
			tagIds = append(tagIds, id)
		}
	}

	return tagIds
}

// SetTagIdList saves the tag ids with the plan
func (p *TransactionInstalmentPlan) SetTagIdList(tagIds []int64) {
	tagIdStrings := make([]string, len(tagIds))

	for i := 0; i < len(tagIds); i++ {
		tagIdStrings[i] = strconv.FormatInt(tagIds[i], 10)
	}

	p.TagIds = strings.Join(tagIdStrings, ",")
}

// GetPaymentAmount returns the amount of the payment with the given number (starting from 1)
func (p *TransactionInstalmentPlan) GetPaymentAmount(number int32) int64 {
	amounts := GetTransactionInstalmentAmounts(p.TotalAmount, p.InstalmentCount)

	if number < 1 || int(number) > len(amounts) {
		return 0
	}

	return amounts[number-1]
}

// TransactionInstalmentIndex links a transaction to the instalment plan it belongs to
type TransactionInstalmentIndex struct {
	TransactionId    int64 `xorm:"PK"`
	Uid              int64 `xorm:"INDEX(IDX_transaction_instalment_index_uid_deleted_plan_id) NOT NULL"`
	Deleted          bool  `xorm:"INDEX(IDX_transaction_instalment_index_uid_deleted_plan_id) NOT NULL"`
	PlanId           int64 `xorm:"INDEX(IDX_transaction_instalment_index_uid_deleted_plan_id) NOT NULL"`
	InstalmentNumber int32 `xorm:"NOT NULL"`
	CreatedUnixTime  int64
	UpdatedUnixTime  int64
	DeletedUnixTime  int64
}

// TransactionInstalmentCreateRequest represents all parameters of creating an expense paid in instalments
type TransactionInstalmentCreateRequest struct {
	Transaction     *TransactionCreateRequest          `json:"transaction" binding:"required"`
	InstalmentCount int32                              `json:"instalmentCount" binding:"required,min=2,max=60"`
	FrequencyType   TransactionInstalmentFrequencyType `json:"frequencyType" binding:"required,min=1,max=4"`
	PostingMode     TransactionInstalmentPostingMode   `json:"postingMode" binding:"min=0,max=2"`
}

// TransactionInstalmentGetRequest represents all parameters of getting the instalment plan of a transaction
type TransactionInstalmentGetRequest struct {
	TransactionId int64 `form:"transaction_id,string" binding:"required,min=1"`
}

// TransactionInstalmentSettleRequest represents all parameters of settling an instalment plan in full
type TransactionInstalmentSettleRequest struct {
	PlanId          int64  `json:"planId,string" binding:"required,min=1"`
	Time            int64  `json:"time" binding:"required,min=1"`
	UtcOffset       int16  `json:"utcOffset" binding:"min=-720,max=840"`
	Amount          int64  `json:"amount" binding:"min=1"`
	ClientSessionId string `json:"clientSessionId"`
}

// TransactionInstalmentDeleteRequest represents all parameters of deleting a whole instalment plan
type TransactionInstalmentDeleteRequest struct {
	PlanId int64 `json:"planId,string" binding:"required,min=1"`
}

// TransactionInstalmentPaymentResponse represents one payment of an instalment plan.
// A payment that has not been added as a transaction yet has no transaction id and Posted is false.
type TransactionInstalmentPaymentResponse struct {
	TransactionId    string `json:"transactionId,omitempty"`
	InstalmentNumber int32  `json:"instalmentNumber"`
	Time             int64  `json:"time"`
	UtcOffset        int16  `json:"utcOffset"`
	Amount           int64  `json:"amount"`
	AccountId        string `json:"accountId"`
	Posted           bool   `json:"posted"`
}

// TransactionInstalmentPlanInfoResponse represents the instalment plan a transaction belongs to
type TransactionInstalmentPlanInfoResponse struct {
	Exists               bool                                    `json:"exists"`
	PlanId               string                                  `json:"planId,omitempty"`
	TotalAmount          int64                                   `json:"totalAmount,omitempty"`
	InstalmentCount      int32                                   `json:"instalmentCount,omitempty"`
	FrequencyType        TransactionInstalmentFrequencyType      `json:"frequencyType,omitempty"`
	Comment              string                                  `json:"comment,omitempty"`
	PostingMode          TransactionInstalmentPostingMode        `json:"postingMode,omitempty"`
	AccountId            string                                  `json:"accountId,omitempty"`
	CategoryId           string                                  `json:"categoryId,omitempty"`
	Settled              bool                                    `json:"settled,omitempty"`
	SettledTransactionId string                                  `json:"settledTransactionId,omitempty"`
	CurrentNumber        int32                                   `json:"currentNumber"`
	Payments             []*TransactionInstalmentPaymentResponse `json:"payments,omitempty"`
}

// GetTransactionInstalmentAmounts splits the total amount into the given number of payments.
// Any amount left over after an even split is added to the first payment.
func GetTransactionInstalmentAmounts(totalAmount int64, count int32) []int64 {
	if count < 1 {
		return nil
	}

	amounts := make([]int64, count)
	baseAmount := totalAmount / int64(count)
	remainder := totalAmount - baseAmount*int64(count)

	for i := int32(0); i < count; i++ {
		amounts[i] = baseAmount
	}

	amounts[0] += remainder

	return amounts
}

// GetTransactionInstalmentUnixTime returns the time of the instalment with the given zero-based index.
// For monthly and yearly plans, a day that does not exist in the target month (e.g. 31st) becomes the last day of that month.
func GetTransactionInstalmentUnixTime(firstUnixTime int64, utcOffsetMinutes int16, frequencyType TransactionInstalmentFrequencyType, index int32) int64 {
	location := time.FixedZone("Instalment Timezone", int(utcOffsetMinutes)*60)
	firstTime := time.Unix(firstUnixTime, 0).In(location)

	switch frequencyType {
	case TRANSACTION_INSTALMENT_FREQUENCY_WEEKLY:
		return firstTime.AddDate(0, 0, int(index)*7).Unix()
	case TRANSACTION_INSTALMENT_FREQUENCY_BIWEEKLY:
		return firstTime.AddDate(0, 0, int(index)*14).Unix()
	case TRANSACTION_INSTALMENT_FREQUENCY_MONTHLY:
		return addMonthsKeepingDay(firstTime, int(index)).Unix()
	case TRANSACTION_INSTALMENT_FREQUENCY_YEARLY:
		return addMonthsKeepingDay(firstTime, int(index)*12).Unix()
	default:
		return firstTime.Unix()
	}
}

func addMonthsKeepingDay(t time.Time, months int) time.Time {
	firstOfTargetMonth := time.Date(t.Year(), t.Month(), 1, t.Hour(), t.Minute(), t.Second(), 0, t.Location()).AddDate(0, months, 0)
	lastDayOfTargetMonth := firstOfTargetMonth.AddDate(0, 1, -1).Day()
	day := t.Day()

	if day > lastDayOfTargetMonth {
		day = lastDayOfTargetMonth
	}

	return time.Date(firstOfTargetMonth.Year(), firstOfTargetMonth.Month(), day, t.Hour(), t.Minute(), t.Second(), 0, t.Location())
}

// GetTransactionInstalmentComment returns the comment of one payment, e.g. "Phone (3/12)" or "Instalment 3/12"
func GetTransactionInstalmentComment(baseComment string, number int32, count int32) string {
	if number == TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER {
		return withCommentSuffix(baseComment, " (settled)", "Instalments settled")
	}

	suffix := " (" + int32ToString(number) + "/" + int32ToString(count) + ")"
	return withCommentSuffix(baseComment, suffix, "Instalment "+int32ToString(number)+"/"+int32ToString(count))
}

func withCommentSuffix(baseComment string, suffix string, commentWhenEmpty string) string {
	if baseComment == "" {
		return commentWhenEmpty
	}

	maxBaseBytes := 255 - len(suffix)
	runes := []rune(baseComment)

	for len(string(runes)) > maxBaseBytes && len(runes) > 0 {
		runes = runes[:len(runes)-1]
	}

	return string(runes) + suffix
}

func int32ToString(value int32) string {
	return strconv.Itoa(int(value))
}
