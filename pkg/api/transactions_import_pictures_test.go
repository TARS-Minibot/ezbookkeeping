package api

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestParseImportTransactionPictureIds_NoPictures(t *testing.T) {
	pictureIdsMap, allPictureIds, err := parseImportTransactionPictureIds([]*models.TransactionCreateRequest{
		{},
		{PictureIds: []string{}},
	})

	assert.Nil(t, err)
	assert.Empty(t, pictureIdsMap)
	assert.Empty(t, allPictureIds)
}

func TestParseImportTransactionPictureIds_ReceiptRowsOnly(t *testing.T) {
	pictureIdsMap, allPictureIds, err := parseImportTransactionPictureIds([]*models.TransactionCreateRequest{
		{PictureIds: []string{"3860985317154619392"}},
		{},
		{PictureIds: []string{"3860985718734061568"}},
	})

	assert.Nil(t, err)
	assert.Equal(t, []int64{3860985317154619392}, pictureIdsMap[0])
	assert.Nil(t, pictureIdsMap[1])
	assert.Equal(t, []int64{3860985718734061568}, pictureIdsMap[2])
	assert.Equal(t, []int64{3860985317154619392, 3860985718734061568}, allPictureIds)
}

func TestParseImportTransactionPictureIds_SamePictureOnTwoRows(t *testing.T) {
	_, _, err := parseImportTransactionPictureIds([]*models.TransactionCreateRequest{
		{PictureIds: []string{"3860985317154619392"}},
		{PictureIds: []string{"3860985317154619392"}},
	})

	assert.Equal(t, errs.ErrTransactionPictureIdInvalid, err)
}

func TestParseImportTransactionPictureIds_InvalidId(t *testing.T) {
	_, _, err := parseImportTransactionPictureIds([]*models.TransactionCreateRequest{
		{PictureIds: []string{"not-a-number"}},
	})
	assert.Equal(t, errs.ErrTransactionPictureIdInvalid, err)

	_, _, err = parseImportTransactionPictureIds([]*models.TransactionCreateRequest{
		{PictureIds: []string{"0"}},
	})
	assert.Equal(t, errs.ErrTransactionPictureIdInvalid, err)
}

func TestParseImportTransactionPictureIds_TooManyPictures(t *testing.T) {
	pictureIds := make([]string, models.MaximumPicturesCountOfTransaction+1)

	for i := range pictureIds {
		pictureIds[i] = string(rune('1' + i%9))
	}

	_, _, err := parseImportTransactionPictureIds([]*models.TransactionCreateRequest{
		{PictureIds: pictureIds},
	})

	assert.Equal(t, errs.ErrTransactionHasTooManyPictures, err)
}
