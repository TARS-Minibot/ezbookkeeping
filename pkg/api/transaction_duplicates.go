package api

import (
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// TransactionCheckDuplicatesHandler returns, for each row to import, whether it probably exists already for current user (fork addition)
func (a *TransactionsApi) TransactionCheckDuplicatesHandler(c *core.WebContext) (any, *errs.Error) {
	var checkReq models.TransactionDuplicateCheckRequest
	err := c.ShouldBindJSON(&checkReq)

	if err != nil {
		log.Warnf(c, "[transaction_duplicates.TransactionCheckDuplicatesHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if len(checkReq.Items) > models.TRANSACTION_DUPLICATE_CHECK_MAX_ITEMS {
		return nil, errs.ErrIncompleteOrIncorrectSubmission
	}

	uid := c.GetCurrentUid()
	result, err := a.transactions.FindPossibleDuplicateTransactions(c, uid, checkReq.Items)

	if err != nil {
		log.Errorf(c, "[transaction_duplicates.TransactionCheckDuplicatesHandler] failed to check duplicate transactions for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	return result, nil
}
