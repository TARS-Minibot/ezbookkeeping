<template>
    <v-dialog persistent min-width="360" max-width="560" width="auto" v-model="showState">
        <v-card class="dialog-layout-card">
            <v-toolbar color="primary">
                <v-toolbar-title>{{ tt('Settle in Full') }}</v-toolbar-title>
            </v-toolbar>
            <v-card-text class="pa-4">
                <v-row>
                    <v-col cols="12">
                        <date-time-select
                            :label="tt('Settlement Date')"
                            :timezone-utc-offset="utcOffset"
                            :model-value="settleTime"
                            @update:model-value="updateSettleTime" />
                    </v-col>
                    <v-col cols="12">
                        <amount-input class="font-weight-bold"
                                      color="expense"
                                      :currency="currency"
                                      :show-currency="true"
                                      :persistent-placeholder="true"
                                      :label="tt('Settlement Amount')"
                                      :placeholder="tt('Settlement Amount')"
                                      v-model="amount"
                                      @update:model-value="amountEdited = true" />
                    </v-col>
                    <v-col cols="12">
                        <div class="text-body-medium text-medium-emphasis" v-if="remainingCount > 0">
                            {{ tt('format.misc.instalmentSettleTip', { count: remainingCount }) }}
                        </div>
                        <div class="text-body-medium text-error" v-else>
                            {{ tt('error.there are no instalments left to settle after this date') }}
                        </div>
                    </v-col>
                </v-row>
            </v-card-text>
            <v-card-actions class="px-4 pb-4">
                <v-spacer></v-spacer>
                <v-btn color="gray" @click="cancel">{{ tt('Cancel') }}</v-btn>
                <v-btn color="primary" :disabled="remainingCount < 1 || amount <= 0" @click="confirm">{{ tt('Settle') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';

import { getCurrentUnixTime, getTimezoneOffsetMinutes } from '@/lib/datetime.ts';

export interface InstalmentSettleDialogResult {
    readonly time: number;
    readonly utcOffset: number;
    readonly amount: number;
}

type RemainingAmountGetter = (unixTime: number) => { amount: number, count: number };

const { tt } = useI18n();

const settingsStore = useSettingsStore();

const showState = ref<boolean>(false);
const currency = ref<string>('');
const settleTime = ref<number>(0);
const utcOffset = ref<number>(0);
const amount = ref<number>(0);
const amountEdited = ref<boolean>(false);
const remainingCount = ref<number>(0);

let getRemainingAmountAfter: RemainingAmountGetter | null = null;
let resolveFunc: ((value: InstalmentSettleDialogResult) => void) | null = null;
let rejectFunc: ((reason?: unknown) => void) | null = null;

function updateRemaining(): void {
    if (!getRemainingAmountAfter) {
        return;
    }

    const remaining = getRemainingAmountAfter(settleTime.value);
    remainingCount.value = remaining.count;

    if (!amountEdited.value) {
        amount.value = remaining.amount;
    }
}

function updateSettleTime(newTime: number): void {
    settleTime.value = newTime;
    utcOffset.value = getTimezoneOffsetMinutes(newTime, settingsStore.appSettings.timeZone);
    updateRemaining();
}

function open(options: { currency: string, getRemainingAmountAfter: RemainingAmountGetter }): Promise<InstalmentSettleDialogResult> {
    currency.value = options.currency;
    getRemainingAmountAfter = options.getRemainingAmountAfter;
    amountEdited.value = false;
    updateSettleTime(getCurrentUnixTime());
    showState.value = true;

    return new Promise((resolve, reject) => {
        resolveFunc = resolve;
        rejectFunc = reject;
    });
}

function confirm(): void {
    showState.value = false;
    resolveFunc?.({
        time: settleTime.value,
        utcOffset: utcOffset.value,
        amount: amount.value
    });
}

function cancel(): void {
    showState.value = false;
    rejectFunc?.();
}

defineExpose({
    open
});
</script>
