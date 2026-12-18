package services

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestFormatDueReminderAmount(t *testing.T) {
	assert.Equal(t, "RM416.00", formatDueReminderAmount(&models.PushDueReminderItem{Amount: 41600, Currency: "MYR"}))
	assert.Equal(t, "RM70.42", formatDueReminderAmount(&models.PushDueReminderItem{Amount: 7042, Currency: "MYR"}))
	assert.Equal(t, "RM0.05", formatDueReminderAmount(&models.PushDueReminderItem{Amount: 5, Currency: "MYR"}))
	assert.Equal(t, "RM1,250.00", formatDueReminderAmount(&models.PushDueReminderItem{Amount: 125000, Currency: "MYR"}))
	assert.Equal(t, "RM1,234,567.89", formatDueReminderAmount(&models.PushDueReminderItem{Amount: 123456789, Currency: "MYR"}))
	assert.Equal(t, "100.00 USD", formatDueReminderAmount(&models.PushDueReminderItem{Amount: 10000, Currency: "USD"}))
	assert.Equal(t, "-RM12.30", formatDueReminderAmount(&models.PushDueReminderItem{Amount: -1230, Currency: "MYR"}))
	assert.Equal(t, "***", formatDueReminderAmount(&models.PushDueReminderItem{Amount: 41600, Currency: "MYR", HideAmount: true}))
}

func TestBuildDueReminderMessage(t *testing.T) {
	newItem := func(name string, amount int64) *models.PushDueReminderItem {
		return &models.PushDueReminderItem{Name: name, Amount: amount, Currency: "MYR"}
	}

	title, body := buildDueReminderMessage([]*models.PushDueReminderItem{newItem("Unifi", 13900)})
	assert.Equal(t, "Due tomorrow", title)
	assert.Equal(t, "Unifi – RM139.00", body)

	title, body = buildDueReminderMessage([]*models.PushDueReminderItem{
		newItem("Unifi", 13900), newItem("Phone (3 of 12)", 41600), newItem("Netflix", 5500), newItem("Gym", 15000),
	})
	assert.Equal(t, "Due tomorrow: 4 items", title)
	assert.Equal(t, "Unifi – RM139.00\nPhone (3 of 12) – RM416.00\nNetflix – RM55.00\nGym – RM150.00", body)

	title, body = buildDueReminderMessage([]*models.PushDueReminderItem{
		newItem("Unifi", 13900), newItem("Phone (3 of 12)", 41600), newItem("Netflix", 5500),
		newItem("Gym", 15000), newItem("Insurance", 30000), newItem("Spotify", 1590),
	})
	assert.Equal(t, "Due tomorrow: 6 items", title)
	assert.Equal(t, "Unifi – RM139.00\nPhone (3 of 12) – RM416.00\nNetflix – RM55.00\n…and 3 more", body)
}
