<template>
    <!-- fork addition: tick the past dates of a schedule to add as transactions when it is saved -->
    <v-dialog persistent min-width="360" max-width="520" width="auto" v-model="showState">
        <v-card class="dialog-layout-card">
            <v-toolbar color="primary">
                <v-toolbar-title>{{ tt('Add Past Transactions?') }}</v-toolbar-title>
            </v-toolbar>
            <v-card-text class="pa-4">
                <p class="text-body-medium mb-2">{{ tt('These dates of the schedule are already in the past. Tick the ones to add as transactions now, and untick any you have already recorded yourself.') }}</p>
                <p class="text-body-medium mb-2 text-warning" v-if="tooMany">{{ tt('Only the first 400 past dates are shown. Choose a later start date to see the rest.') }}</p>
                <div class="d-flex align-center mb-1">
                    <span class="text-body-medium">{{ tt('format.misc.schedulePastDatesTitle', { count: items.length }) }} · {{ tt('format.misc.schedulePastDatesSelected', { count: ticked.length }) }}</span>
                    <v-spacer></v-spacer>
                    <v-btn density="comfortable" variant="text" @click="toggleAll">{{ ticked.length === items.length ? tt('Select None') : tt('Select All') }}</v-btn>
                </div>
                <div class="scheduled-past-dates-list">
                    <v-checkbox density="compact" hide-details
                                :key="item.unixTime"
                                :label="item.displayDate"
                                :value="item.unixTime"
                                v-model="ticked"
                                v-for="item in items" />
                </div>
            </v-card-text>
            <v-card-actions class="px-4 pb-4">
                <v-spacer></v-spacer>
                <v-btn color="gray" @click="cancel">{{ tt('Cancel') }}</v-btn>
                <v-btn color="primary" @click="confirm">{{ fromRow ? tt('Done') : tt('Save and Add Selected') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import type { ScheduledPastDateItem } from '@/views/base/transactions/ScheduledTransactionEndingBase.ts';

const { tt } = useI18n();

const showState = ref<boolean>(false);
const items = ref<ScheduledPastDateItem[]>([]);
const tooMany = ref<boolean>(false);
const ticked = ref<number[]>([]);
const fromRow = ref<boolean>(false);

let resolveFunc: ((tickedTimes: number[]) => void) | null = null;
let rejectFunc: ((reason?: unknown) => void) | null = null;

// resolves with the ticked times (oldest first) when the user saves (or, from the "Past Dates" field, is done), rejects when the user cancels
function open(pastItems: ScheduledPastDateItem[], pastTooMany: boolean, initialTicked: number[], openedFromRow = false): Promise<number[]> {
    fromRow.value = openedFromRow;
    items.value = pastItems;
    tooMany.value = pastTooMany;
    ticked.value = [...initialTicked];
    showState.value = true;

    return new Promise((resolve, reject) => {
        resolveFunc = resolve;
        rejectFunc = reject;
    });
}

function toggleAll(): void {
    if (ticked.value.length === items.value.length) {
        ticked.value = [];
    } else {
        ticked.value = items.value.map(item => item.unixTime);
    }
}

function confirm(): void {
    const tickedTimes = items.value.map(item => item.unixTime).filter(time => ticked.value.includes(time));
    showState.value = false;
    resolveFunc?.(tickedTimes);
}

function cancel(): void {
    showState.value = false;
    rejectFunc?.();
}

defineExpose({
    open
});
</script>

<style>
.scheduled-past-dates-list {
    max-height: 320px;
    overflow-y: auto;
}
</style>
