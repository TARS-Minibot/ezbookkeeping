package api

import (
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// PushNotificationsApi represents push notification api (fork addition)
type PushNotificationsApi struct {
	pushNotifications *services.PushNotificationService
}

// Initialize a push notification api singleton instance
var (
	PushNotifications = &PushNotificationsApi{
		pushNotifications: services.PushNotifications,
	}
)

// PublicKeyHandler returns the public key a device needs to turn push notifications on
func (a *PushNotificationsApi) PublicKeyHandler(c *core.WebContext) (any, *errs.Error) {
	key, err := a.pushNotifications.GetServerKey(c)

	if err != nil {
		log.Errorf(c, "[push_notifications.PublicKeyHandler] failed to get the key for push notifications, because %s", err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	return &models.PushPublicKeyResponse{
		PublicKey: key.PublicKey,
	}, nil
}

// StatusHandler returns whether push notifications are on for the device of current user
func (a *PushNotificationsApi) StatusHandler(c *core.WebContext) (any, *errs.Error) {
	var req models.PushEndpointRequest
	err := c.ShouldBindQuery(&req)

	if err != nil {
		log.Warnf(c, "[push_notifications.StatusHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	subscription, err := a.pushNotifications.GetSubscription(c, uid, req.Endpoint)

	if err != nil {
		log.Errorf(c, "[push_notifications.StatusHandler] failed to get the push subscription of user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	return &models.PushSubscriptionStatusResponse{
		Subscribed: subscription != nil,
	}, nil
}

// SubscribeHandler turns push notifications on for the device of current user
func (a *PushNotificationsApi) SubscribeHandler(c *core.WebContext) (any, *errs.Error) {
	var req models.PushSubscriptionRequest
	err := c.ShouldBindJSON(&req)

	if err != nil {
		log.Warnf(c, "[push_notifications.SubscribeHandler] parse request failed, because %s", err.Error())
		return nil, errs.ErrPushSubscriptionInvalid
	}

	uid := c.GetCurrentUid()
	subscription, err := a.pushNotifications.Subscribe(c, uid, &req)

	if err != nil {
		log.Errorf(c, "[push_notifications.SubscribeHandler] failed to turn on push notifications for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[push_notifications.SubscribeHandler] user \"uid:%d\" has turned on push notifications for subscription \"id:%d\"", uid, subscription.SubscriptionId)

	return true, nil
}

// UnsubscribeHandler turns push notifications off for the device of current user
func (a *PushNotificationsApi) UnsubscribeHandler(c *core.WebContext) (any, *errs.Error) {
	var req models.PushEndpointRequest
	err := c.ShouldBindJSON(&req)

	if err != nil {
		log.Warnf(c, "[push_notifications.UnsubscribeHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	err = a.pushNotifications.Unsubscribe(c, uid, req.Endpoint)

	if err != nil {
		log.Errorf(c, "[push_notifications.UnsubscribeHandler] failed to turn off push notifications for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[push_notifications.UnsubscribeHandler] user \"uid:%d\" has turned off push notifications for a device", uid)

	return true, nil
}

// TestHandler sends a test notification to the device of current user
func (a *PushNotificationsApi) TestHandler(c *core.WebContext) (any, *errs.Error) {
	var req models.PushEndpointRequest
	err := c.ShouldBindJSON(&req)

	if err != nil {
		log.Warnf(c, "[push_notifications.TestHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	err = a.pushNotifications.SendTestNotification(c, uid, req.Endpoint)

	if err != nil {
		return nil, errs.Or(err, errs.ErrPushNotificationSendFailed)
	}

	return true, nil
}
