package errs

import "net/http"

// NormalSubcategoryPushNotification is the error subcategory of push notifications (fork addition, kept clear of the upstream numbers)
const NormalSubcategoryPushNotification = 91

// Error codes related to push notifications (fork addition)
var (
	ErrPushSubscriptionInvalid    = NewNormalError(NormalSubcategoryPushNotification, 0, http.StatusBadRequest, "push notification subscription is invalid")
	ErrPushSubscriptionNotFound   = NewNormalError(NormalSubcategoryPushNotification, 1, http.StatusBadRequest, "notifications are not turned on for this device")
	ErrPushNotificationSendFailed = NewNormalError(NormalSubcategoryPushNotification, 2, http.StatusBadRequest, "failed to send the notification")
)
