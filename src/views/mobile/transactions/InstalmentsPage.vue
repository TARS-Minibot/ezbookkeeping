<template>
    <f7-page ptr @ptr:refresh="reloadPage" @page:afterin="onPageAfterIn">
        <f7-navbar :title="tt('Upcoming Instalments')" :back-link="tt('Back')"></f7-navbar>

        <f7-list strong inset dividers class="margin-top">
            <f7-list-item :title="tt('Still to Pay')">
                <template #after>
                    <span class="text-expense" style="font-weight: bold" v-if="!loading || allPlans.length">{{ remainingTotalText }}</span>
                </template>
            </f7-list-item>
            <f7-list-item :title="tt('Active Plans')" :after="activePlanItems.length.toString()"></f7-list-item>
            <f7-list-item :title="tt('Next Payment')" :footer="getNextPaymentShortText(activePlanItems[0]!)"
                          v-if="activePlanItems.length && activePlanItems[0]?.nextPayment">
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Upcoming Payments') }}</f7-block-title>
        <f7-list strong inset dividers v-if="!loading && !upcomingPaymentMonths.length">
            <f7-list-item :title="tt('No upcoming instalment payments')"></f7-list-item>
        </f7-list>
        <template :key="month.yearMonth" v-for="month in upcomingPaymentMonths">
            <f7-list strong inset dividers class="margin-vertical-half">
                <f7-list-item group-title>
                    <div class="display-flex justify-content-space-between" style="width: 100%">
                        <span>{{ month.displayName }}</span>
                        <span>{{ month.totalAmountText }}</span>
                    </div>
                </f7-list-item>
                <f7-list-item :key="payment.key" v-for="payment in month.payments"
                              :footer="`${payment.displayDate} · ${payment.posted ? tt('Already Added') : tt('Added on Due Date')}`">
                    <template #title>
                        <div style="white-space: normal">{{ payment.planName }}</div>
                        <div class="text-color-gray" style="white-space: normal; font-size: 13px">
                            {{ tt('format.misc.instalmentPositionShort', { number: payment.instalmentNumber, count: payment.instalmentCount }) }}<span v-if="payment.accountName"> · {{ payment.accountName }}</span>
                        </div>
                    </template>
                    <template #after>
                        <span class="text-expense">{{ formatAmount(payment.amount, payment.currency) }}</span>
                    </template>
                </f7-list-item>
            </f7-list>
        </template>

        <f7-block-title class="display-flex justify-content-space-between">
            <span>{{ tt('Instalment Plans') }}</span>
        </f7-block-title>
        <f7-list strong inset dividers>
            <f7-list-item :title="tt('Show Finished Plans')">
                <template #after>
                    <f7-toggle :checked="showFinishedPlans" @toggle:change="showFinishedPlans = $event"></f7-toggle>
                </template>
            </f7-list-item>
            <f7-list-item v-if="!loading && !displayPlanItems.length">
                <template #title>
                    <div style="white-space: normal">{{ tt('No instalment plans yet. Turn on "Pay in Instalments" when adding an expense to create one.') }}</div>
                </template>
            </f7-list-item>
            <f7-list-item :key="item.planId" v-for="item in displayPlanItems"
                          :link="item.firstTransactionId ? `/transaction/detail?id=${item.firstTransactionId}` : undefined">
                <template #title>
                    <div style="white-space: normal; font-weight: bold">{{ item.name }}</div>
                    <div class="text-color-gray" style="white-space: normal; font-size: 13px">
                        {{ item.accountName }}<span v-if="item.accountName"> · </span>{{ item.frequencyName }} · {{ item.postingModeName }}
                    </div>
                    <f7-progressbar class="margin-vertical-half" :progress="item.progressPercent" :color="item.status === 'active' ? undefined : 'green'"></f7-progressbar>
                    <div style="white-space: normal; font-size: 14px">{{ getPlanProgressText(item) }}</div>
                    <div class="text-color-gray" style="white-space: normal; font-size: 13px" v-if="item.nextPayment">{{ getNextPaymentText(item) }}</div>
                </template>
                <template #after>
                    <span>{{ formatAmount(item.totalAmount, item.currency) }}</span>
                </template>
            </f7-list-item>
        </f7-list>
        <f7-block class="text-color-gray" style="font-size: 13px" v-if="displayPlanItems.length">
            {{ tt('Open a plan to settle it in full or delete it.') }}
        </f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import { useInstalmentListPageBase } from '@/views/base/transactions/InstalmentListPageBase.ts';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';

const { tt } = useI18n();
const { showToast } = useI18nUIComponents();

const {
    loading,
    showFinishedPlans,
    allPlans,
    activePlanItems,
    displayPlanItems,
    remainingTotalText,
    upcomingPaymentMonths,
    formatAmount,
    getPlanProgressText,
    getNextPaymentText,
    getNextPaymentShortText,
    reload
} = useInstalmentListPageBase();

function reloadPage(done?: () => void): void {
    const force = !!done;

    reload().then(() => {
        done?.();

        if (force) {
            showToast('Data has been updated');
        }
    }).catch(error => {
        done?.();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function onPageAfterIn(): void {
    // a plan may have been settled or deleted on the transaction page
    reloadPage();
}
</script>
