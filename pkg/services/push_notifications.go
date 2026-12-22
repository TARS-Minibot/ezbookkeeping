package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// Push notifications (fork addition): devices that turn them on, the key Genkin signs them with, and the
// "due tomorrow" reminder sent in the evening

const webPushServerKeyId = 1
const pushNotificationRequestTimeout = 30 * time.Second

// PushNotificationService represents push notification service
type PushNotificationService struct {
	ServiceUsingDB
	ServiceUsingConfig
	ServiceUsingUuid
}

// Initialize a push notification service singleton instance
var (
	PushNotifications = &PushNotificationService{
		ServiceUsingDB: ServiceUsingDB{
			container: datastore.Container,
		},
		ServiceUsingConfig: ServiceUsingConfig{
			container: settings.Container,
		},
		ServiceUsingUuid: ServiceUsingUuid{
			container: uuid.Container,
		},
	}
)

// GetServerKey returns the key pair push notifications are signed with, creating it the first time
func (s *PushNotificationService) GetServerKey(c core.Context) (*models.WebPushServerKey, error) {
	key := &models.WebPushServerKey{}
	has, err := s.UserDB().NewSession(c).ID(webPushServerKeyId).Get(key)

	if err != nil {
		return nil, err
	} else if has {
		return key, nil
	}

	privateKey, publicKey, err := webpush.GenerateVAPIDKeys()

	if err != nil {
		return nil, err
	}

	key = &models.WebPushServerKey{
		KeyId:           webPushServerKeyId,
		PublicKey:       publicKey,
		PrivateKey:      privateKey,
		CreatedUnixTime: time.Now().Unix(),
	}

	_, err = s.UserDB().NewSession(c).Insert(key)

	if err != nil {
		// another request may have created it at the same time
		existingKey := &models.WebPushServerKey{}
		has, getErr := s.UserDB().NewSession(c).ID(webPushServerKeyId).Get(existingKey)

		if getErr == nil && has {
			return existingKey, nil
		}

		return nil, err
	}

	log.Infof(c, "[push_notifications.GetServerKey] the key for push notifications has been created")

	return key, nil
}

// GetSubscription returns the subscription of the device with the given endpoint, or nil if notifications are off for it
func (s *PushNotificationService) GetSubscription(c core.Context, uid int64, endpoint string) (*models.UserPushSubscription, error) {
	if uid <= 0 {
		return nil, errs.ErrUserIdInvalid
	}

	subscription := &models.UserPushSubscription{}
	has, err := s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=? AND endpoint=?", uid, false, endpoint).Get(subscription)

	if err != nil {
		return nil, err
	} else if !has {
		return nil, nil
	}

	return subscription, nil
}

// Subscribe turns notifications on for a device, or updates its keys and time zone if they are on already
func (s *PushNotificationService) Subscribe(c core.Context, uid int64, req *models.PushSubscriptionRequest) (*models.UserPushSubscription, error) {
	existing, err := s.GetSubscription(c, uid, req.Endpoint)

	if err != nil {
		return nil, err
	}

	now := time.Now().Unix()

	if existing != nil {
		existing.P256dh = req.P256dh
		existing.Auth = req.Auth
		existing.DeviceName = req.DeviceName
		existing.TimezoneName = req.TimeZone
		existing.UpdatedUnixTime = now

		_, err = s.UserDataDB(uid).NewSession(c).ID(existing.SubscriptionId).Cols("p256dh", "auth", "device_name", "timezone_name", "updated_unix_time").Where("uid=? AND deleted=?", uid, false).Update(existing)

		return existing, err
	}

	subscription := &models.UserPushSubscription{
		SubscriptionId:  s.GenerateUuid(uuid.UUID_TYPE_DEFAULT),
		Uid:             uid,
		Endpoint:        req.Endpoint,
		P256dh:          req.P256dh,
		Auth:            req.Auth,
		DeviceName:      req.DeviceName,
		TimezoneName:    req.TimeZone,
		CreatedUnixTime: now,
		UpdatedUnixTime: now,
	}

	if subscription.SubscriptionId < 1 {
		return nil, errs.ErrSystemIsBusy
	}

	_, err = s.UserDataDB(uid).NewSession(c).Insert(subscription)

	return subscription, err
}

// Unsubscribe turns notifications off for a device
func (s *PushNotificationService) Unsubscribe(c core.Context, uid int64, endpoint string) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	now := time.Now().Unix()
	updateModel := &models.UserPushSubscription{
		Deleted:         true,
		DeletedUnixTime: now,
	}

	_, err := s.UserDataDB(uid).NewSession(c).Cols("deleted", "deleted_unix_time").Where("uid=? AND deleted=? AND endpoint=?", uid, false, endpoint).Update(updateModel)

	return err
}

// SendTestNotification sends a notification to one device of the user, to check that notifications reach it
func (s *PushNotificationService) SendTestNotification(c core.Context, uid int64, endpoint string) error {
	subscription, err := s.GetSubscription(c, uid, endpoint)

	if err != nil {
		return err
	} else if subscription == nil {
		return errs.ErrPushSubscriptionNotFound
	}

	payload := &models.PushNotificationPayload{
		Title: "Genkin",
		Body:  "Notifications are on. You will get a reminder at 8 pm the evening before something is due.",
		Url:   "./",
		Tag:   "genkin-test",
	}

	gone, err := s.sendNotification(c, subscription, payload)

	if gone {
		return errs.ErrPushSubscriptionNotFound
	} else if err != nil {
		log.Warnf(c, "[push_notifications.SendTestNotification] failed to send the test notification to subscription \"id:%d\" of user \"uid:%d\", because %s", subscription.SubscriptionId, uid, err.Error())
		return errs.ErrPushNotificationSendFailed
	}

	return nil
}

// SendDueReminders sends the "due tomorrow" reminder to every device whose local time is past the reminder hour and that
// has not had today's reminder yet. A device that misses the hour (e.g. the server was down) still gets it until midnight.
func (s *PushNotificationService) SendDueReminders(c core.Context, currentUnixTime int64) error {
	now := time.Unix(currentUnixTime, 0)
	sentCount := 0

	for i := 0; i < s.UserDataDBCount(); i++ {
		var subscriptions []*models.UserPushSubscription
		err := s.UserDataDBByIndex(i).NewSession(c).Where("deleted=?", false).OrderBy("uid asc").Find(&subscriptions)

		if err != nil {
			return err
		}

		// the due items of a user only need to be worked out once per time zone
		dueItemsCache := make(map[string][]*models.PushDueReminderItem)

		for j := 0; j < len(subscriptions); j++ {
			subscription := subscriptions[j]
			location := getPushSubscriptionLocation(subscription)
			localNow := now.In(location)
			localToday := localNow.Format("2006-01-02")

			if localNow.Hour() < models.PUSH_DUE_REMINDER_LOCAL_HOUR || subscription.LastReminderDate == localToday {
				continue
			}

			tomorrowStart := time.Date(localNow.Year(), localNow.Month(), localNow.Day()+1, 0, 0, 0, 0, location)
			dayAfterTomorrowStart := time.Date(localNow.Year(), localNow.Month(), localNow.Day()+2, 0, 0, 0, 0, location)
			cacheKey := fmt.Sprintf("%d|%s", subscription.Uid, location.String())
			items, cached := dueItemsCache[cacheKey]

			if !cached {
				items, err = s.getDueItems(c, subscription.Uid, tomorrowStart.Unix(), dayAfterTomorrowStart.Unix(), currentUnixTime)

				if err != nil {
					log.Errorf(c, "[push_notifications.SendDueReminders] failed to work out what is due tomorrow for user \"uid:%d\", because %s", subscription.Uid, err.Error())
					continue
				}

				dueItemsCache[cacheKey] = items
			}

			if len(items) > 0 {
				title, body := buildDueReminderMessage(items)
				payload := &models.PushNotificationPayload{
					Title: title,
					Body:  body,
					Url:   "./",
					Tag:   "genkin-due-" + tomorrowStart.Format("2006-01-02"),
				}

				gone, err := s.sendNotification(c, subscription, payload)

				if err != nil && !gone {
					log.Warnf(c, "[push_notifications.SendDueReminders] failed to send the reminder to subscription \"id:%d\" of user \"uid:%d\", will try again later, because %s", subscription.SubscriptionId, subscription.Uid, err.Error())
					continue
				}

				if !gone {
					sentCount++
				}
			}

			// nothing due, or sent: today's reminder is done for this device
			updateModel := &models.UserPushSubscription{
				LastReminderDate: localToday,
			}

			_, err = s.UserDataDB(subscription.Uid).NewSession(c).ID(subscription.SubscriptionId).Cols("last_reminder_date").Where("uid=? AND deleted=?", subscription.Uid, false).Update(updateModel)

			if err != nil {
				log.Errorf(c, "[push_notifications.SendDueReminders] failed to save the reminder date of subscription \"id:%d\", because %s", subscription.SubscriptionId, err.Error())
			}
		}
	}

	if sentCount > 0 {
		log.Infof(c, "[push_notifications.SendDueReminders] %d due reminders have been sent", sentCount)
	}

	return nil
}

// getDueItems returns the scheduled transactions and instalment payments due in [startUnixTime, endUnixTime), soonest first
func (s *PushNotificationService) getDueItems(c core.Context, uid int64, startUnixTime int64, endUnixTime int64, currentUnixTime int64) ([]*models.PushDueReminderItem, error) {
	items := make([]*models.PushDueReminderItem, 0)
	accountIds := make([]int64, 0)
	itemAccountIds := make([]int64, 0)

	templates, err := TransactionTemplates.GetAllScheduledTemplatesByUid(c, uid, models.SCHEDULED_TRANSACTION_STATUS_ACTIVE, currentUnixTime)

	if err != nil {
		return nil, err
	}

	for i := 0; i < len(templates); i++ {
		template := templates[i]

		for _, scheduledTime := range template.GetScheduledTimes(startUnixTime, endUnixTime, false) {
			items = append(items, &models.PushDueReminderItem{
				Name:       template.Name,
				Amount:     template.Amount,
				HideAmount: template.HideAmount,
				UnixTime:   scheduledTime,
			})
			itemAccountIds = append(itemAccountIds, template.AccountId)
			accountIds = append(accountIds, template.AccountId)
		}
	}

	plans, _, err := Transactions.GetAllInstalmentPlans(c, uid)

	if err != nil {
		return nil, err
	}

	planCategoryIds := make([]int64, 0)

	for i := 0; i < len(plans); i++ {
		if plans[i].Comment == "" && plans[i].CategoryId > 0 {
			planCategoryIds = append(planCategoryIds, plans[i].CategoryId)
		}
	}

	categories := make(map[int64]*models.TransactionCategory)

	if len(planCategoryIds) > 0 {
		categories, err = TransactionCategories.GetCategoriesByCategoryIds(c, uid, planCategoryIds)

		if err != nil {
			return nil, err
		}
	}

	for i := 0; i < len(plans); i++ {
		plan := plans[i]

		if plan.Deleted || plan.SettledTransactionId != 0 {
			continue
		}

		name := plan.Comment

		if name == "" {
			if category, exists := categories[plan.CategoryId]; exists {
				name = category.Name
			} else {
				name = "Instalment"
			}
		}

		for number := int32(1); number <= plan.InstalmentCount; number++ {
			paymentTime := plan.GetPaymentUnixTime(number)

			if paymentTime < startUnixTime || paymentTime >= endUnixTime {
				continue
			}

			items = append(items, &models.PushDueReminderItem{
				Name:       fmt.Sprintf("%s (%d of %d)", name, number, plan.InstalmentCount),
				Amount:     plan.GetPaymentAmount(number),
				HideAmount: plan.HideAmount,
				UnixTime:   paymentTime,
			})
			itemAccountIds = append(itemAccountIds, plan.AccountId)
			accountIds = append(accountIds, plan.AccountId)
		}
	}

	if len(items) < 1 {
		return items, nil
	}

	accounts, err := Accounts.GetAccountsByAccountIds(c, uid, accountIds)

	if err != nil {
		return nil, err
	}

	for i := 0; i < len(items); i++ {
		if account, exists := accounts[itemAccountIds[i]]; exists {
			items[i].Currency = account.Currency
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].UnixTime < items[j].UnixTime
	})

	return items, nil
}

// sendNotification sends one notification to one device. gone is true when the device has turned notifications off
// (or the app was removed), in which case its subscription is removed too.
func (s *PushNotificationService) sendNotification(c core.Context, subscription *models.UserPushSubscription, payload *models.PushNotificationPayload) (gone bool, err error) {
	key, err := s.GetServerKey(c)

	if err != nil {
		return false, err
	}

	message, err := json.Marshal(payload)

	if err != nil {
		return false, err
	}

	resp, err := webpush.SendNotification(message, &webpush.Subscription{
		Endpoint: subscription.Endpoint,
		Keys: webpush.Keys{
			Auth:   subscription.Auth,
			P256dh: subscription.P256dh,
		},
	}, &webpush.Options{
		HTTPClient:      &http.Client{Timeout: pushNotificationRequestTimeout},
		Subscriber:      s.getPushSubscriber(),
		VAPIDPublicKey:  key.PublicKey,
		VAPIDPrivateKey: key.PrivateKey,
		TTL:             models.PUSH_NOTIFICATION_TTL_SECONDS,
		Urgency:         webpush.UrgencyNormal,
	})

	if err != nil {
		return false, err
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		log.Infof(c, "[push_notifications.sendNotification] subscription \"id:%d\" of user \"uid:%d\" is no longer valid and has been removed", subscription.SubscriptionId, subscription.Uid)
		err = s.Unsubscribe(c, subscription.Uid, subscription.Endpoint)
		return true, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return false, fmt.Errorf("push service answered %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return false, nil
}

// getPushSubscriber returns who sends the notifications, which push services require: the address of this Genkin
func (s *PushNotificationService) getPushSubscriber() string {
	rootUrl := strings.TrimSuffix(s.CurrentConfig().RootUrl, "/")

	if strings.HasPrefix(rootUrl, "https://") {
		return rootUrl
	}

	return "https://github.com/mayswind/ezbookkeeping"
}

func getPushSubscriptionLocation(subscription *models.UserPushSubscription) *time.Location {
	if subscription.TimezoneName != "" {
		location, err := time.LoadLocation(subscription.TimezoneName)

		if err == nil {
			return location
		}
	}

	return time.Local
}

// formatDueReminderAmount formats an amount in cents for the reminder, such as "RM416.00" or "1,250.00 USD"
func formatDueReminderAmount(item *models.PushDueReminderItem) string {
	if item.HideAmount {
		return "***"
	}

	amount := item.Amount
	sign := ""

	if amount < 0 {
		sign = "-"
		amount = -amount
	}

	whole := fmt.Sprintf("%d", amount/100)
	var grouped strings.Builder

	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			grouped.WriteByte(',')
		}

		grouped.WriteRune(digit)
	}

	number := fmt.Sprintf("%s.%02d", grouped.String(), amount%100)

	if item.Currency == "MYR" {
		return sign + "RM" + number
	} else if item.Currency == "" {
		return sign + number
	}

	return sign + number + " " + item.Currency
}

// buildDueReminderMessage returns the title and the text of the "due tomorrow" notification.
// items: what is due tomorrow, soonest first (at least one); each has Name (for an instalment, like "Phone (3 of 12)")
// and formatDueReminderAmount(item) gives its amount, such as "RM416.00".
// An iPhone shows about 4 lines of text on the lock screen before cutting it off.
func buildDueReminderMessage(items []*models.PushDueReminderItem) (title string, body string) {
	// up to 4 lines fit on the lock screen: show every item when they fit, otherwise the first 3 and "...and N more"
	const maxLines = 4

	if len(items) == 1 {
		title = "Due tomorrow"
	} else {
		title = fmt.Sprintf("Due tomorrow: %d items", len(items))
	}

	shownCount := len(items)

	if shownCount > maxLines {
		shownCount = maxLines - 1
	}

	lines := make([]string, 0, shownCount+1)

	for i := 0; i < shownCount; i++ {
		lines = append(lines, fmt.Sprintf("%s – %s", items[i].Name, formatDueReminderAmount(items[i])))
	}

	if shownCount < len(items) {
		lines = append(lines, fmt.Sprintf("…and %d more", len(items)-shownCount))
	}

	return title, strings.Join(lines, "\n")
}
