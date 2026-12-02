<template>
    <v-row class="match-height">
        <v-col cols="12">
            <v-card>
                <template #title>
                    <div class="title-and-toolbar d-flex align-center">
                        <span>{{ tt('Upcoming Instalments') }}</span>
                        <v-btn density="compact" color="default" variant="text" class="ms-2"
                               :aria-label="tt('Refresh')" :icon="true" :disabled="loading || updating"
                               :loading="loading" @click="reloadPage(true)">
                            <template #loader>
                                <v-progress-circular indeterminate size="20"/>
                            </template>
                            <v-icon :icon="mdiRefresh" size="24" />
                            <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                        </v-btn>
                        <v-spacer/>
                        <v-switch class="flex-grow-0" color="primary" density="compact" hide-details
                                  :disabled="loading || updating"
                                  :label="tt('Show Finished Plans')"
                                  v-model="showFinishedPlans" />
                    </div>
                </template>

                <v-card-text>
                    <div class="d-flex flex-wrap ga-6">
                        <div>
                            <div class="text-body-medium text-medium-emphasis">{{ tt('Still to Pay') }}</div>
                            <div class="text-h5 font-weight-bold text-expense">
                                <v-skeleton-loader class="skeleton-no-margin" type="text" width="140" :loading="true" v-if="loading && !allPlans.length"></v-skeleton-loader>
                                <span v-else>{{ remainingTotalText }}</span>
                            </div>
                        </div>
                        <div>
                            <div class="text-body-medium text-medium-emphasis">{{ tt('Active Plans') }}</div>
                            <div class="text-h5 font-weight-bold">{{ activePlanItems.length }}</div>
                        </div>
                        <div v-if="activePlanItems.length && activePlanItems[0]?.nextPayment">
                            <div class="text-body-medium text-medium-emphasis">{{ tt('Next Payment') }}</div>
                            <div class="text-h6 font-weight-bold">{{ getNextPaymentShortText(activePlanItems[0]!) }}</div>
                        </div>
                    </div>
                </v-card-text>
            </v-card>
        </v-col>

        <v-col cols="12" lg="7">
            <v-card>
                <template #title>
                    <span>{{ tt('Upcoming Payments') }}</span>
                </template>
                <v-card-text v-if="!loading && !upcomingPaymentMonths.length">
                    <div class="text-body-medium text-medium-emphasis">{{ tt('No upcoming instalment payments') }}</div>
                </v-card-text>
                <v-table class="instalment-payment-table" density="comfortable" v-else>
                    <template v-for="month in upcomingPaymentMonths" :key="month.yearMonth">
                        <tbody>
                            <tr class="instalment-month-row">
                                <td colspan="3" class="font-weight-bold">{{ month.displayName }}</td>
                                <td class="text-right font-weight-bold">{{ month.totalAmountText }}</td>
                            </tr>
                            <tr :key="payment.key" v-for="payment in month.payments">
                                <td class="text-no-wrap">{{ payment.displayDate }}</td>
                                <td>
                                    <div>{{ payment.planName }}</div>
                                    <div class="text-body-small text-medium-emphasis">
                                        {{ tt('format.misc.instalmentPositionShort', { number: payment.instalmentNumber, count: payment.instalmentCount }) }}<span v-if="payment.accountName"> · {{ payment.accountName }}</span>
                                    </div>
                                </td>
                                <td>
                                    <v-chip size="small" variant="tonal" :color="payment.posted ? 'primary' : 'default'">
                                        {{ payment.posted ? tt('Already Added') : tt('Added on Due Date') }}
                                    </v-chip>
                                </td>
                                <td class="text-right text-no-wrap text-expense">{{ formatAmount(payment.amount, payment.currency) }}</td>
                            </tr>
                        </tbody>
                    </template>
                </v-table>
            </v-card>
        </v-col>

        <v-col cols="12" lg="5">
            <v-card>
                <template #title>
                    <span>{{ tt('Instalment Plans') }}</span>
                </template>
                <v-card-text v-if="!loading && !displayPlanItems.length">
                    <div class="text-body-medium text-medium-emphasis">{{ tt('No instalment plans yet. Turn on "Pay in Instalments" when adding an expense to create one.') }}</div>
                </v-card-text>
                <v-list class="py-0" v-else>
                    <template :key="item.planId" v-for="(item, index) in displayPlanItems">
                        <v-divider v-if="index > 0"/>
                        <v-list-item class="py-3">
                            <div class="d-flex align-center">
                                <span class="text-body-large font-weight-bold">{{ item.name }}</span>
                                <v-chip class="ms-2" size="x-small" variant="tonal" color="success" v-if="item.status === 'completed'">{{ tt('Completed') }}</v-chip>
                                <v-chip class="ms-2" size="x-small" variant="tonal" color="success" v-if="item.status === 'settled'">{{ tt('Settled early') }}</v-chip>
                                <v-spacer/>
                                <span class="text-body-medium text-no-wrap">{{ formatAmount(item.totalAmount, item.currency) }}</span>
                            </div>
                            <div class="text-body-small text-medium-emphasis mt-1">
                                {{ item.accountName }}<span v-if="item.accountName"> · </span>{{ item.frequencyName }} · {{ item.postingModeName }}
                            </div>
                            <v-progress-linear class="mt-2" rounded height="6"
                                               :color="item.status === 'active' ? 'primary' : 'success'"
                                               :model-value="item.progressPercent" />
                            <div class="text-body-medium mt-2">{{ getPlanProgressText(item) }}</div>
                            <div class="text-body-small text-medium-emphasis" v-if="item.nextPayment">{{ getNextPaymentText(item) }}</div>
                            <div class="d-flex flex-wrap ga-2 mt-2">
                                <v-btn size="small" color="primary" variant="flat"
                                       :disabled="loading || updating"
                                       v-if="item.status === 'active'"
                                       @click="settlePlan(item)">{{ tt('Settle in Full') }}</v-btn>
                                <v-btn size="small" color="default" variant="tonal"
                                       :disabled="loading || updating"
                                       v-if="item.firstTransactionId"
                                       @click="openTransaction(item.firstTransactionId)">{{ tt('View First Payment') }}</v-btn>
                                <v-btn size="small" color="error" variant="tonal"
                                       :disabled="loading || updating"
                                       @click="deletePlan(item)">{{ tt('Delete Whole Plan') }}</v-btn>
                            </div>
                        </v-list-item>
                    </template>
                </v-list>
            </v-card>
        </v-col>
    </v-row>

    <edit-dialog ref="editDialog" :type="TransactionEditPageType.Transaction" />
    <instalment-settle-dialog ref="instalmentSettleDialog"/>
    <confirm-dialog ref="confirmDialog"/>
</template>

<script setup lang="ts">
import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import EditDialog from '@/views/desktop/transactions/list/dialogs/EditDialog.vue';
import InstalmentSettleDialog from '@/views/desktop/transactions/list/dialogs/InstalmentSettleDialog.vue';
import { TransactionEditPageType } from '@/views/base/transactions/TransactionEditPageBase.ts';
import { type InstalmentPlanListItem, useInstalmentListPageBase } from '@/views/base/transactions/InstalmentListPageBase.ts';

import { ref, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTransactionInstalmentsStore } from '@/stores/transactionInstalment.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { generateRandomUUID } from '@/lib/misc.ts';

import { mdiRefresh } from '@mdi/js';

type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;
type EditDialogType = InstanceType<typeof EditDialog>;
type InstalmentSettleDialogType = InstanceType<typeof InstalmentSettleDialog>;

const { tt } = useI18n();

const transactionInstalmentsStore = useTransactionInstalmentsStore();
const desktopPageStore = useDesktopPageStore();

const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');
const editDialog = useTemplateRef<EditDialogType>('editDialog');
const instalmentSettleDialog = useTemplateRef<InstalmentSettleDialogType>('instalmentSettleDialog');

const {
    loading,
    showFinishedPlans,
    allPlans,
    activePlanItems,
    displayPlanItems,
    remainingTotalText,
    upcomingPaymentMonths,
    formatAmount,
    getRemainingAmountOfPlanAfter,
    getPlanProgressText,
    getNextPaymentText,
    getNextPaymentShortText,
    reload
} = useInstalmentListPageBase();

const updating = ref<boolean>(false);

function reloadPage(force: boolean): void {
    reload().then(() => {
        if (force) {
            desktopPageStore.addToast(tt('Data has been updated'));
        }
    }).catch(error => {
        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function openTransaction(transactionId: string): void {
    editDialog.value?.open({
        id: transactionId
    }).then(result => {
        if (result && result.message) {
            desktopPageStore.addToast(result.message);
        }

        reloadPage(false);
    }).catch(error => {
        if (error) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function settlePlan(item: InstalmentPlanListItem): void {
    instalmentSettleDialog.value?.open({
        currency: item.currency,
        getRemainingAmountAfter: (unixTime: number) => getRemainingAmountOfPlanAfter(item.planId, unixTime)
    }).then(result => {
        updating.value = true;

        transactionInstalmentsStore.settleInstalmentPlan({
            planId: item.planId,
            time: result.time,
            utcOffset: result.utcOffset,
            amount: result.amount,
            clientSessionId: generateRandomUUID()
        }).then(() => {
            updating.value = false;
            desktopPageStore.addToast(tt('You have settled this instalment plan'));
            reloadPage(false);
        }).catch(error => {
            updating.value = false;

            if (!error.processed) {
                desktopPageStore.addErrorToast(error);
            }
        });
    }).catch(() => {
        // the dialog was cancelled
    });
}

function deletePlan(item: InstalmentPlanListItem): void {
    confirmDialog.value?.open('Are you sure you want to delete all payments of this instalment plan?', { color: 'error' }).then(() => {
        updating.value = true;

        transactionInstalmentsStore.deleteInstalmentPlan({ planId: item.planId }).then(() => {
            updating.value = false;
            desktopPageStore.addToast(tt('You have deleted this instalment plan'));
            reloadPage(false);
        }).catch(error => {
            updating.value = false;

            if (!error.processed) {
                desktopPageStore.addErrorToast(error);
            }
        });
    });
}

reloadPage(false);
</script>

<style>
.instalment-payment-table .instalment-month-row > td {
    background-color: rgba(var(--v-theme-on-surface), 0.04);
}
</style>
