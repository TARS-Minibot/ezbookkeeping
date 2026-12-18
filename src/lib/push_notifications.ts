// Push notifications on this device (fork addition), such as the "due tomorrow" reminder sent in the evening.
// On an iPhone they only work in the app added to the Home Screen (iOS 16.4 or later), and permission can
// only be asked for right after a tap.

import services from './services.ts';
import logger from './logger.ts';

export type PushNotificationSupport = 'supported' | 'need_home_screen' | 'unsupported';

interface ErrorWithMessage {
    message: string;
    error?: unknown;
}

function isStandalone(): boolean {
    const nav = navigator as Navigator & { standalone?: boolean };
    return nav.standalone === true || (typeof window.matchMedia === 'function' && window.matchMedia('(display-mode: standalone)').matches);
}

function isAppleMobileDevice(): boolean {
    return /iPhone|iPad|iPod/.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1);
}

export function getPushNotificationSupport(): PushNotificationSupport {
    const supported = 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;

    if (supported) {
        return 'supported';
    } else if (isAppleMobileDevice() && !isStandalone()) {
        return 'need_home_screen';
    }

    return 'unsupported';
}

export function isPushNotificationPermissionDenied(): boolean {
    return 'Notification' in window && Notification.permission === 'denied';
}

function base64UrlToUint8Array(base64Url: string): Uint8Array<ArrayBuffer> {
    const padding = '='.repeat((4 - base64Url.length % 4) % 4);
    const base64 = (base64Url + padding).replace(/-/g, '+').replace(/_/g, '/');
    const raw = window.atob(base64);
    const result = new Uint8Array(new ArrayBuffer(raw.length));

    for (let i = 0; i < raw.length; i++) {
        result[i] = raw.charCodeAt(i);
    }

    return result;
}

function getServiceWorkerRegistration(): Promise<ServiceWorkerRegistration> {
    const timeout = new Promise<ServiceWorkerRegistration>((_, reject) => {
        setTimeout(() => reject({ message: 'The app is still starting. Please try again in a moment.' } as ErrorWithMessage), 10000);
    });

    return Promise.race([navigator.serviceWorker.ready, timeout]);
}

function getApiResult<T>(promise: Promise<{ data: { success: boolean, result: T } }>, failedMessage: string): Promise<T> {
    return promise.then(response => {
        const data = response.data;

        if (!data || !data.success) {
            return Promise.reject({ message: failedMessage } as ErrorWithMessage);
        }

        return data.result;
    }).catch(error => {
        if (error && error.response && error.response.data && error.response.data.errorMessage) {
            // server errors are translated through their "error." key in the locale files
            return Promise.reject({ message: 'error.' + error.response.data.errorMessage, error: error.response.data } as ErrorWithMessage);
        } else if (error && error.message) {
            return Promise.reject(error);
        }

        return Promise.reject({ message: failedMessage } as ErrorWithMessage);
    });
}

function getDeviceName(): string {
    if (/iPad/.test(navigator.userAgent)) {
        return 'iPad';
    } else if (/iPhone/.test(navigator.userAgent)) {
        return 'iPhone';
    } else if (/Android/.test(navigator.userAgent)) {
        return 'Android';
    }

    return 'Browser';
}

// Returns whether notifications are on for this device (the device has a subscription and the server knows it)
export async function isPushNotificationEnabled(): Promise<boolean> {
    if (getPushNotificationSupport() !== 'supported' || Notification.permission !== 'granted') {
        return false;
    }

    const registration = await getServiceWorkerRegistration();
    const subscription = await registration.pushManager.getSubscription();

    if (!subscription) {
        return false;
    }

    const status = await getApiResult(services.getPushNotificationStatus({ endpoint: subscription.endpoint }), 'Unable to check notifications');
    return status.subscribed;
}

// Turns notifications on for this device: must be called right after a tap, as iOS only asks for permission then
export async function enablePushNotification(): Promise<void> {
    if (getPushNotificationSupport() !== 'supported') {
        return Promise.reject({ message: 'Notifications are not supported on this device' } as ErrorWithMessage);
    }

    const permission = await Notification.requestPermission();

    if (permission !== 'granted') {
        return Promise.reject({ message: 'Notifications are not allowed for Genkin. Allow them in the iPhone Settings app under Notifications.' } as ErrorWithMessage);
    }

    const registration = await getServiceWorkerRegistration();
    const { publicKey } = await getApiResult(services.getPushNotificationPublicKey(), 'Unable to turn on notifications');
    let subscription = await registration.pushManager.getSubscription();

    if (subscription) {
        // a subscription made with another key cannot be used, so replace it
        const currentKey = subscription.options && subscription.options.applicationServerKey ? new Uint8Array(subscription.options.applicationServerKey) : null;
        const expectedKey = base64UrlToUint8Array(publicKey);

        if (!currentKey || currentKey.length !== expectedKey.length || currentKey.some((value, index) => value !== expectedKey[index])) {
            await subscription.unsubscribe();
            subscription = null;
        }
    }

    if (!subscription) {
        subscription = await registration.pushManager.subscribe({
            userVisibleOnly: true,
            applicationServerKey: base64UrlToUint8Array(publicKey)
        });
    }

    const json = subscription.toJSON();

    if (!json.endpoint || !json.keys || !json.keys['p256dh'] || !json.keys['auth']) {
        logger.error('push subscription has no keys');
        return Promise.reject({ message: 'Unable to turn on notifications' } as ErrorWithMessage);
    }

    await getApiResult(services.subscribePushNotification({
        endpoint: json.endpoint,
        p256dh: json.keys['p256dh'],
        auth: json.keys['auth'],
        deviceName: getDeviceName(),
        timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Kuala_Lumpur'
    }), 'Unable to turn on notifications');
}

// Turns notifications off for this device
export async function disablePushNotification(): Promise<void> {
    if (getPushNotificationSupport() !== 'supported') {
        return;
    }

    const registration = await getServiceWorkerRegistration();
    const subscription = await registration.pushManager.getSubscription();

    if (!subscription) {
        return;
    }

    await getApiResult(services.unsubscribePushNotification({ endpoint: subscription.endpoint }), 'Unable to turn off notifications');

    try {
        await subscription.unsubscribe();
    } catch (ex) {
        logger.warn('failed to unsubscribe push subscription on device', ex);
    }
}

// Sends a test notification to this device
export async function sendTestPushNotification(): Promise<void> {
    const registration = await getServiceWorkerRegistration();
    const subscription = await registration.pushManager.getSubscription();

    if (!subscription) {
        return Promise.reject({ message: 'Notifications are not turned on for this device' } as ErrorWithMessage);
    }

    await getApiResult(services.sendTestPushNotification({ endpoint: subscription.endpoint }), 'Unable to send the test notification');
}
