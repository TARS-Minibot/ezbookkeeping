package services

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestGetDuplicateCheckCondition(t *testing.T) {
	accountId, dbType, amount, ok := getDuplicateCheckCondition(&models.TransactionDuplicateCheckItem{Type: models.TRANSACTION_TYPE_EXPENSE, SourceAccountId: 1, SourceAmount: 1234})
	assert.True(t, ok)
	assert.Equal(t, int64(1), accountId)
	assert.Equal(t, models.TRANSACTION_DB_TYPE_EXPENSE, dbType)
	assert.Equal(t, int64(1234), amount)

	_, _, _, ok = getDuplicateCheckCondition(&models.TransactionDuplicateCheckItem{Type: models.TRANSACTION_TYPE_EXPENSE, SourceAmount: 1234})
	assert.False(t, ok)

	accountId, dbType, _, ok = getDuplicateCheckCondition(&models.TransactionDuplicateCheckItem{Type: models.TRANSACTION_TYPE_TRANSFER, SourceAccountId: 2, DestinationAccountId: 3, SourceAmount: 500})
	assert.True(t, ok)
	assert.Equal(t, int64(2), accountId)
	assert.Equal(t, models.TRANSACTION_DB_TYPE_TRANSFER_OUT, dbType)

	accountId, dbType, amount, ok = getDuplicateCheckCondition(&models.TransactionDuplicateCheckItem{Type: models.TRANSACTION_TYPE_TRANSFER, DestinationAccountId: 3, SourceAmount: 500})
	assert.True(t, ok)
	assert.Equal(t, int64(3), accountId)
	assert.Equal(t, models.TRANSACTION_DB_TYPE_TRANSFER_IN, dbType)
	assert.Equal(t, int64(500), amount)

	_, _, _, ok = getDuplicateCheckCondition(&models.TransactionDuplicateCheckItem{Type: models.TRANSACTION_TYPE_MODIFY_BALANCE, SourceAccountId: 1})
	assert.False(t, ok)
}
