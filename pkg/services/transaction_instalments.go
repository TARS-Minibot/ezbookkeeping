package services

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

// CreateInstalmentTransactions saves all payments of an instalment plan and the plan itself.
// Either everything is saved or nothing is. The pictures are attached to the first payment.
func (s *TransactionService) CreateInstalmentTransactions(c core.Context, uid int64, transactions []*models.Transaction, tagIds []int64, pictureIds []int64, plan *models.TransactionInstalmentPlan) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	if plan == nil {
		return errs.ErrOperationFailed
	}

	if plan.InstalmentCount < models.TRANSACTION_INSTALMENT_MIN_COUNT || plan.InstalmentCount > models.TRANSACTION_INSTALMENT_MAX_COUNT {
		return errs.ErrTransactionInstalmentCountInvalid
	}

	// all payments are added now, unless the plan adds them on their due dates (then at least the first one is added now)
	if len(transactions) < 1 || len(transactions) > int(plan.InstalmentCount) || (!plan.IsPostingOnDueDate() && len(transactions) != int(plan.InstalmentCount)) {
		return errs.ErrTransactionInstalmentCountInvalid
	}

	now := time.Now().Unix()

	for i := 0; i < len(transactions); i++ {
		transaction := transactions[i]

		if transaction.Uid != uid {
			return errs.ErrUserIdInvalid
		}

		if transaction.Type != models.TRANSACTION_DB_TYPE_EXPENSE {
			return errs.ErrTransactionInstalmentOnlyForExpense
		}

		err := s.isAccountIdValid(transaction)

		if err != nil {
			return err
		}

		transaction.TransactionTime = utils.GetMinTransactionTimeFromUnixTime(utils.GetUnixTimeFromTransactionTime(transaction.TransactionTime))
		transaction.CreatedUnixTime = now
		transaction.UpdatedUnixTime = now
	}

	transactionUuids := s.GenerateUuids(uuid.UUID_TYPE_TRANSACTION, uint16(len(transactions)))

	if len(transactionUuids) < len(transactions) {
		return errs.ErrSystemIsBusy
	}

	tagIds = utils.ToUniqueInt64Slice(tagIds)
	needTagIndexUuidCount := uint16(len(tagIds) * len(transactions))
	tagIndexUuids := s.GenerateUuids(uuid.UUID_TYPE_TAG_INDEX, needTagIndexUuidCount)

	if len(tagIndexUuids) < int(needTagIndexUuidCount) {
		return errs.ErrSystemIsBusy
	}

	allTransactionTagIndexes := make([][]*models.TransactionTagIndex, len(transactions))
	instalmentIndexes := make([]*models.TransactionInstalmentIndex, len(transactions))
	tagIndexUuidIndex := 0

	for i := 0; i < len(transactions); i++ {
		transaction := transactions[i]
		transaction.TransactionId = transactionUuids[i]

		transactionTagIndexes := make([]*models.TransactionTagIndex, len(tagIds))

		for j := 0; j < len(tagIds); j++ {
			transactionTagIndexes[j] = &models.TransactionTagIndex{
				TagIndexId:      tagIndexUuids[tagIndexUuidIndex],
				Uid:             uid,
				Deleted:         false,
				TagId:           tagIds[j],
				TransactionId:   transaction.TransactionId,
				CreatedUnixTime: now,
				UpdatedUnixTime: now,
			}

			tagIndexUuidIndex++
		}

		allTransactionTagIndexes[i] = transactionTagIndexes
		instalmentIndexes[i] = &models.TransactionInstalmentIndex{
			TransactionId:    transaction.TransactionId,
			Uid:              uid,
			Deleted:          false,
			InstalmentNumber: int32(i + 1),
			CreatedUnixTime:  now,
			UpdatedUnixTime:  now,
		}
	}

	plan.PlanId = transactions[0].TransactionId
	plan.Uid = uid
	plan.Deleted = false
	plan.PostedCount = int32(len(transactions))
	plan.SettledTransactionId = 0
	plan.CreatedUnixTime = now
	plan.UpdatedUnixTime = now

	for i := 0; i < len(instalmentIndexes); i++ {
		instalmentIndexes[i].PlanId = plan.PlanId
	}

	pictureUpdateModel := &models.TransactionPictureInfo{
		TransactionId:   transactions[0].TransactionId,
		UpdatedUnixTime: now,
	}

	userDataDb := s.UserDataDB(uid)

	return userDataDb.DoTransaction(c, func(sess datastore.DatabaseSession) error {
		for i := 0; i < len(transactions); i++ {
			var transactionPictureIds []int64
			var transactionPictureUpdateModel *models.TransactionPictureInfo

			if i == 0 {
				transactionPictureIds = pictureIds
				transactionPictureUpdateModel = pictureUpdateModel
			}

			err := s.doCreateTransaction(c, userDataDb, sess, transactions[i], allTransactionTagIndexes[i], tagIds, transactionPictureIds, transactionPictureUpdateModel)

			if err != nil {
				return err
			}
		}

		_, err := sess.Insert(plan)

		if err != nil {
			return err
		}

		for i := 0; i < len(instalmentIndexes); i++ {
			_, err = sess.Insert(instalmentIndexes[i])

			if err != nil {
				return err
			}
		}

		return nil
	})
}

// GetInstalmentPlanByTransactionId returns the instalment plan the transaction belongs to, or nil if it does not belong to any plan
func (s *TransactionService) GetInstalmentPlanByTransactionId(c core.Context, uid int64, transactionId int64) (*models.TransactionInstalmentPlan, []*models.TransactionInstalmentIndex, error) {
	if uid <= 0 {
		return nil, nil, errs.ErrUserIdInvalid
	}

	if transactionId <= 0 {
		return nil, nil, errs.ErrTransactionIdInvalid
	}

	instalmentIndex := &models.TransactionInstalmentIndex{}
	has, err := s.UserDataDB(uid).NewSession(c).ID(transactionId).Where("uid=? AND deleted=?", uid, false).Get(instalmentIndex)

	if err != nil {
		return nil, nil, err
	} else if !has {
		return nil, nil, nil
	}

	return s.GetInstalmentPlanById(c, uid, instalmentIndex.PlanId)
}

// GetInstalmentPlanById returns the instalment plan and the links to all its transactions (ordered by instalment number)
func (s *TransactionService) GetInstalmentPlanById(c core.Context, uid int64, planId int64) (*models.TransactionInstalmentPlan, []*models.TransactionInstalmentIndex, error) {
	if uid <= 0 {
		return nil, nil, errs.ErrUserIdInvalid
	}

	if planId <= 0 {
		return nil, nil, errs.ErrTransactionInstalmentPlanIdInvalid
	}

	plan := &models.TransactionInstalmentPlan{}
	has, err := s.UserDataDB(uid).NewSession(c).ID(planId).Where("uid=? AND deleted=?", uid, false).Get(plan)

	if err != nil {
		return nil, nil, err
	} else if !has {
		return nil, nil, errs.ErrTransactionInstalmentPlanNotFound
	}

	var instalmentIndexes []*models.TransactionInstalmentIndex
	err = s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=? AND plan_id=?", uid, false, planId).OrderBy("instalment_number asc").Find(&instalmentIndexes)

	if err != nil {
		return nil, nil, err
	}

	return plan, instalmentIndexes, nil
}

// CreateInstalmentSettlementTransaction saves the transaction that settles the rest of an instalment plan in full and marks the plan as settled
func (s *TransactionService) CreateInstalmentSettlementTransaction(c core.Context, uid int64, planId int64, transaction *models.Transaction, tagIds []int64) error {
	if uid <= 0 || transaction.Uid != uid {
		return errs.ErrUserIdInvalid
	}

	if transaction.Type != models.TRANSACTION_DB_TYPE_EXPENSE {
		return errs.ErrTransactionInstalmentOnlyForExpense
	}

	err := s.isAccountIdValid(transaction)

	if err != nil {
		return err
	}

	now := time.Now().Unix()

	transactionUuids := s.GenerateUuids(uuid.UUID_TYPE_TRANSACTION, 1)

	if len(transactionUuids) < 1 {
		return errs.ErrSystemIsBusy
	}

	tagIds = utils.ToUniqueInt64Slice(tagIds)
	tagIndexUuids := s.GenerateUuids(uuid.UUID_TYPE_TAG_INDEX, uint16(len(tagIds)))

	if len(tagIndexUuids) < len(tagIds) {
		return errs.ErrSystemIsBusy
	}

	transaction.TransactionId = transactionUuids[0]
	transaction.TransactionTime = utils.GetMinTransactionTimeFromUnixTime(utils.GetUnixTimeFromTransactionTime(transaction.TransactionTime))
	transaction.CreatedUnixTime = now
	transaction.UpdatedUnixTime = now

	transactionTagIndexes := make([]*models.TransactionTagIndex, len(tagIds))

	for i := 0; i < len(tagIds); i++ {
		transactionTagIndexes[i] = &models.TransactionTagIndex{
			TagIndexId:      tagIndexUuids[i],
			Uid:             uid,
			Deleted:         false,
			TagId:           tagIds[i],
			TransactionId:   transaction.TransactionId,
			CreatedUnixTime: now,
			UpdatedUnixTime: now,
		}
	}

	instalmentIndex := &models.TransactionInstalmentIndex{
		TransactionId:    transaction.TransactionId,
		Uid:              uid,
		Deleted:          false,
		PlanId:           planId,
		InstalmentNumber: models.TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER,
		CreatedUnixTime:  now,
		UpdatedUnixTime:  now,
	}

	planUpdateModel := &models.TransactionInstalmentPlan{
		SettledTransactionId: transaction.TransactionId,
		UpdatedUnixTime:      now,
	}

	userDataDb := s.UserDataDB(uid)

	return userDataDb.DoTransaction(c, func(sess datastore.DatabaseSession) error {
		updatedRows, err := sess.ID(planId).Cols("settled_transaction_id", "updated_unix_time").Where("uid=? AND deleted=? AND settled_transaction_id=?", uid, false, 0).Update(planUpdateModel)

		if err != nil {
			return err
		} else if updatedRows < 1 {
			return errs.ErrTransactionInstalmentPlanAlreadySettled
		}

		err = s.doCreateTransaction(c, userDataDb, sess, transaction, transactionTagIndexes, tagIds, nil, nil)

		if err != nil {
			return err
		}

		_, err = sess.Insert(instalmentIndex)

		return err
	})
}

// DeleteInstalmentPlan marks an instalment plan and its links as deleted (the transactions themselves are deleted separately)
func (s *TransactionService) DeleteInstalmentPlan(c core.Context, uid int64, planId int64) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	if planId <= 0 {
		return errs.ErrTransactionInstalmentPlanIdInvalid
	}

	now := time.Now().Unix()

	planUpdateModel := &models.TransactionInstalmentPlan{
		Deleted:         true,
		DeletedUnixTime: now,
	}

	indexUpdateModel := &models.TransactionInstalmentIndex{
		Deleted:         true,
		DeletedUnixTime: now,
	}

	return s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		deletedRows, err := sess.ID(planId).Cols("deleted", "deleted_unix_time").Where("uid=? AND deleted=?", uid, false).Update(planUpdateModel)

		if err != nil {
			return err
		} else if deletedRows < 1 {
			return errs.ErrTransactionInstalmentPlanNotFound
		}

		_, err = sess.Cols("deleted", "deleted_unix_time").Where("uid=? AND deleted=? AND plan_id=?", uid, false, planId).Update(indexUpdateModel)

		return err
	})
}


// GetAllInstalmentPlans returns all instalment plans of the user and the links to all their transactions (grouped by plan id)
func (s *TransactionService) GetAllInstalmentPlans(c core.Context, uid int64) ([]*models.TransactionInstalmentPlan, map[int64][]*models.TransactionInstalmentIndex, error) {
	if uid <= 0 {
		return nil, nil, errs.ErrUserIdInvalid
	}

	var plans []*models.TransactionInstalmentPlan
	err := s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=?", uid, false).OrderBy("first_unix_time desc, plan_id desc").Find(&plans)

	if err != nil {
		return nil, nil, err
	}

	var instalmentIndexes []*models.TransactionInstalmentIndex
	err = s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=?", uid, false).OrderBy("plan_id asc, instalment_number asc").Find(&instalmentIndexes)

	if err != nil {
		return nil, nil, err
	}

	instalmentIndexesByPlanId := make(map[int64][]*models.TransactionInstalmentIndex, len(plans))

	for i := 0; i < len(instalmentIndexes); i++ {
		instalmentIndex := instalmentIndexes[i]
		instalmentIndexesByPlanId[instalmentIndex.PlanId] = append(instalmentIndexesByPlanId[instalmentIndex.PlanId], instalmentIndex)
	}

	return plans, instalmentIndexesByPlanId, nil
}

// PostDueInstalmentPayments adds the due payments of every instalment plan (of all users) that adds its payments on their due dates
func (s *TransactionService) PostDueInstalmentPayments(c core.Context, currentUnixTime int64) error {
	var allPlans []*models.TransactionInstalmentPlan

	for i := 0; i < s.UserDataDBCount(); i++ {
		var plans []*models.TransactionInstalmentPlan
		err := s.UserDataDBByIndex(i).NewSession(c).Where("deleted=? AND posting_mode=? AND settled_transaction_id=? AND posted_count<instalment_count",
			false, models.TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE, 0).Find(&plans)

		if err != nil {
			return err
		}

		allPlans = append(allPlans, plans...)
	}

	postedCount := 0

	for i := 0; i < len(allPlans); i++ {
		postedCount += s.postDuePaymentsOfInstalmentPlan(c, allPlans[i], currentUnixTime)
	}

	if postedCount > 0 {
		log.Infof(c, "[transaction_instalments.PostDueInstalmentPayments] %d instalment payments have been added", postedCount)
	}

	return nil
}

// PostDueInstalmentPaymentsOfUser adds the due payments of every instalment plan of the user, so that pages show up-to-date data
// even if the scheduled job has not run yet
func (s *TransactionService) PostDueInstalmentPaymentsOfUser(c core.Context, uid int64, currentUnixTime int64) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	var plans []*models.TransactionInstalmentPlan
	err := s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=? AND posting_mode=? AND settled_transaction_id=? AND posted_count<instalment_count",
		uid, false, models.TRANSACTION_INSTALMENT_POSTING_MODE_ON_DUE_DATE, 0).Find(&plans)

	if err != nil {
		return err
	}

	for i := 0; i < len(plans); i++ {
		s.postDuePaymentsOfInstalmentPlan(c, plans[i], currentUnixTime)
	}

	return nil
}

// postDuePaymentsOfInstalmentPlan adds the payments of the plan whose due time has come, one by one, and returns how many were added.
// A payment that cannot be added (e.g. its account is hidden now) stops the plan until the next run, and the error is logged.
func (s *TransactionService) postDuePaymentsOfInstalmentPlan(c core.Context, plan *models.TransactionInstalmentPlan, currentUnixTime int64) int {
	postedCount := 0

	for plan.HasPaymentsWaitingToBePosted() {
		number := plan.PostedCount + 1
		dueUnixTime := plan.GetPaymentUnixTime(number)

		if dueUnixTime > currentUnixTime {
			break
		}

		err := s.postInstalmentPayment(c, plan, number, dueUnixTime)

		if err != nil {
			if err != errs.ErrTransactionInstalmentPlanAlreadySettled {
				log.Errorf(c, "[transaction_instalments.postDuePaymentsOfInstalmentPlan] failed to add payment %d of instalment plan \"id:%d\" for user \"uid:%d\", because %s", number, plan.PlanId, plan.Uid, err.Error())
			}

			break
		}

		plan.PostedCount = number
		postedCount++
	}

	return postedCount
}

// postInstalmentPayment adds one payment of the plan as a transaction.
// It copies the account, category and tags of the latest payment that still exists (so changes the user made carry on), or of the plan itself.
func (s *TransactionService) postInstalmentPayment(c core.Context, plan *models.TransactionInstalmentPlan, number int32, dueUnixTime int64) error {
	uid := plan.Uid
	userDataDb := s.UserDataDB(uid)

	accountId := plan.AccountId
	categoryId := plan.CategoryId
	hideAmount := plan.HideAmount
	tagIds := plan.GetTagIdList()

	latestIndex := &models.TransactionInstalmentIndex{}
	has, err := userDataDb.NewSession(c).Where("uid=? AND deleted=? AND plan_id=? AND instalment_number>?", uid, false, plan.PlanId, models.TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER).OrderBy("instalment_number desc").Limit(1).Get(latestIndex)

	if err != nil {
		return err
	}

	if has {
		latestTransaction := &models.Transaction{}
		has, err = userDataDb.NewSession(c).ID(latestIndex.TransactionId).Where("uid=? AND deleted=?", uid, false).Get(latestTransaction)

		if err != nil {
			return err
		}

		if has {
			accountId = latestTransaction.AccountId
			categoryId = latestTransaction.CategoryId
			hideAmount = latestTransaction.HideAmount

			var tagIndexes []*models.TransactionTagIndex
			err = userDataDb.NewSession(c).Where("uid=? AND deleted=? AND transaction_id=?", uid, false, latestTransaction.TransactionId).Find(&tagIndexes)

			if err != nil {
				return err
			}

			tagIds = make([]int64, 0, len(tagIndexes))

			for i := 0; i < len(tagIndexes); i++ {
				tagIds = append(tagIds, tagIndexes[i].TagId)
			}
		}
	}

	if accountId == 0 || categoryId == 0 {
		return errs.ErrTransactionInstalmentPlanNotFound
	}

	now := time.Now().Unix()

	transaction := &models.Transaction{
		Uid:               uid,
		Type:              models.TRANSACTION_DB_TYPE_EXPENSE,
		CategoryId:        categoryId,
		AccountId:         accountId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(dueUnixTime),
		TimezoneUtcOffset: plan.UtcOffset,
		Amount:            plan.GetPaymentAmount(number),
		HideAmount:        hideAmount,
		Comment:           models.GetTransactionInstalmentComment(plan.Comment, number, plan.InstalmentCount),
		CreatedIp:         "127.0.0.1",
		CreatedUnixTime:   now,
		UpdatedUnixTime:   now,
	}

	transactionUuids := s.GenerateUuids(uuid.UUID_TYPE_TRANSACTION, 1)

	if len(transactionUuids) < 1 {
		return errs.ErrSystemIsBusy
	}

	transaction.TransactionId = transactionUuids[0]

	tagIds = utils.ToUniqueInt64Slice(tagIds)
	tagIndexUuids := s.GenerateUuids(uuid.UUID_TYPE_TAG_INDEX, uint16(len(tagIds)))

	if len(tagIndexUuids) < len(tagIds) {
		return errs.ErrSystemIsBusy
	}

	transactionTagIndexes := make([]*models.TransactionTagIndex, len(tagIds))

	for i := 0; i < len(tagIds); i++ {
		transactionTagIndexes[i] = &models.TransactionTagIndex{
			TagIndexId:      tagIndexUuids[i],
			Uid:             uid,
			Deleted:         false,
			TagId:           tagIds[i],
			TransactionId:   transaction.TransactionId,
			CreatedUnixTime: now,
			UpdatedUnixTime: now,
		}
	}

	instalmentIndex := &models.TransactionInstalmentIndex{
		TransactionId:    transaction.TransactionId,
		Uid:              uid,
		Deleted:          false,
		PlanId:           plan.PlanId,
		InstalmentNumber: number,
		CreatedUnixTime:  now,
		UpdatedUnixTime:  now,
	}

	planUpdateModel := &models.TransactionInstalmentPlan{
		PostedCount:     number,
		UpdatedUnixTime: now,
	}

	return userDataDb.DoTransaction(c, func(sess datastore.DatabaseSession) error {
		// only add the payment if nobody else has added it, and the plan has not been settled or deleted in the meantime
		updatedRows, err := sess.ID(plan.PlanId).Cols("posted_count", "updated_unix_time").Where("uid=? AND deleted=? AND settled_transaction_id=? AND posted_count=?", uid, false, 0, number-1).Update(planUpdateModel)

		if err != nil {
			return err
		} else if updatedRows < 1 {
			return errs.ErrTransactionInstalmentPlanAlreadySettled
		}

		err = s.doCreateTransaction(c, userDataDb, sess, transaction, transactionTagIndexes, tagIds, nil, nil)

		if err != nil {
			return err
		}

		_, err = sess.Insert(instalmentIndex)

		return err
	})
}
