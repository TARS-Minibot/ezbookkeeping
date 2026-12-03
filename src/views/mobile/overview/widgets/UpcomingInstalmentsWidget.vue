<template>
    <div class="genkin-section">
        <div class="genkin-section__header">
            <span class="genkin-section__title">{{ title || tt('Upcoming Instalments') }}</span>
            <f7-link class="genkin-section__more" href="/transaction/instalments">{{ tt('See all') }}</f7-link>
        </div>

        <div class="genkin-card" :class="{ 'skeleton-text': loadingPlans && !upcomingPayments.length }">
            <div class="genkin-instalment-row" v-if="loadingPlans && !upcomingPayments.length">
                <div class="genkin-instalment-row__date"><span>MON</span><span class="genkin-display">1</span></div>
                <div class="genkin-instalment-row__text"><span>Instalment plan</span><small>Payment 1 of 12</small></div>
                <span class="genkin-instalment-row__amount">0.00 USD</span>
            </div>

            <div class="genkin-card__empty" v-else-if="!upcomingPayments.length">
                {{ tt('No upcoming instalment payments') }}
            </div>

            <f7-link class="genkin-instalment-row" href="/transaction/instalments"
                     :key="payment.key" v-for="payment in upcomingPayments">
                <div class="genkin-instalment-row__date">
                    <span>{{ payment.shortMonth }}</span>
                    <span class="genkin-display">{{ payment.day }}</span>
                </div>
                <div class="genkin-instalment-row__text">
                    <span>{{ payment.planName }}</span>
                    <small>
                        {{ tt('format.misc.instalmentPositionShort', { number: payment.instalmentNumber, count: payment.instalmentCount }) }}<template v-if="payment.accountName"> · {{ payment.accountName }}</template>
                    </small>
                </div>
                <span class="genkin-instalment-row__amount text-expense">{{ showAmountInHomePage ? formatAmount(payment.amount, payment.currency) : '***' }}</span>
            </f7-link>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useInstalmentListPageBase } from '@/views/base/transactions/InstalmentListPageBase.ts';

import { useSettingsStore } from '@/stores/setting.ts';

import { parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';
import logger from '@/lib/logger.ts';

// Genkin (fork addition): the next instalment payments due, on the phone home screen
const props = defineProps<{
    loading: boolean;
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
    upcomingPaymentMonths,
    formatAmount,
    reload
} = useInstalmentListPageBase();

const showAmountInHomePage = computed<boolean>(() => settingsStore.appSettings.showAmountInHomePage);

const upcomingPayments = computed<UpcomingPaymentItem[]>(() => {
    const items: UpcomingPaymentItem[] = [];
    const maxCount = props.itemCount && props.itemCount > 0 ? props.itemCount : 2;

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
        logger.warn('failed to load instalment plans for the home screen', error);
    });
});
</script>

<style>
.genkin-instalment-row.link {
    display: flex;
    align-items: center;
    justify-content: flex-start;
    gap: 12px;
    padding: 12px 0;
    color: var(--f7-text-color);
    text-align: start;
}

.genkin-card > .genkin-instalment-row + .genkin-instalment-row {
    border-top: 1px solid var(--genkin-row-line-color, #efeae1);
}

.genkin-instalment-row__date {
    flex: 0 0 auto;
    width: 44px;
    height: 44px;
    border-radius: 12px;
    background: rgba(var(--ebk-primary-color), 0.12);
    color: var(--f7-theme-color);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    line-height: 1;
}

.genkin-instalment-row__date > span:first-child {
    font-size: 10px;
    font-weight: 700;
}

.genkin-instalment-row__date > span:last-child {
    font-size: 18px;
}

.genkin-instalment-row__text {
    flex: 1 1 auto;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
}

.genkin-instalment-row__text > span,
.genkin-instalment-row__text > small {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.genkin-instalment-row__text > span {
    font-size: 14px;
    font-weight: 500;
}

.genkin-instalment-row__text > small {
    font-size: 12px;
    opacity: 0.7;
}

.genkin-instalment-row__amount {
    flex: 0 0 auto;
    font-size: 15px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
}
</style>
