package models

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetTransactionInstalmentAmounts(t *testing.T) {
	assert.Equal(t, []int64{10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000}, GetTransactionInstalmentAmounts(120000, 12))
	assert.Equal(t, []int64{3334, 3333, 3333}, GetTransactionInstalmentAmounts(10000, 3))
	assert.Equal(t, []int64{1, 1}, GetTransactionInstalmentAmounts(2, 2))
	assert.Nil(t, GetTransactionInstalmentAmounts(100, 0))

	var total int64

	for _, amount := range GetTransactionInstalmentAmounts(99999, 7) {
		total += amount
	}

	assert.Equal(t, int64(99999), total)
}

func TestGetTransactionInstalmentUnixTime_Monthly(t *testing.T) {
	utcOffset := int16(8 * 60)
	location := time.FixedZone("UTC+8", 8*60*60)
	first := time.Date(2026, 1, 31, 10, 30, 0, 0, location).Unix()

	expected := []time.Time{
		time.Date(2026, 1, 31, 10, 30, 0, 0, location),
		time.Date(2026, 2, 28, 10, 30, 0, 0, location),
		time.Date(2026, 3, 31, 10, 30, 0, 0, location),
		time.Date(2026, 4, 30, 10, 30, 0, 0, location),
		time.Date(2027, 1, 31, 10, 30, 0, 0, location),
	}
	indexes := []int32{0, 1, 2, 3, 12}

	for i, index := range indexes {
		assert.Equal(t, expected[i].Unix(), GetTransactionInstalmentUnixTime(first, utcOffset, TRANSACTION_INSTALMENT_FREQUENCY_MONTHLY, index))
	}
}

func TestGetTransactionInstalmentUnixTime_WeeklyBiweeklyYearly(t *testing.T) {
	utcOffset := int16(8 * 60)
	location := time.FixedZone("UTC+8", 8*60*60)
	first := time.Date(2026, 12, 26, 9, 0, 0, 0, location).Unix()

	assert.Equal(t, time.Date(2027, 1, 2, 9, 0, 0, 0, location).Unix(), GetTransactionInstalmentUnixTime(first, utcOffset, TRANSACTION_INSTALMENT_FREQUENCY_WEEKLY, 1))
	assert.Equal(t, time.Date(2027, 1, 9, 9, 0, 0, 0, location).Unix(), GetTransactionInstalmentUnixTime(first, utcOffset, TRANSACTION_INSTALMENT_FREQUENCY_BIWEEKLY, 1))
	assert.Equal(t, time.Date(2028, 12, 26, 9, 0, 0, 0, location).Unix(), GetTransactionInstalmentUnixTime(first, utcOffset, TRANSACTION_INSTALMENT_FREQUENCY_YEARLY, 2))

	leapDay := time.Date(2028, 2, 29, 9, 0, 0, 0, location).Unix()
	assert.Equal(t, time.Date(2029, 2, 28, 9, 0, 0, 0, location).Unix(), GetTransactionInstalmentUnixTime(leapDay, utcOffset, TRANSACTION_INSTALMENT_FREQUENCY_YEARLY, 1))
}

func TestGetTransactionInstalmentComment(t *testing.T) {
	assert.Equal(t, "Phone (3/12)", GetTransactionInstalmentComment("Phone", 3, 12))
	assert.Equal(t, "Instalment 3/12", GetTransactionInstalmentComment("", 3, 12))
	assert.Equal(t, "Phone (settled)", GetTransactionInstalmentComment("Phone", TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER, 12))
	assert.Equal(t, "Instalments settled", GetTransactionInstalmentComment("", TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER, 12))

	longComment := strings.Repeat("手机", 100)
	result := GetTransactionInstalmentComment(longComment, 12, 12)
	assert.LessOrEqual(t, len(result), 255)
	assert.True(t, strings.HasSuffix(result, " (12/12)"))
}

func TestTransactionInstalmentFrequencyTypeIsValid(t *testing.T) {
	assert.False(t, TransactionInstalmentFrequencyType(0).IsValid())
	assert.True(t, TRANSACTION_INSTALMENT_FREQUENCY_WEEKLY.IsValid())
	assert.True(t, TRANSACTION_INSTALMENT_FREQUENCY_YEARLY.IsValid())
	assert.False(t, TransactionInstalmentFrequencyType(5).IsValid())
}

func TestGetDefaultTransactionInstalmentPostingMode(t *testing.T) {
	assert.Equal(t, TRANSACTION_INSTALMENT_POSTING_MODE_ALL_AT_ONCE, GetDefaultTransactionInstalmentPostingMode(ACCOUNT_CATEGORY_CREDIT_CARD))
	assert.Equal(t, TRANSACTION_INSTALMENT_POSTING_MODE_ALL_AT_ONCE, GetDefaultTransactionInstalmentPostingMode(ACCOUNT_CATEGORY_DEBT))
	assert.Equal(t, TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE, GetDefaultTransactionInstalmentPostingMode(ACCOUNT_CATEGORY_CASH))
	assert.Equal(t, TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE, GetDefaultTransactionInstalmentPostingMode(ACCOUNT_CATEGORY_CHECKING_ACCOUNT))
	assert.Equal(t, TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE, GetDefaultTransactionInstalmentPostingMode(ACCOUNT_CATEGORY_SAVINGS_ACCOUNT))
	assert.False(t, TRANSACTION_INSTALMENT_POSTING_MODE_DEFAULT.IsValid())
	assert.True(t, TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE.IsValid())
}

func TestTransactionInstalmentPlanSchedule(t *testing.T) {
	location := time.FixedZone("UTC+8", 8*60*60)
	plan := &TransactionInstalmentPlan{
		TotalAmount:     10000,
		InstalmentCount: 3,
		FrequencyType:   TRANSACTION_INSTALMENT_FREQUENCY_MONTHLY,
		PostingMode:     TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE,
		PostedCount:     1,
		FirstUnixTime:   time.Date(2026, 12, 2, 9, 0, 0, 0, location).Unix(),
		UtcOffset:       8 * 60,
	}

	assert.Equal(t, int64(3334), plan.GetPaymentAmount(1))
	assert.Equal(t, int64(3333), plan.GetPaymentAmount(3))
	assert.Equal(t, int64(0), plan.GetPaymentAmount(4))
	assert.Equal(t, time.Date(2027, 1, 2, 9, 0, 0, 0, location).Unix(), plan.GetPaymentUnixTime(2))
	assert.True(t, plan.HasPaymentsWaitingToBePosted())

	plan.PostedCount = 3
	assert.False(t, plan.HasPaymentsWaitingToBePosted())

	plan.PostedCount = 2
	plan.SettledTransactionId = 1
	assert.False(t, plan.HasPaymentsWaitingToBePosted())

	plan.SettledTransactionId = 0
	plan.PostingMode = TRANSACTION_INSTALMENT_POSTING_MODE_ALL_AT_ONCE
	assert.False(t, plan.HasPaymentsWaitingToBePosted())
}

func TestTransactionInstalmentPlanTagIdList(t *testing.T) {
	plan := &TransactionInstalmentPlan{}
	assert.Nil(t, plan.GetTagIdList())

	plan.SetTagIdList([]int64{123, 4567890123456789})
	assert.Equal(t, "123,4567890123456789", plan.TagIds)
	assert.Equal(t, []int64{123, 4567890123456789}, plan.GetTagIdList())
}
