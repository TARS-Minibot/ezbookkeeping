<template>
    <!-- fork addition: tick the past dates of a schedule to add as transactions when it is saved -->
    <f7-sheet swipe-to-close swipe-handler=".swipe-handler" class="scheduled-past-dates-sheet"
              style="height: auto" :opened="show" @sheet:open="onSheetOpen" @sheet:closed="onSheetClosed">
        <f7-toolbar class="toolbar-with-swipe-handler">
            <div class="swipe-handler"></div>
            <div class="left">
                <f7-link sheet-close icon-f7="xmark" :aria-label="tt('Close')"></f7-link>
            </div>
            <div class="right">
                <f7-button round fill icon-f7="checkmark_alt" :aria-label="fromRow ? tt('Done') : tt('Save and Add Selected')" @click="confirm"></f7-button>
            </div>
        </f7-toolbar>
        <f7-page-content class="margin-top">
            <f7-block class="no-margin-vertical">
                <div class="scheduled-past-dates-title">{{ tt('Add Past Transactions?') }}</div>
                <p class="scheduled-past-dates-hint">{{ tt('These dates of the schedule are already in the past. Tick the ones to add as transactions now, and untick any you have already recorded yourself.') }}</p>
                <p class="scheduled-past-dates-hint" v-if="tooMany">{{ tt('Only the first 400 past dates are shown. Choose a later start date to see the rest.') }}</p>
            </f7-block>
            <f7-list dividers class="no-margin-vertical">
                <f7-list-item :title="tt('format.misc.schedulePastDatesTitle', { count: items.length })"
                              :after="tt('format.misc.schedulePastDatesSelected', { count: ticked.length })">
                </f7-list-item>
                <f7-list-item link="#" no-chevron :title="ticked.length === items.length ? tt('Select None') : tt('Select All')" @click="toggleAll"></f7-list-item>
            </f7-list>
            <div class="scheduled-past-dates-list-container">
                <f7-list dividers class="no-margin-top">
                    <f7-list-item checkbox
                                  :key="item.unixTime"
                                  :value="item.unixTime"
                                  :checked="isTicked(item.unixTime)"
                                  :title="item.displayDate"
                                  v-for="item in items"
                                  @change="toggle(item.unixTime)">
                    </f7-list-item>
                </f7-list>
            </div>
        </f7-page-content>
    </f7-sheet>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import type { ScheduledPastDateItem } from '@/views/base/transactions/ScheduledTransactionEndingBase.ts';

const props = defineProps<{
    show: boolean;
    items: ScheduledPastDateItem[];
    tooMany: boolean;
    initialTicked: number[];
    fromRow?: boolean; // true when opened from the "Past Dates" row, where confirming only keeps the ticks
}>();

const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'confirm', tickedTimes: number[]): void;
}>();

const { tt } = useI18n();

const ticked = ref<number[]>([]);

function isTicked(unixTime: number): boolean {
    return ticked.value.includes(unixTime);
}

function toggle(unixTime: number): void {
    if (isTicked(unixTime)) {
        ticked.value = ticked.value.filter(time => time !== unixTime);
    } else {
        ticked.value = [...ticked.value, unixTime];
    }
}

function toggleAll(): void {
    if (ticked.value.length === props.items.length) {
        ticked.value = [];
    } else {
        ticked.value = props.items.map(item => item.unixTime);
    }
}

function confirm(): void {
    const tickedTimes = props.items.map(item => item.unixTime).filter(time => isTicked(time));
    emit('confirm', tickedTimes);
    emit('update:show', false);
}

function onSheetOpen(): void {
    ticked.value = [...props.initialTicked];
}

function onSheetClosed(): void {
    emit('update:show', false);
}
</script>

<style>
.scheduled-past-dates-title {
    font-size: var(--f7-list-item-title-font-size, 17px);
    font-weight: bold;
}

.scheduled-past-dates-hint {
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color, gray);
}

.scheduled-past-dates-list-container {
    max-height: 45vh;
    overflow-y: auto;
}
</style>
