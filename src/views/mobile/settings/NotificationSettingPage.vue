<template>
    <f7-page @page:afterin="onPageAfterIn">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Notifications')"></f7-nav-title>
        </f7-navbar>

        <f7-block class="margin-vertical-half" v-if="support === 'need_home_screen'">
            <p>{{ tt('To get notifications on iPhone, open Genkin from its Home Screen icon. If it is not on your Home Screen yet, tap Share in Safari, then Add to Home Screen.') }}</p>
        </f7-block>

        <f7-block class="margin-vertical-half" v-else-if="support === 'unsupported'">
            <p>{{ tt('Notifications are not supported on this device') }}</p>
        </f7-block>

        <template v-else>
            <f7-list strong inset dividers class="margin-vertical-half">
                <f7-list-item :class="{ 'disabled': loading || saving }">
                    <template #after-title>
                        {{ tt('Due Tomorrow Reminder') }}
                    </template>
                    <template #after>
                        <f7-toggle :checked="enabled" @toggle:change="onToggleChanged"></f7-toggle>
                    </template>
                </f7-list-item>
                <f7-list-button :class="{ 'disabled': !enabled || loading || saving }" @click="sendTest">{{ tt('Send Test Notification') }}</f7-list-button>
            </f7-list>

            <f7-block class="margin-vertical-half">
                <p class="no-margin">{{ tt('At 8 pm, Genkin tells this device which scheduled transactions and instalment payments are due the next day. Nothing is sent when nothing is due.') }}</p>
                <p v-if="permissionDenied">{{ tt('Notifications are not allowed for Genkin. Allow them in the iPhone Settings app under Notifications.') }}</p>
            </f7-block>
        </template>
    </f7-page>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';

import {
    type PushNotificationSupport,
    getPushNotificationSupport,
    isPushNotificationPermissionDenied,
    isPushNotificationEnabled,
    enablePushNotification,
    disablePushNotification,
    sendTestPushNotification
} from '@/lib/push_notifications.ts';
import logger from '@/lib/logger.ts';

const { tt } = useI18n();
const { showToast } = useI18nUIComponents();

const support = ref<PushNotificationSupport>(getPushNotificationSupport());
const loading = ref<boolean>(true);
const saving = ref<boolean>(false);
const enabled = ref<boolean>(false);
const permissionDenied = ref<boolean>(isPushNotificationPermissionDenied());

function getErrorMessage(error: unknown, fallback: string): string {
    if (error && typeof error === 'object' && 'message' in error && typeof (error as { message: unknown }).message === 'string') {
        return (error as { message: string }).message;
    }

    return fallback;
}

function reload(): void {
    if (support.value !== 'supported') {
        loading.value = false;
        return;
    }

    loading.value = true;

    isPushNotificationEnabled().then(result => {
        enabled.value = result;
        loading.value = false;
    }).catch(error => {
        logger.error('failed to check push notifications', error);
        enabled.value = false;
        loading.value = false;
    });
}

function onToggleChanged(value: boolean): void {
    if (saving.value || value === enabled.value) {
        return;
    }

    saving.value = true;

    const action = value ? enablePushNotification() : disablePushNotification();

    action.then(() => {
        saving.value = false;
        enabled.value = value;
        permissionDenied.value = false;

        if (value) {
            showToast('Notifications are on');
        }
    }).catch(error => {
        saving.value = false;
        enabled.value = !value;
        permissionDenied.value = isPushNotificationPermissionDenied();
        logger.error('failed to change push notifications', error);
        showToast(getErrorMessage(error, value ? 'Unable to turn on notifications' : 'Unable to turn off notifications'), 4000);
    });
}

function sendTest(): void {
    saving.value = true;

    sendTestPushNotification().then(() => {
        saving.value = false;
        showToast('Test notification sent');
    }).catch(error => {
        saving.value = false;
        logger.error('failed to send test push notification', error);
        showToast(getErrorMessage(error, 'Unable to send the test notification'), 4000);
    });
}

function onPageAfterIn(): void {
    reload();
}
</script>
