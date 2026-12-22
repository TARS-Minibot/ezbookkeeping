package cron

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// RemoveExpiredTokensJob represents the cron job which periodically remove expired user tokens from the database
var RemoveExpiredTokensJob = &CronJob{
	Name:        "RemoveExpiredTokens",
	Description: "Periodically remove expired user tokens from the database.",
	Period: CronJobFixedHourPeriod{
		Hour: 0,
	},
	Run: func(c *core.CronContext) error {
		return services.Tokens.DeleteAllExpiredTokens(c)
	},
}

// CreateScheduledTransactionJob represents the cron job which periodically create transaction by scheduled transaction template
var CreateScheduledTransactionJob = &CronJob{
	Name:        "CreateScheduledTransaction",
	Description: "Periodically create transaction by scheduled transaction template.",
	Period: CronJobEvery15MinutesPeriod{
		Second: 0,
	},
	Run: func(c *core.CronContext) error {
		return services.Transactions.CreateScheduledTransactions(c, time.Now().Unix(), c.GetInterval())
	},
}

// PostDueInstalmentPaymentsJob represents the cron job which periodically adds the instalment payments that are due (fork addition)
var PostDueInstalmentPaymentsJob = &CronJob{
	Name:        "PostDueInstalmentPayments",
	Description: "Periodically add the instalment payments that are due.",
	Period: CronJobEvery15MinutesPeriod{
		Second: 30,
	},
	Run: func(c *core.CronContext) error {
		return services.Transactions.PostDueInstalmentPayments(c, time.Now().Unix())
	},
}

// SendDueRemindersJob represents the cron job which sends the "due tomorrow" push notification in the evening (fork addition)
var SendDueRemindersJob = &CronJob{
	Name:        "SendDueReminders",
	Description: "Send the \"due tomorrow\" push notification in the evening.",
	Period: CronJobEvery15MinutesPeriod{
		Second: 50,
	},
	Run: func(c *core.CronContext) error {
		return services.PushNotifications.SendDueReminders(c, time.Now().Unix())
	},
}
