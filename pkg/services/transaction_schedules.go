package services

// Scheduled transactions that catch up (fork addition):
// every schedule remembers the time up to which its planned transactions have been handled ("posted until"),
// so that dates missed while the server was down are added later, and past dates can be added when a schedule is saved.

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// scheduledTransactionRecords is a transaction made from a schedule, with everything needed to save it
type scheduledTransactionRecords struct {
	transaction *models.Transaction
	tagIndexes  []*models.TransactionTagIndex
	tagIds      []int64
}

// CreateScheduledTemplateWithPastTransactions saves a new scheduled transaction template,
// and adds the transactions of the given past dates, all in one database transaction
func (s *TransactionService) CreateScheduledTemplateWithPastTransactions(c core.Context, template *models.TransactionTemplate, pastOccurrences []models.ScheduledTransactionOccurrence) error {
	if template.Uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	template.TemplateId = s.GenerateUuid(uuid.UUID_TYPE_TEMPLATE)

	if template.TemplateId < 1 {
		return errs.ErrSystemIsBusy
	}

	now := time.Now().Unix()
	template.Deleted = false
	template.UpdatedUnixTime = now

	if template.CreatedUnixTime == 0 {
		template.CreatedUnixTime = now
	}

	records, err := s.buildScheduledTransactionRecords(c, template, pastOccurrences)

	if err != nil {
		return err
	}

	return s.UserDataDB(template.Uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		err := TransactionTemplates.isTemplateValid(sess, template)

		if err != nil {
			return err
		}

		_, err = sess.Insert(template)

		if err != nil {
			return err
		}

		return s.saveScheduledTransactionRecords(c, sess, records)
	})
}

// ModifyScheduledTemplateWithPastTransactions saves an existing scheduled transaction template,
// and adds the transactions of the given past dates, all in one database transaction
func (s *TransactionService) ModifyScheduledTemplateWithPastTransactions(c core.Context, template *models.TransactionTemplate, pastOccurrences []models.ScheduledTransactionOccurrence) error {
	if template.Uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	template.UpdatedUnixTime = time.Now().Unix()

	records, err := s.buildScheduledTransactionRecords(c, template, pastOccurrences)

	if err != nil {
		return err
	}

	return s.UserDataDB(template.Uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		err := TransactionTemplates.isTemplateValid(sess, template)

		if err != nil {
			return err
		}

		updatedRows, err := sess.ID(template.TemplateId).Cols("name", "type", "category_id", "account_id", "scheduled_frequency_type", "scheduled_frequency", "scheduled_start_time", "scheduled_end_time", "scheduled_at", "scheduled_timezone_name", "scheduled_timezone_utc_offset", "scheduled_posted_until_time", "scheduled_total_count", "tag_ids", "amount", "related_account_id", "related_account_amount", "hide_amount", "comment", "updated_unix_time").Where("uid=? AND deleted=?", template.Uid, false).Update(template)

		if err != nil {
			return err
		} else if updatedRows < 1 {
			return errs.ErrTransactionTemplateNotFound
		}

		return s.saveScheduledTransactionRecords(c, sess, records)
	})
}

// CreateScheduledTransactions adds every planned transaction of every active schedule that is due and has not been handled yet.
// Unlike the original job, which only looked at the current 15 minutes, it also adds the dates missed while the server was down.
func (s *TransactionService) CreateScheduledTransactions(c core.Context, currentUnixTime int64, interval time.Duration) error {
	var allTemplates []*models.TransactionTemplate

	for i := 0; i < s.UserDataDBCount(); i++ {
		var templates []*models.TransactionTemplate
		err := s.UserDataDBByIndex(i).NewSession(c).Where("deleted=?"+
			" AND template_type=?"+
			" AND (scheduled_frequency_type=? OR scheduled_frequency_type=? OR scheduled_frequency_type=? OR scheduled_frequency_type=? OR scheduled_frequency_type=?)"+
			" AND (scheduled_start_time IS NULL OR scheduled_start_time<=?)"+
			" AND (scheduled_posted_until_time IS NULL OR scheduled_posted_until_time<?)"+
			" AND (scheduled_end_time IS NULL OR scheduled_posted_until_time IS NULL OR scheduled_end_time>scheduled_posted_until_time)",
			false,
			models.TRANSACTION_TEMPLATE_TYPE_SCHEDULE,
			models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_WEEKLY, models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_MONTHLY, models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_DAILY, models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_YEARLY, models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_EVERY_N_DAYS,
			currentUnixTime,
			currentUnixTime).Find(&templates)

		if err != nil {
			return err
		}

		allTemplates = append(allTemplates, templates...)
	}

	successCount := 0
	failedCount := 0

	for i := 0; i < len(allTemplates); i++ {
		added, err := s.postDueTransactionsOfScheduledTemplate(c, allTemplates[i], currentUnixTime)
		successCount += added

		if err != nil {
			failedCount++
			log.Errorf(c, "[transaction_schedules.CreateScheduledTransactions] transaction template \"id:%d\" failed to create new transaction, because %s", allTemplates[i].TemplateId, err.Error())
		}
	}

	if successCount > 0 || failedCount > 0 {
		log.Infof(c, "[transaction_schedules.CreateScheduledTransactions] %d transactions has been created successfully and %d templates failed to create transactions", successCount, failedCount)
	}

	return nil
}

// postDueTransactionsOfScheduledTemplate adds the due transactions of one schedule, oldest first, and returns how many were added.
// Each transaction is saved together with the new "posted until" time, so a transaction is never added twice.
// A transaction that cannot be added stops the schedule until the next run.
func (s *TransactionService) postDueTransactionsOfScheduledTemplate(c core.Context, template *models.TransactionTemplate, currentUnixTime int64) (int, error) {
	userDataDb := s.UserDataDB(template.Uid)

	// a schedule saved before "posted until" existed (and not filled in by the database update) starts from now
	if template.ScheduledPostedUntilTime == nil {
		updateModel := &models.TransactionTemplate{
			ScheduledPostedUntilTime: &currentUnixTime,
		}

		_, err := userDataDb.NewSession(c).ID(template.TemplateId).Cols("scheduled_posted_until_time").Where("uid=? AND deleted=? AND scheduled_posted_until_time IS NULL", template.Uid, false).Update(updateModel)
		return 0, err
	}

	postedUntil := *template.ScheduledPostedUntilTime
	occurrences := template.GetScheduledOccurrences(postedUntil+1, currentUnixTime+1, false)

	if len(occurrences) > models.SCHEDULED_TRANSACTION_MAX_CATCH_UP_PER_RUN {
		occurrences = occurrences[:models.SCHEDULED_TRANSACTION_MAX_CATCH_UP_PER_RUN]
	}

	added := 0

	for _, occurrence := range occurrences {
		records, err := s.buildScheduledTransactionRecords(c, template, []models.ScheduledTransactionOccurrence{occurrence})

		if err != nil {
			return added, err
		}

		newPostedUntil := occurrence.UnixTime
		updateModel := &models.TransactionTemplate{
			ScheduledPostedUntilTime: &newPostedUntil,
		}

		err = userDataDb.DoTransaction(c, func(sess datastore.DatabaseSession) error {
			// only add the transaction if nobody else (another run, or the user saving the schedule) has moved "posted until" in the meantime
			updatedRows, err := sess.ID(template.TemplateId).Cols("scheduled_posted_until_time").Where("uid=? AND deleted=? AND scheduled_posted_until_time=?", template.Uid, false, postedUntil).Update(updateModel)

			if err != nil {
				return err
			} else if updatedRows < 1 {
				return errs.ErrTransactionTemplateNotFound
			}

			return s.saveScheduledTransactionRecords(c, sess, records)
		})

		if err == errs.ErrTransactionTemplateNotFound {
			return added, nil
		} else if err != nil {
			return added, err
		}

		postedUntil = newPostedUntil
		added++
		log.Infof(c, "[transaction_schedules.postDueTransactionsOfScheduledTemplate] transaction template \"id:%d\" has created a new transaction \"id:%d\" for %d", template.TemplateId, records[0].transaction.TransactionId, occurrence.UnixTime)
	}

	return added, nil
}

// buildScheduledTransactionRecords makes the transactions of a schedule for the given dates, using the same rules as the scheduled job
func (s *TransactionService) buildScheduledTransactionRecords(c core.Context, template *models.TransactionTemplate, occurrences []models.ScheduledTransactionOccurrence) ([]*scheduledTransactionRecords, error) {
	records := make([]*scheduledTransactionRecords, 0, len(occurrences))
	now := time.Now().Unix()

	for _, occurrence := range occurrences {
		transaction, tagIds := s.createTransactionByScheduledTransactionTemplate(c, template, time.Unix(occurrence.DayFirstUnixTimeInUTC, 0).UTC(), occurrence.DayFirstUnixTimeInUTC)

		if transaction == nil || utils.GetUnixTimeFromTransactionTime(transaction.TransactionTime) != occurrence.UnixTime {
			return nil, errs.ErrScheduledTransactionPastTimeInvalid
		}

		err := s.isAccountIdValid(transaction)

		if err != nil {
			return nil, err
		}

		needTransactionUuidCount := 1

		if transaction.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
			needTransactionUuidCount = 2
		}

		transactionUuids := s.GenerateUuids(uuid.UUID_TYPE_TRANSACTION, uint16(needTransactionUuidCount))

		if len(transactionUuids) < needTransactionUuidCount {
			return nil, errs.ErrSystemIsBusy
		}

		transaction.TransactionId = transactionUuids[0]

		if transaction.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
			transaction.RelatedId = transactionUuids[1]
		}

		transaction.CreatedUnixTime = now
		transaction.UpdatedUnixTime = now

		tagIds = utils.ToUniqueInt64Slice(tagIds)
		tagIndexUuids := s.GenerateUuids(uuid.UUID_TYPE_TAG_INDEX, uint16(len(tagIds)))

		if len(tagIndexUuids) < len(tagIds) {
			return nil, errs.ErrSystemIsBusy
		}

		tagIndexes := make([]*models.TransactionTagIndex, len(tagIds))

		for i := 0; i < len(tagIds); i++ {
			tagIndexes[i] = &models.TransactionTagIndex{
				TagIndexId:      tagIndexUuids[i],
				Uid:             transaction.Uid,
				Deleted:         false,
				TagId:           tagIds[i],
				TransactionId:   transaction.TransactionId,
				CreatedUnixTime: now,
				UpdatedUnixTime: now,
			}
		}

		records = append(records, &scheduledTransactionRecords{
			transaction: transaction,
			tagIndexes:  tagIndexes,
			tagIds:      tagIds,
		})
	}

	return records, nil
}

func (s *TransactionService) saveScheduledTransactionRecords(c core.Context, sess datastore.DatabaseSession, records []*scheduledTransactionRecords) error {
	for _, record := range records {
		err := s.doCreateTransaction(c, s.UserDataDB(record.transaction.Uid), sess, record.transaction, record.tagIndexes, record.tagIds, nil, nil)

		if err != nil {
			return err
		}
	}

	return nil
}
