package api

// Scheduled transactions: past dates and "after N times" (fork addition)

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// ScheduledTransactionPreviewHandler returns the past dates of the schedule being edited that have not been added yet,
// and its end date when it ends after a number of times
func (a *TransactionTemplatesApi) ScheduledTransactionPreviewHandler(c *core.WebContext) (any, *errs.Error) {
	var previewReq models.ScheduledTransactionPreviewRequest
	err := c.ShouldBindJSON(&previewReq)

	if err != nil {
		log.Warnf(c, "[transaction_schedules.ScheduledTransactionPreviewHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if !a.CurrentConfig().EnableScheduledTransaction {
		return nil, errs.ErrScheduledTransactionNotEnabled
	}

	uid := c.GetCurrentUid()
	now := time.Now().Unix()
	var previous *models.TransactionTemplate

	if previewReq.TemplateId > 0 {
		previous, err = a.templates.GetTemplateByTemplateId(c, uid, previewReq.TemplateId)

		if err != nil {
			log.Errorf(c, "[transaction_schedules.ScheduledTransactionPreviewHandler] failed to get template \"id:%d\" for user \"uid:%d\", because %s", previewReq.TemplateId, uid, err.Error())
			return nil, errs.Or(err, errs.ErrOperationFailed)
		}

		if previous.TemplateType != models.TRANSACTION_TEMPLATE_TYPE_SCHEDULE {
			return nil, errs.ErrTransactionTemplateTypeInvalid
		}
	}

	location, err := time.LoadLocation(previewReq.ScheduledTimezoneName)

	if err != nil {
		return nil, errs.ErrTransactionTimeZoneInvalid
	}

	template := &models.TransactionTemplate{
		Uid:                        uid,
		TemplateType:               models.TRANSACTION_TEMPLATE_TYPE_SCHEDULE,
		ScheduledFrequencyType:     previewReq.ScheduledFrequencyType,
		ScheduledFrequency:         a.getOrderedFrequencyValues(previewReq.ScheduledFrequency),
		ScheduledTimezoneName:      previewReq.ScheduledTimezoneName,
		ScheduledTimezoneUtcOffset: previewReq.ScheduledTimezoneUtcOffset,
		CreatedUnixTime:            now,
	}

	if previous != nil {
		template.CreatedUnixTime = previous.CreatedUnixTime
	}

	template.ScheduledAt = utils.GetScheduledTransactionScheduledAt(template.CreatedUnixTime, location)

	err = a.setScheduledTemplateDatesAndCount(template, previewReq.ScheduledStartDate, previewReq.ScheduledEndDate, previewReq.ScheduledTotalCount, location, now)

	if err != nil {
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	response := &models.ScheduledTransactionPreviewResponse{
		PastTimes: make([]int64, 0),
	}

	if template.ScheduledFrequencyType != models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_DISABLED {
		pastOccurrences := template.GetScheduledPastOccurrencesNotHandled(previous, now)

		if len(pastOccurrences) > models.SCHEDULED_TRANSACTION_MAX_PAST_TIMES {
			pastOccurrences = pastOccurrences[:models.SCHEDULED_TRANSACTION_MAX_PAST_TIMES]
			response.TooManyPastTimes = true
		}

		for _, occurrence := range pastOccurrences {
			response.PastTimes = append(response.PastTimes, occurrence.UnixTime)
		}
	}

	if template.ScheduledTotalCount > 0 && template.ScheduledEndTime != nil {
		endDate := utils.FormatUnixTimeToLongDate(*template.ScheduledEndTime, location)
		response.EndDate = &endDate
		response.LastTime = template.GetNthScheduledTime(template.ScheduledTotalCount)
	}

	return response, nil
}

// setScheduledTemplateDatesAndCount sets the start date, end date and "after N times" of a schedule.
// When the schedule ends after a number of times, its end date is the date of the last time (the end date sent is ignored),
// and a schedule without a start date starts today.
func (a *TransactionTemplatesApi) setScheduledTemplateDatesAndCount(template *models.TransactionTemplate, startDate *string, endDate *string, totalCount int32, location *time.Location, now int64) error {
	template.ScheduledStartTime = nil
	template.ScheduledEndTime = nil
	template.ScheduledTotalCount = 0

	if totalCount < 0 || totalCount > models.SCHEDULED_TRANSACTION_MAX_TOTAL_COUNT {
		return errs.ErrScheduledTransactionTotalCountInvalid
	}

	if startDate != nil {
		startTime, err := utils.ParseFromLongDateFirstTimeInTimezone(*startDate, location)

		if err != nil {
			return err
		}

		startUnixTime := startTime.Unix()
		template.ScheduledStartTime = &startUnixTime
	} else if totalCount > 0 {
		startTime, err := utils.ParseFromLongDateFirstTimeInTimezone(utils.FormatUnixTimeToLongDate(now, location), location)

		if err != nil {
			return err
		}

		startUnixTime := startTime.Unix()
		template.ScheduledStartTime = &startUnixTime
	}

	if totalCount > 0 {
		if template.ScheduledFrequencyType == models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_DISABLED {
			return errs.ErrScheduledTransactionTotalCountInvalid
		}

		lastTime := template.GetNthScheduledTime(totalCount)

		if lastTime == nil {
			return errs.ErrScheduledTransactionTotalCountInvalid
		}

		endTime, err := utils.ParseFromLongDateLastTimeInTimezone(utils.FormatUnixTimeToLongDate(*lastTime, location), location)

		if err != nil {
			return err
		}

		endUnixTime := endTime.Unix()
		template.ScheduledEndTime = &endUnixTime
		template.ScheduledTotalCount = totalCount
	} else if endDate != nil {
		endTime, err := utils.ParseFromLongDateLastTimeInTimezone(*endDate, location)

		if err != nil {
			return err
		}

		endUnixTime := endTime.Unix()
		template.ScheduledEndTime = &endUnixTime
	}

	if template.ScheduledStartTime != nil && template.ScheduledEndTime != nil && *template.ScheduledStartTime > *template.ScheduledEndTime {
		return errs.ErrScheduledTransactionTemplateStartDataLaterThanEndDate
	}

	return nil
}

// getScheduledPastOccurrencesToAdd checks that every past time the user ticked is a past date of the schedule that has not been handled,
// and returns them oldest first
func (a *TransactionTemplatesApi) getScheduledPastOccurrencesToAdd(template *models.TransactionTemplate, previous *models.TransactionTemplate, pastTimesToAdd []int64, now int64) ([]models.ScheduledTransactionOccurrence, error) {
	if len(pastTimesToAdd) < 1 {
		return nil, nil
	}

	if len(pastTimesToAdd) > models.SCHEDULED_TRANSACTION_MAX_PAST_TIMES {
		return nil, errs.ErrScheduledTransactionTooManyPastTimes
	}

	wanted := make(map[int64]bool, len(pastTimesToAdd))

	for _, pastTime := range pastTimesToAdd {
		wanted[pastTime] = true
	}

	result := make([]models.ScheduledTransactionOccurrence, 0, len(wanted))

	for _, occurrence := range template.GetScheduledPastOccurrencesNotHandled(previous, now) {
		if wanted[occurrence.UnixTime] {
			result = append(result, occurrence)
			delete(wanted, occurrence.UnixTime)
		}
	}

	if len(wanted) > 0 {
		return nil, errs.ErrScheduledTransactionPastTimeInvalid
	}

	return result, nil
}
