package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Tests for the scheduled transaction catch-up and "after N times" (fork addition)

// newMonthlyKualaLumpurTemplate returns a schedule like the user's QuickCash repayment: monthly on the given day, starting at local midnight of startDate
func newMonthlyKualaLumpurTemplate(day string, startDate time.Time) *TransactionTemplate {
	location, _ := time.LoadLocation("Asia/Kuala_Lumpur")
	start := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, location).Unix()
	created := time.Date(2026, 12, 18, 1, 6, 0, 0, location).Unix()

	return &TransactionTemplate{
		TemplateType:               TRANSACTION_TEMPLATE_TYPE_SCHEDULE,
		ScheduledFrequencyType:     TRANSACTION_SCHEDULE_FREQUENCY_TYPE_MONTHLY,
		ScheduledFrequency:         day,
		ScheduledStartTime:         &start,
		ScheduledAt:                960,
		ScheduledTimezoneName:      "Asia/Kuala_Lumpur",
		ScheduledTimezoneUtcOffset: 480,
		CreatedUnixTime:            created,
	}
}

func klDate(year int, month time.Month, day int) int64 {
	location, _ := time.LoadLocation("Asia/Kuala_Lumpur")
	return time.Date(year, month, day, 0, 0, 0, 0, location).Unix()
}

func TestTransactionTemplateGetNthScheduledTime(t *testing.T) {
	template := newMonthlyKualaLumpurTemplate("14", time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC))

	assert.Equal(t, klDate(2026, 12, 14), *template.GetNthScheduledTime(1))
	assert.Equal(t, klDate(2027, 1, 14), *template.GetNthScheduledTime(2))
	assert.Equal(t, klDate(2027, 11, 14), *template.GetNthScheduledTime(12))
	assert.Equal(t, klDate(2031, 11, 14), *template.GetNthScheduledTime(60))
	assert.Nil(t, template.GetNthScheduledTime(0))

	// the end date does not limit the count
	endTime := klDate(2027, 1, 1)
	template.ScheduledEndTime = &endTime
	assert.Equal(t, klDate(2027, 11, 14), *template.GetNthScheduledTime(12))

	// no start date, no count
	template.ScheduledStartTime = nil
	assert.Nil(t, template.GetNthScheduledTime(1))
}

func TestTransactionTemplateGetNthScheduledTime_WeeklyOnTwoDays(t *testing.T) {
	// Monday and Thursday, starting on Monday 4 Jan 2027: each day counts as one time
	template := newMonthlyKualaLumpurTemplate("1,4", time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC))
	template.ScheduledFrequencyType = TRANSACTION_SCHEDULE_FREQUENCY_TYPE_WEEKLY

	assert.Equal(t, klDate(2027, 1, 4), *template.GetNthScheduledTime(1))
	assert.Equal(t, klDate(2027, 1, 7), *template.GetNthScheduledTime(2))
	assert.Equal(t, klDate(2027, 1, 11), *template.GetNthScheduledTime(3))
}

func TestTransactionTemplateGetNthScheduledTime_LastDayOfMonth(t *testing.T) {
	template := newMonthlyKualaLumpurTemplate("-1", time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))

	assert.Equal(t, klDate(2027, 1, 31), *template.GetNthScheduledTime(1))
	assert.Equal(t, klDate(2027, 2, 28), *template.GetNthScheduledTime(2))
	assert.Equal(t, klDate(2027, 4, 30), *template.GetNthScheduledTime(4))
}

func TestTransactionTemplateGetScheduledPassedCount(t *testing.T) {
	template := newMonthlyKualaLumpurTemplate("14", time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC))
	template.ScheduledTotalCount = 3

	assert.Equal(t, int32(0), template.GetScheduledPassedCount(klDate(2026, 12, 13)))
	assert.Equal(t, int32(1), template.GetScheduledPassedCount(klDate(2026, 12, 14)))
	assert.Equal(t, int32(1), template.GetScheduledPassedCount(klDate(2026, 12, 18)))
	assert.Equal(t, int32(2), template.GetScheduledPassedCount(klDate(2027, 1, 14)))
	assert.Equal(t, int32(3), template.GetScheduledPassedCount(klDate(2030, 1, 1)))
}

func TestTransactionTemplateGetScheduledPastOccurrencesNotHandled_NewSchedule(t *testing.T) {
	// the QuickCash case: created on 18 Dec 2026 with a start date of 14 Oct 2026
	template := newMonthlyKualaLumpurTemplate("14", time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC))
	now := time.Date(2026, 12, 18, 1, 6, 0, 0, time.UTC).Unix()

	occurrences := template.GetScheduledPastOccurrencesNotHandled(nil, now)
	assert.Equal(t, 3, len(occurrences))
	assert.Equal(t, klDate(2026, 10, 14), occurrences[0].UnixTime)
	assert.Equal(t, klDate(2026, 11, 14), occurrences[1].UnixTime)
	assert.Equal(t, klDate(2026, 12, 14), occurrences[2].UnixTime)

	// the start date is in the future: nothing in the past
	template = newMonthlyKualaLumpurTemplate("4", time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 0, len(template.GetScheduledPastOccurrencesNotHandled(nil, now)))

	// no start date: nothing in the past
	template.ScheduledStartTime = nil
	assert.Equal(t, 0, len(template.GetScheduledPastOccurrencesNotHandled(nil, now)))
}

func TestTransactionTemplateGetScheduledPastOccurrencesNotHandled_EditedSchedule(t *testing.T) {
	previous := newMonthlyKualaLumpurTemplate("14", time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC))
	postedUntil := klDate(2026, 12, 18)
	previous.ScheduledPostedUntilTime = &postedUntil
	now := klDate(2027, 2, 1)

	// nothing changed: only the dates after "posted until" (14 Jan, missed if the job has not run) are listed
	edited := newMonthlyKualaLumpurTemplate("14", time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC))
	occurrences := edited.GetScheduledPastOccurrencesNotHandled(previous, now)
	assert.Equal(t, 1, len(occurrences))
	assert.Equal(t, klDate(2027, 1, 14), occurrences[0].UnixTime)

	// the start date is moved earlier: the dates before the old start date are listed too
	edited = newMonthlyKualaLumpurTemplate("14", time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC))
	occurrences = edited.GetScheduledPastOccurrencesNotHandled(previous, now)
	assert.Equal(t, 3, len(occurrences))
	assert.Equal(t, klDate(2026, 10, 14), occurrences[0].UnixTime)
	assert.Equal(t, klDate(2026, 11, 14), occurrences[1].UnixTime)
	assert.Equal(t, klDate(2027, 1, 14), occurrences[2].UnixTime)

	// a schedule saved before "posted until" existed is treated as handled up to now
	previous.ScheduledPostedUntilTime = nil
	edited = newMonthlyKualaLumpurTemplate("14", time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, 0, len(edited.GetScheduledPastOccurrencesNotHandled(previous, now)))
}

func TestTransactionTemplateGetScheduledOccurrences_DayMatchesTime(t *testing.T) {
	template := newMonthlyKualaLumpurTemplate("14", time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC))
	occurrences := template.GetScheduledOccurrences(klDate(2026, 12, 1), klDate(2027, 3, 1), false)

	assert.Equal(t, 3, len(occurrences))

	for _, occurrence := range occurrences {
		// local midnight in Kuala Lumpur is 16:00 UTC of the day before, which is scheduled_at (960 minutes) after that UTC day starts
		assert.Equal(t, occurrence.DayFirstUnixTimeInUTC+960*60, occurrence.UnixTime)
	}
}
