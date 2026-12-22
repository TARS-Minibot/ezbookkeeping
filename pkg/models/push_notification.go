package models

// Push notifications to the devices (such as the Genkin app on the iPhone Home Screen) that turned them on (fork addition)

// PUSH_DUE_REMINDER_LOCAL_HOUR is the local hour (in the device's time zone) from which the "due tomorrow" reminder is sent
const PUSH_DUE_REMINDER_LOCAL_HOUR = 20

// PUSH_NOTIFICATION_TTL_SECONDS is how long the push service keeps a notification for a device that is offline
const PUSH_NOTIFICATION_TTL_SECONDS = 12 * 60 * 60

// WebPushServerKey is the key pair Genkin signs its push notifications with; there is one, created on first use
type WebPushServerKey struct {
	KeyId           int64  `xorm:"PK"`
	PublicKey       string `xorm:"VARCHAR(255) NOT NULL"`
	PrivateKey      string `xorm:"VARCHAR(255) NOT NULL"`
	CreatedUnixTime int64
}

// UserPushSubscription is one device of a user that receives push notifications
type UserPushSubscription struct {
	SubscriptionId   int64  `xorm:"PK"`
	Uid              int64  `xorm:"INDEX(IDX_user_push_subscription_uid_deleted) NOT NULL"`
	Deleted          bool   `xorm:"INDEX(IDX_user_push_subscription_uid_deleted) NOT NULL"`
	Endpoint         string `xorm:"VARCHAR(1000) NOT NULL"`
	P256dh           string `xorm:"VARCHAR(255) NOT NULL"`
	Auth             string `xorm:"VARCHAR(255) NOT NULL"`
	DeviceName       string `xorm:"VARCHAR(100) NOT NULL"`
	TimezoneName     string `xorm:"VARCHAR(100) NOT NULL"`
	LastReminderDate string `xorm:"VARCHAR(10) NOT NULL DEFAULT ''"` // the local date (YYYY-MM-DD) the "due tomorrow" reminder was last handled
	CreatedUnixTime  int64
	UpdatedUnixTime  int64
	DeletedUnixTime  int64
}

// PushSubscriptionRequest represents a device turning push notifications on
type PushSubscriptionRequest struct {
	Endpoint   string `json:"endpoint" binding:"required,max=1000,startswith=https://"`
	P256dh     string `json:"p256dh" binding:"required,max=255"`
	Auth       string `json:"auth" binding:"required,max=255"`
	DeviceName string `json:"deviceName" binding:"max=100"`
	TimeZone   string `json:"timeZone" binding:"required,min=3,max=100"`
}

// PushEndpointRequest represents a request about one device, named by its push endpoint
type PushEndpointRequest struct {
	Endpoint string `json:"endpoint" form:"endpoint" binding:"required,max=1000"`
}

// PushPublicKeyResponse represents the public key devices need to turn push notifications on
type PushPublicKeyResponse struct {
	PublicKey string `json:"publicKey"`
}

// PushSubscriptionStatusResponse represents whether push notifications are on for a device
type PushSubscriptionStatusResponse struct {
	Subscribed bool `json:"subscribed"`
}

// PushNotificationPayload is what the service worker on the device receives and shows
type PushNotificationPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Url   string `json:"url"`
	Tag   string `json:"tag"`
}

// PushDueReminderItem is one scheduled transaction or instalment payment in the "due tomorrow" reminder
type PushDueReminderItem struct {
	Name       string
	Amount     int64 // in cents
	Currency   string
	HideAmount bool
	UnixTime   int64
}
