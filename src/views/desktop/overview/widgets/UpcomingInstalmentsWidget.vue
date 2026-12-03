<template>
    <v-card class="overview-widget upcoming-instalments-widget h-100" :class="{ disabled: loading || loadingPlans }">
        <template #title>
            <overview-widget-header :title="title || tt('Upcoming Instalments')" :icon="mdiCalendarClockOutline">
                <router-link class="text-body-medium upcoming-instalments-widget__all" to="/transaction/instalments">{{ tt('See all') }}</router-link>
            </overview-widget-header>
        </template>

        <v-card-text class="overview-widget__body">
            <template v-if="loadingPlans && !upcomingPayments.length">
                <v-skeleton-loader class="skeleton-no-margin my-3" type="text" :loading="true" :key="index" v-for="index in 3"></v-skeleton-loader>
            </template>

            <div class="overview-widget__caption py-4" v-else-if="!upcomingPayments.length">
                {{ tt('No upcoming instalment payments') }}
            </div>

            <div class="upcoming-instalments-widget__row" :key="payment.key" v-for="payment in upcomingPayments">
                <div class="upcoming-instalments-widget__date">
                    <span class="upcoming-instalments-widget__month">{{ payment.shortMonth }}</span>
                    <span class="upcoming-instalments-widget__day genkin-display">{{ payment.day }}</span>
                </div>
                <div class="upcoming-instalments-widget__text">
                    <span class="text-truncate font-weight-medium">{{ payment.planName }}</span>
                    <span class="text-truncate overview-widget__caption text-body-small">
                        {{ tt('format.misc.instalmentPositionShort', { number: payment.instalmentNumber, count: payment.instalmentCount }) }}<span v-if="payment.accountName"> · {{ payment.accountName }}</span>
                    </span>
                </div>
                <span class="overview-widget__amount text-expense font-weight-bold text-no-wrap">{{ showAmountInHomePage ? formatAmount(payment.amount, payment.currency) : '***' }}</span>
            </div>

            <div class="upcoming-instalments-widget__total overview-widget__caption" v-if="activePlanItems.length">
                <span>{{ tt('Still to Pay') }}</span>
                <span class="font-weight-bold">{{ showAmountInHomePage ? remainingTotalText : '***' }}</span>
            </div>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

import { computed, onMounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useInstalmentListPageBase } from '@/views/base/transactions/InstalmentListPageBase.ts';

import { useSettingsStore } from '@/stores/setting.ts';

import { parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';
import logger from '@/lib/logger.ts';

import {
    mdiCalendarClockOutline
} from '@mdi/js';

// Genkin (fork addition): the next instalment payments due, on the overview
const props = defineProps<{
    loading?: boolean;
    editing?: boolean;
    title?: string;
    itemCount?: number;
}>();

interface UpcomingPaymentItem {
    readonly key: string;
    readonly planName: string;
    readonly instalmentNumber: number;
    readonly instalmentCount: number;
    readonly shortMonth: string;
    readonly day: string;
    readonly amount: number;
    readonly currency: string;
    readonly accountName: string;
}

const { tt, formatDateTimeToGregorianLikeShortMonth } = useI18n();
const settingsStore = useSettingsStore();

const {
    loading: loadingPlans,
    activePlanItems,
    remainingTotalText,
    upcomingPaymentMonths,
    formatAmount,
    reload
} = useInstalmentListPageBase();

const showAmountInHomePage = computed<boolean>(() => settingsStore.appSettings.showAmountInHomePage);

const upcomingPayments = computed<UpcomingPaymentItem[]>(() => {
    const items: UpcomingPaymentItem[] = [];
    const maxCount = props.itemCount && props.itemCount > 0 ? props.itemCount : 4;

    for (const month of upcomingPaymentMonths.value) {
        for (const payment of month.payments) {
            if (items.length >= maxCount) {
                return items;
            }

            const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(payment.time, payment.utcOffset);

            items.push({
                key: payment.key,
                planName: payment.planName,
                instalmentNumber: payment.instalmentNumber,
                instalmentCount: payment.instalmentCount,
                shortMonth: formatDateTimeToGregorianLikeShortMonth(dateTime).toUpperCase(),
                day: dateTime.getGregorianCalendarDay().toString(),
                amount: payment.amount,
                currency: payment.currency,
                accountName: payment.accountName
            });
        }
    }

    return items;
});

onMounted(() => {
    reload().catch(error => {
        logger.warn('failed to load instalment plans for the overview', error);
    });
});
</script>

<style>
.upcoming-instalments-widget__all {
    flex: 0 0 auto;
    color: rgb(var(--v-theme-primary)) !important;
    text-decoration: none;
}

.upcoming-instalments-widget__row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px 0;
    border-bottom: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
}

.upcoming-instalments-widget__date {
    flex: 0 0 auto;
    width: 46px;
    height: 46px;
    border-radius: 12px;
    background: rgba(var(--v-theme-primary), 0.1);
    color: rgb(var(--v-theme-primary));
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    line-height: 1;
}

.upcoming-instalments-widget__month {
    font-size: 10px;
    font-weight: 700;
}

.upcoming-instalments-widget__day {
    font-size: 19px;
}

.upcoming-instalments-widget__text {
    flex: 1 1 auto;
    min-width: 0;
    display: flex;
    flex-direction: column;
}

.upcoming-instalments-widget__total {
    display: flex;
    justify-content: space-between;
    padding-top: 10px;
}
</style>
