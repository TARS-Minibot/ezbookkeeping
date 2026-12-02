package api

import (
	"sort"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/duplicatechecker"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// TransactionInstalmentCreateHandler saves a new expense split into instalment payments for current user
func (a *TransactionsApi) TransactionInstalmentCreateHandler(c *core.WebContext) (any, *errs.Error) {
	var instalmentCreateReq models.TransactionInstalmentCreateRequest
	err := c.ShouldBindJSON(&instalmentCreateReq)

	if err != nil {
		log.Warnf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	transactionCreateReq := instalmentCreateReq.Transaction

	if transactionCreateReq == nil {
		return nil, errs.ErrIncompleteOrIncorrectSubmission
	}

	clientTimezone, err := c.GetClientTimezone()

	if err != nil {
		log.Warnf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] cannot get client timezone, because %s", err.Error())
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	if transactionCreateReq.Type != models.TRANSACTION_TYPE_EXPENSE {
		return nil, errs.ErrTransactionInstalmentOnlyForExpense
	}

	if instalmentCreateReq.InstalmentCount < models.TRANSACTION_INSTALMENT_MIN_COUNT || instalmentCreateReq.InstalmentCount > models.TRANSACTION_INSTALMENT_MAX_COUNT {
		return nil, errs.ErrTransactionInstalmentCountInvalid
	}

	if !instalmentCreateReq.FrequencyType.IsValid() {
		return nil, errs.ErrTransactionInstalmentFrequencyInvalid
	}

	if transactionCreateReq.SourceAmount < int64(instalmentCreateReq.InstalmentCount) {
		return nil, errs.ErrTransactionInstalmentAmountTooSmall
	}

	if transactionCreateReq.DestinationAccountId != 0 {
		return nil, errs.ErrTransactionDestinationAccountCannotBeSet
	}

	if transactionCreateReq.DestinationAmount != 0 {
		return nil, errs.ErrTransactionDestinationAmountCannotBeSet
	}

	tagIds, err := utils.StringArrayToInt64Array(transactionCreateReq.TagIds)

	if err != nil {
		log.Warnf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] parse tag ids failed, because %s", err.Error())
		return nil, errs.ErrTransactionTagIdInvalid
	}

	if len(tagIds) > models.MaximumTagsCountOfTransaction {
		return nil, errs.ErrTransactionHasTooManyTags
	}

	pictureIds, err := utils.StringArrayToInt64Array(transactionCreateReq.PictureIds)

	if err != nil {
		log.Warnf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] parse picture ids failed, because %s", err.Error())
		return nil, errs.ErrTransactionPictureIdInvalid
	}

	if len(pictureIds) > models.MaximumPicturesCountOfTransaction {
		return nil, errs.ErrTransactionHasTooManyPictures
	}

	uid := c.GetCurrentUid()
	user, err := a.users.GetUserById(c, uid)

	if err != nil {
		if !errs.IsCustomError(err) {
			log.Errorf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] failed to get user, because %s", err.Error())
		}

		return nil, errs.ErrUserNotFound
	}

	if a.CurrentConfig().EnableDuplicateSubmissionsCheck && transactionCreateReq.ClientSessionId != "" {
		found, remark := a.GetSubmissionRemark(duplicatechecker.DUPLICATE_CHECKER_TYPE_NEW_TRANSACTION, uid, transactionCreateReq.ClientSessionId)

		if found {
			log.Infof(c, "[transaction_instalments.TransactionInstalmentCreateHandler] another instalment plan \"id:%s\" has been created for user \"uid:%d\"", remark, uid)
			transactionId, err := utils.StringToInt64(remark)

			if err == nil {
				transaction, err := a.transactions.GetTransactionByTransactionId(c, uid, transactionId)

				if err != nil {
					log.Errorf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] failed to get existed transaction \"id:%d\" for user \"uid:%d\", because %s", transactionId, uid, err.Error())
					return nil, errs.Or(err, errs.ErrOperationFailed)
				}

				return transaction.ToTransactionInfoResponse(tagIds, true), nil
			}
		}
	}

	firstTransaction := a.createNewTransactionModel(uid, transactionCreateReq, c.ClientIP())
	amounts := models.GetTransactionInstalmentAmounts(transactionCreateReq.SourceAmount, instalmentCreateReq.InstalmentCount)
	transactions := make([]*models.Transaction, instalmentCreateReq.InstalmentCount)

	for i := int32(0); i < instalmentCreateReq.InstalmentCount; i++ {
		transaction := *firstTransaction
		transaction.Amount = amounts[i]
		transaction.TransactionTime = utils.GetMinTransactionTimeFromUnixTime(models.GetTransactionInstalmentUnixTime(transactionCreateReq.Time, transactionCreateReq.UtcOffset, instalmentCreateReq.FrequencyType, i))
		transaction.Comment = models.GetTransactionInstalmentComment(transactionCreateReq.Comment, i+1, instalmentCreateReq.InstalmentCount)
		transactions[i] = &transaction
	}

	allUsedAccounts, err := a.getTransactionUsedAccounts(c, uid, transactions)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] failed to get transaction used accounts for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	postingMode := instalmentCreateReq.PostingMode

	if !postingMode.IsValid() {
		account := allUsedAccounts[firstTransaction.AccountId]

		if account == nil {
			return nil, errs.ErrAccountNotFound
		}

		postingMode = models.GetDefaultTransactionInstalmentPostingMode(account.Category)
	}

	for i := 0; i < len(transactions); i++ {
		transaction := transactions[i]

		if !user.CanEditTransactionByTransactionTime(transaction.TransactionTime, clientTimezone, allUsedAccounts[transaction.AccountId], allUsedAccounts[transaction.RelatedAccountId]) {
			return nil, errs.ErrCannotCreateTransactionWithThisTransactionTime
		}
	}

	if len(pictureIds) > 0 {
		pictureInfos, err := a.transactionPictures.GetNewPictureInfosByPictureIds(c, uid, pictureIds)

		if err != nil {
			log.Errorf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] failed to get transactions pictures for user \"uid:%d\", because %s", uid, err.Error())
			return nil, errs.Or(err, errs.ErrOperationFailed)
		}

		notExistsPictureIds := utils.Int64SliceMinus(pictureIds, a.transactionPictures.GetTransactionPictureIds(pictureInfos))

		if len(notExistsPictureIds) > 0 {
			log.Errorf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] some pictures \"ids:%s\" does not exists for user \"uid:%d\"", strings.Join(utils.Int64ArrayToStringArray(notExistsPictureIds), ","), uid)
			return nil, errs.ErrTransactionPictureNotFound
		}
	}

	plan := &models.TransactionInstalmentPlan{
		TotalAmount:     transactionCreateReq.SourceAmount,
		InstalmentCount: instalmentCreateReq.InstalmentCount,
		FrequencyType:   instalmentCreateReq.FrequencyType,
		Comment:         transactionCreateReq.Comment,
		PostingMode:     postingMode,
		AccountId:       firstTransaction.AccountId,
		CategoryId:      firstTransaction.CategoryId,
		HideAmount:      firstTransaction.HideAmount,
		FirstUnixTime:   transactionCreateReq.Time,
		UtcOffset:       transactionCreateReq.UtcOffset,
	}

	plan.SetTagIdList(utils.ToUniqueInt64Slice(tagIds))

	transactionsToAddNow := transactions

	// for plans that add payments on their due dates, only the first payment and any payment already due are added now
	if plan.IsPostingOnDueDate() {
		now := time.Now().Unix()
		dueCount := 1

		for dueCount < len(transactions) && utils.GetUnixTimeFromTransactionTime(transactions[dueCount].TransactionTime) <= now {
			dueCount++
		}

		transactionsToAddNow = transactions[:dueCount]
	}

	err = a.transactions.CreateInstalmentTransactions(c, uid, transactionsToAddNow, tagIds, pictureIds, plan)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentCreateHandler] failed to create instalment plan for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[transaction_instalments.TransactionInstalmentCreateHandler] user \"uid:%d\" has created a new instalment plan \"id:%d\" with %d payments (%d added now) successfully", uid, plan.PlanId, len(transactions), len(transactionsToAddNow))

	a.SetSubmissionRemarkIfEnable(duplicatechecker.DUPLICATE_CHECKER_TYPE_NEW_TRANSACTION, uid, transactionCreateReq.ClientSessionId, utils.Int64ToString(transactions[0].TransactionId))

	return transactions[0].ToTransactionInfoResponse(tagIds, true), nil
}

// TransactionInstalmentGetHandler returns the instalment plan the transaction belongs to for current user
func (a *TransactionsApi) TransactionInstalmentGetHandler(c *core.WebContext) (any, *errs.Error) {
	var instalmentGetReq models.TransactionInstalmentGetRequest
	err := c.ShouldBindQuery(&instalmentGetReq)

	if err != nil {
		log.Warnf(c, "[transaction_instalments.TransactionInstalmentGetHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	a.postDueInstalmentPaymentsOfUser(c, uid)

	plan, instalmentIndexes, err := a.transactions.GetInstalmentPlanByTransactionId(c, uid, instalmentGetReq.TransactionId)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentGetHandler] failed to get instalment plan of transaction \"id:%d\" for user \"uid:%d\", because %s", instalmentGetReq.TransactionId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	if plan == nil {
		return &models.TransactionInstalmentPlanInfoResponse{Exists: false}, nil
	}

	payments, err := a.getInstalmentPlanTransactions(c, uid, instalmentIndexes)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentGetHandler] failed to get transactions of instalment plan \"id:%d\" for user \"uid:%d\", because %s", plan.PlanId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	return getInstalmentPlanInfoResponse(plan, payments, instalmentGetReq.TransactionId), nil
}

// TransactionInstalmentListHandler returns all instalment plans with their payments for current user
func (a *TransactionsApi) TransactionInstalmentListHandler(c *core.WebContext) (any, *errs.Error) {
	uid := c.GetCurrentUid()
	a.postDueInstalmentPaymentsOfUser(c, uid)

	plans, instalmentIndexesByPlanId, err := a.transactions.GetAllInstalmentPlans(c, uid)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentListHandler] failed to get instalment plans for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	var allInstalmentIndexes []*models.TransactionInstalmentIndex

	for i := 0; i < len(plans); i++ {
		allInstalmentIndexes = append(allInstalmentIndexes, instalmentIndexesByPlanId[plans[i].PlanId]...)
	}

	allPayments, err := a.getInstalmentPlanTransactions(c, uid, allInstalmentIndexes)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentListHandler] failed to get transactions of instalment plans for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	paymentsByPlanId := make(map[int64][]*instalmentPlanTransaction, len(plans))

	for i := 0; i < len(allPayments); i++ {
		payment := allPayments[i]
		paymentsByPlanId[payment.planId] = append(paymentsByPlanId[payment.planId], payment)
	}

	result := make([]*models.TransactionInstalmentPlanInfoResponse, len(plans))

	for i := 0; i < len(plans); i++ {
		result[i] = getInstalmentPlanInfoResponse(plans[i], paymentsByPlanId[plans[i].PlanId], 0)
	}

	return result, nil
}

// TransactionInstalmentSettleHandler settles the rest of an instalment plan in full for current user:
// it removes every payment after the settlement time and adds one expense for the settlement amount
func (a *TransactionsApi) TransactionInstalmentSettleHandler(c *core.WebContext) (any, *errs.Error) {
	var settleReq models.TransactionInstalmentSettleRequest
	err := c.ShouldBindJSON(&settleReq)

	if err != nil {
		log.Warnf(c, "[transaction_instalments.TransactionInstalmentSettleHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if settleReq.Amount <= 0 {
		return nil, errs.ErrTransactionInstalmentSettlementAmountInvalid
	}

	clientTimezone, err := c.GetClientTimezone()

	if err != nil {
		log.Warnf(c, "[transaction_instalments.TransactionInstalmentSettleHandler] cannot get client timezone, because %s", err.Error())
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	uid := c.GetCurrentUid()
	user, err := a.users.GetUserById(c, uid)

	if err != nil {
		if !errs.IsCustomError(err) {
			log.Errorf(c, "[transaction_instalments.TransactionInstalmentSettleHandler] failed to get user, because %s", err.Error())
		}

		return nil, errs.ErrUserNotFound
	}

	// add any payment that is already due first, so that only payments after the settlement are cancelled
	a.postDueInstalmentPaymentsOfUser(c, uid)

	plan, instalmentIndexes, err := a.transactions.GetInstalmentPlanById(c, uid, settleReq.PlanId)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentSettleHandler] failed to get instalment plan \"id:%d\" for user \"uid:%d\", because %s", settleReq.PlanId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	if plan.SettledTransactionId != 0 {
		return nil, errs.ErrTransactionInstalmentPlanAlreadySettled
	}

	payments, err := a.getInstalmentPlanTransactions(c, uid, instalmentIndexes)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentSettleHandler] failed to get transactions of instalment plan \"id:%d\" for user \"uid:%d\", because %s", plan.PlanId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	var templateTransaction *models.Transaction
	var futureTransactions []*models.Transaction

	for i := 0; i < len(payments); i++ {
		payment := payments[i]

		if payment.instalmentNumber == models.TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER {
			continue
		}

		if templateTransaction == nil {
			templateTransaction = payment.transaction
		}

		if utils.GetUnixTimeFromTransactionTime(payment.transaction.TransactionTime) > settleReq.Time {
			futureTransactions = append(futureTransactions, payment.transaction)
		}
	}

	// payments of an "on due date" plan that have not been added yet are cancelled by the settlement
	waitingPaymentCount := int32(0)

	if plan.IsPostingOnDueDate() && plan.PostedCount < plan.InstalmentCount {
		waitingPaymentCount = plan.InstalmentCount - plan.PostedCount
	}

	if len(futureTransactions) < 1 && waitingPaymentCount < 1 {
		return nil, errs.ErrTransactionInstalmentNothingLeftToSettle
	}

	categoryId := plan.CategoryId
	accountId := plan.AccountId
	hideAmount := plan.HideAmount
	tagIds := plan.GetTagIdList()

	if templateTransaction != nil {
		allTagIds, err := a.transactionTags.GetAllTagIdsOfTransactions(c, uid, []int64{templateTransaction.TransactionId})

		if err != nil {
			log.Errorf(c, "[transaction_instalments.TransactionInstalmentSettleHandler] failed to get tags of transaction \"id:%d\" for user \"uid:%d\", because %s", templateTransaction.TransactionId, uid, err.Error())
			return nil, errs.Or(err, errs.ErrOperationFailed)
		}

		categoryId = templateTransaction.CategoryId
		accountId = templateTransaction.AccountId
		hideAmount = templateTransaction.HideAmount
		tagIds = allTagIds[templateTransaction.TransactionId]
	}

	if categoryId == 0 || accountId == 0 {
		return nil, errs.ErrTransactionInstalmentNothingLeftToSettle
	}

	settlementTransaction := &models.Transaction{
		Uid:               uid,
		Type:              models.TRANSACTION_DB_TYPE_EXPENSE,
		CategoryId:        categoryId,
		AccountId:         accountId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(settleReq.Time),
		TimezoneUtcOffset: settleReq.UtcOffset,
		Amount:            settleReq.Amount,
		HideAmount:        hideAmount,
		Comment:           models.GetTransactionInstalmentComment(plan.Comment, models.TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER, plan.InstalmentCount),
		CreatedIp:         c.ClientIP(),
	}

	allUsedAccounts, err := a.getTransactionUsedAccounts(c, uid, append([]*models.Transaction{settlementTransaction}, futureTransactions...))

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentSettleHandler] failed to get transaction used accounts for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	if !user.CanEditTransactionByTransactionTime(settlementTransaction.TransactionTime, clientTimezone, allUsedAccounts[settlementTransaction.AccountId], nil) {
		return nil, errs.ErrCannotCreateTransactionWithThisTransactionTime
	}

	for i := 0; i < len(futureTransactions); i++ {
		transaction := futureTransactions[i]

		if !user.CanEditTransactionByTransactionTime(transaction.TransactionTime, clientTimezone, allUsedAccounts[transaction.AccountId], allUsedAccounts[transaction.RelatedAccountId]) {
			return nil, errs.ErrCannotDeleteTransactionWithThisTransactionTime
		}
	}

	// The future payments are removed first, so that settling again after a failure picks up where it stopped
	for i := 0; i < len(futureTransactions); i++ {
		err = a.transactions.DeleteTransaction(c, uid, futureTransactions[i].TransactionId)

		if err != nil {
			log.Errorf(c, "[transaction_instalments.TransactionInstalmentSettleHandler] failed to delete transaction \"id:%d\" for user \"uid:%d\", because %s", futureTransactions[i].TransactionId, uid, err.Error())
			return nil, errs.Or(err, errs.ErrOperationFailed)
		}
	}

	err = a.transactions.CreateInstalmentSettlementTransaction(c, uid, plan.PlanId, settlementTransaction, tagIds)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentSettleHandler] failed to create settlement transaction of instalment plan \"id:%d\" for user \"uid:%d\", because %s", plan.PlanId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[transaction_instalments.TransactionInstalmentSettleHandler] user \"uid:%d\" has settled instalment plan \"id:%d\", removed %d future payments and cancelled %d payments not added yet", uid, plan.PlanId, len(futureTransactions), waitingPaymentCount)

	return settlementTransaction.ToTransactionInfoResponse(tagIds, true), nil
}

// TransactionInstalmentDeleteHandler deletes a whole instalment plan with all its payments for current user
func (a *TransactionsApi) TransactionInstalmentDeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var deleteReq models.TransactionInstalmentDeleteRequest
	err := c.ShouldBindJSON(&deleteReq)

	if err != nil {
		log.Warnf(c, "[transaction_instalments.TransactionInstalmentDeleteHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	clientTimezone, err := c.GetClientTimezone()

	if err != nil {
		log.Warnf(c, "[transaction_instalments.TransactionInstalmentDeleteHandler] cannot get client timezone, because %s", err.Error())
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	uid := c.GetCurrentUid()
	user, err := a.users.GetUserById(c, uid)

	if err != nil {
		if !errs.IsCustomError(err) {
			log.Errorf(c, "[transaction_instalments.TransactionInstalmentDeleteHandler] failed to get user, because %s", err.Error())
		}

		return nil, errs.ErrUserNotFound
	}

	plan, instalmentIndexes, err := a.transactions.GetInstalmentPlanById(c, uid, deleteReq.PlanId)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentDeleteHandler] failed to get instalment plan \"id:%d\" for user \"uid:%d\", because %s", deleteReq.PlanId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	payments, err := a.getInstalmentPlanTransactions(c, uid, instalmentIndexes)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentDeleteHandler] failed to get transactions of instalment plan \"id:%d\" for user \"uid:%d\", because %s", plan.PlanId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	transactions := make([]*models.Transaction, len(payments))

	for i := 0; i < len(payments); i++ {
		transactions[i] = payments[i].transaction
	}

	if len(transactions) > 0 {
		allUsedAccounts, err := a.getTransactionUsedAccounts(c, uid, transactions)

		if err != nil {
			log.Errorf(c, "[transaction_instalments.TransactionInstalmentDeleteHandler] failed to get transaction used accounts for user \"uid:%d\", because %s", uid, err.Error())
			return nil, errs.Or(err, errs.ErrOperationFailed)
		}

		for i := 0; i < len(transactions); i++ {
			transaction := transactions[i]

			if !user.CanEditTransactionByTransactionTime(transaction.TransactionTime, clientTimezone, allUsedAccounts[transaction.AccountId], allUsedAccounts[transaction.RelatedAccountId]) {
				return nil, errs.ErrCannotDeleteTransactionWithThisTransactionTime
			}
		}
	}

	for i := 0; i < len(transactions); i++ {
		err = a.transactions.DeleteTransaction(c, uid, transactions[i].TransactionId)

		if err != nil {
			log.Errorf(c, "[transaction_instalments.TransactionInstalmentDeleteHandler] failed to delete transaction \"id:%d\" for user \"uid:%d\", because %s", transactions[i].TransactionId, uid, err.Error())
			return nil, errs.Or(err, errs.ErrOperationFailed)
		}
	}

	err = a.transactions.DeleteInstalmentPlan(c, uid, plan.PlanId)

	if err != nil {
		log.Errorf(c, "[transaction_instalments.TransactionInstalmentDeleteHandler] failed to delete instalment plan \"id:%d\" for user \"uid:%d\", because %s", plan.PlanId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[transaction_instalments.TransactionInstalmentDeleteHandler] user \"uid:%d\" has deleted instalment plan \"id:%d\" with %d transactions", uid, plan.PlanId, len(transactions))

	return true, nil
}

type instalmentPlanTransaction struct {
	planId           int64
	instalmentNumber int32
	transaction      *models.Transaction
}

// getInstalmentPlanTransactions returns the transactions of a plan that still exist, ordered by time
func (a *TransactionsApi) getInstalmentPlanTransactions(c *core.WebContext, uid int64, instalmentIndexes []*models.TransactionInstalmentIndex) ([]*instalmentPlanTransaction, error) {
	if len(instalmentIndexes) < 1 {
		return nil, nil
	}

	transactionIds := make([]int64, len(instalmentIndexes))
	instalmentIndexesByTransactionId := make(map[int64]*models.TransactionInstalmentIndex, len(instalmentIndexes))

	for i := 0; i < len(instalmentIndexes); i++ {
		transactionIds[i] = instalmentIndexes[i].TransactionId
		instalmentIndexesByTransactionId[instalmentIndexes[i].TransactionId] = instalmentIndexes[i]
	}

	transactions, err := a.transactions.GetTransactionsByTransactionIds(c, uid, transactionIds)

	if err != nil {
		return nil, err
	}

	result := make([]*instalmentPlanTransaction, 0, len(transactions))

	for i := 0; i < len(transactions); i++ {
		instalmentIndex := instalmentIndexesByTransactionId[transactions[i].TransactionId]

		if instalmentIndex == nil {
			continue
		}

		result = append(result, &instalmentPlanTransaction{
			planId:           instalmentIndex.PlanId,
			instalmentNumber: instalmentIndex.InstalmentNumber,
			transaction:      transactions[i],
		})
	}

	sort.SliceStable(result, func(i, j int) bool {
		return result[i].transaction.TransactionTime < result[j].transaction.TransactionTime
	})

	return result, nil
}

// postDueInstalmentPaymentsOfUser adds the payments that are due now; a failure is only logged because the request can still go on
func (a *TransactionsApi) postDueInstalmentPaymentsOfUser(c *core.WebContext, uid int64) {
	err := a.transactions.PostDueInstalmentPaymentsOfUser(c, uid, time.Now().Unix())

	if err != nil {
		log.Warnf(c, "[transaction_instalments.postDueInstalmentPaymentsOfUser] failed to add due instalment payments for user \"uid:%d\", because %s", uid, err.Error())
	}
}

// getInstalmentPlanInfoResponse returns the view of a plan: the payments that exist as transactions,
// followed by the payments that will be added on their due dates (unless the plan has been settled)
func getInstalmentPlanInfoResponse(plan *models.TransactionInstalmentPlan, payments []*instalmentPlanTransaction, currentTransactionId int64) *models.TransactionInstalmentPlanInfoResponse {
	postingMode := plan.PostingMode

	if !postingMode.IsValid() {
		postingMode = models.TRANSACTION_INSTALMENT_POSTING_MODE_ALL_AT_ONCE
	}

	response := &models.TransactionInstalmentPlanInfoResponse{
		Exists:          true,
		PlanId:          utils.Int64ToString(plan.PlanId),
		TotalAmount:     plan.TotalAmount,
		InstalmentCount: plan.InstalmentCount,
		FrequencyType:   plan.FrequencyType,
		Comment:         plan.Comment,
		PostingMode:     postingMode,
		Settled:         plan.SettledTransactionId != 0,
		Payments:        make([]*models.TransactionInstalmentPaymentResponse, 0, plan.InstalmentCount+1),
	}

	if plan.AccountId != 0 {
		response.AccountId = utils.Int64ToString(plan.AccountId)
	}

	if plan.CategoryId != 0 {
		response.CategoryId = utils.Int64ToString(plan.CategoryId)
	}

	if plan.SettledTransactionId != 0 {
		response.SettledTransactionId = utils.Int64ToString(plan.SettledTransactionId)
	}

	upcomingAccountId := response.AccountId

	for i := 0; i < len(payments); i++ {
		payment := payments[i]

		// payments added later copy the account of the latest payment, so show that account for them too
		if payment.instalmentNumber != models.TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER {
			upcomingAccountId = utils.Int64ToString(payment.transaction.AccountId)
		}

		if currentTransactionId != 0 && payment.transaction.TransactionId == currentTransactionId {
			response.CurrentNumber = payment.instalmentNumber
		}

		// plans created before these fields existed take them from their first payment
		if response.AccountId == "" && payment.instalmentNumber != models.TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER {
			response.AccountId = utils.Int64ToString(payment.transaction.AccountId)
			response.CategoryId = utils.Int64ToString(payment.transaction.CategoryId)
		}

		response.Payments = append(response.Payments, &models.TransactionInstalmentPaymentResponse{
			TransactionId:    utils.Int64ToString(payment.transaction.TransactionId),
			InstalmentNumber: payment.instalmentNumber,
			Time:             utils.GetUnixTimeFromTransactionTime(payment.transaction.TransactionTime),
			UtcOffset:        payment.transaction.TimezoneUtcOffset,
			Amount:           payment.transaction.Amount,
			AccountId:        utils.Int64ToString(payment.transaction.AccountId),
			Posted:           true,
		})
	}

	if plan.HasPaymentsWaitingToBePosted() {
		for number := plan.PostedCount + 1; number <= plan.InstalmentCount; number++ {
			response.Payments = append(response.Payments, &models.TransactionInstalmentPaymentResponse{
				InstalmentNumber: number,
				Time:             plan.GetPaymentUnixTime(number),
				UtcOffset:        plan.UtcOffset,
				Amount:           plan.GetPaymentAmount(number),
				AccountId:        upcomingAccountId,
				Posted:           false,
			})
		}
	}

	return response
}
