package services

import (
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// FindPossibleDuplicateTransactions returns, for each row, whether a transaction of the same type and amount
// already exists in the same account within a few days of the row's time (fork addition)
func (s *TransactionService) FindPossibleDuplicateTransactions(c core.Context, uid int64, items []*models.TransactionDuplicateCheckItem) ([]bool, error) {
	if uid <= 0 {
		return nil, errs.ErrUserIdInvalid
	}

	result := make([]bool, len(items))

	for i := 0; i < len(items); i++ {
		item := items[i]

		if item == nil {
			continue
		}

		accountId, dbType, amount, ok := getDuplicateCheckCondition(item)

		if !ok {
			continue
		}

		minTransactionTime := utils.GetMinTransactionTimeFromUnixTime(item.Time - models.TRANSACTION_DUPLICATE_CHECK_TIME_WINDOW_SECONDS)
		maxTransactionTime := utils.GetMaxTransactionTimeFromUnixTime(item.Time + models.TRANSACTION_DUPLICATE_CHECK_TIME_WINDOW_SECONDS)

		exists, err := s.UserDataDB(uid).NewSession(c).Cols("uid", "deleted", "account_id", "type", "amount", "transaction_time").
			Where("uid=? AND deleted=? AND account_id=? AND type=? AND amount=? AND transaction_time>=? AND transaction_time<=?", uid, false, accountId, dbType, amount, minTransactionTime, maxTransactionTime).
			Limit(1).Exist(&models.Transaction{})

		if err != nil {
			return nil, err
		}

		result[i] = exists
	}

	return result, nil
}

// getDuplicateCheckCondition returns the account, stored type and amount to look for.
// A transfer is matched from its source account, or from its destination account when the source is not known (e.g. a card repayment on a card statement).
func getDuplicateCheckCondition(item *models.TransactionDuplicateCheckItem) (int64, models.TransactionDbType, int64, bool) {
	switch item.Type {
	case models.TRANSACTION_TYPE_EXPENSE:
		return item.SourceAccountId, models.TRANSACTION_DB_TYPE_EXPENSE, item.SourceAmount, item.SourceAccountId > 0
	case models.TRANSACTION_TYPE_INCOME:
		return item.SourceAccountId, models.TRANSACTION_DB_TYPE_INCOME, item.SourceAmount, item.SourceAccountId > 0
	case models.TRANSACTION_TYPE_TRANSFER:
		if item.SourceAccountId > 0 {
			return item.SourceAccountId, models.TRANSACTION_DB_TYPE_TRANSFER_OUT, item.SourceAmount, true
		}

		destinationAmount := item.DestinationAmount

		if destinationAmount == 0 {
			destinationAmount = item.SourceAmount
		}

		return item.DestinationAccountId, models.TRANSACTION_DB_TYPE_TRANSFER_IN, destinationAmount, item.DestinationAccountId > 0
	default:
		return 0, 0, 0, false
	}
}
