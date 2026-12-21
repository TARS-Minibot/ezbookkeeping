package ai

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/converters/datatable"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestAIRecognizedTransactionDataRowIterator_ParseTransaction_NormalizesTime(t *testing.T) {
	iterator := &aiRecognizedTransactionDataRowIterator{}

	cases := map[string]string{
		"2026-12-19 22:20:15": "2026-12-19 22:20:15",
		"2026-12-19 22:20":    "2026-12-19 22:20:00",
		"2026-12-19":          "2026-12-19 00:00:00",
	}

	for input, expected := range cases {
		data, err := iterator.parseTransaction(nil, nil, &models.RecognizedTransactionResult{
			Type: "expense",
			Time: input,
		})

		assert.Nil(t, err)
		assert.Equal(t, expected, data[datatable.TRANSACTION_DATA_TABLE_TRANSACTION_TIME])
	}
}

func TestAIRecognizedTransactionDataRowIterator_ParseTransaction_NilResult(t *testing.T) {
	iterator := &aiRecognizedTransactionDataRowIterator{}

	_, err := iterator.parseTransaction(nil, nil, nil)
	assert.NotNil(t, err)
}
