<template>
    <div class="genkin-section">
        <div class="genkin-section__header">
            <span class="genkin-section__title">{{ title || tt('Due Soon') }}</span>
        </div>

        <div class="genkin-card" :class="{ 'skeleton-text': loadingItems && !dueSoonItems.length }">
            <div class="genkin-instalment-row" v-if="loadingItems && !dueSoonItems.length">
                <div class="genkin-instalment-row__date"><span>MON</span><span class="genkin-display">1</span></div>
                <div class="genkin-instalment-row__text"><span>Scheduled transaction</span><small>Tomorrow · Account</small></div>
                <span class="genkin-instalment-row__amount">0.00 USD</span>
            </div>

            <div class="genkin-card__empty" v-else-if="!dueSoonItems.length">
                {{ tt('format.misc.dueSoonNothing', { days: currentDaysAhead }) }}
            </div>

            <f7-link class="genkin-instalment-row" :href="getItemLink(item)"
                     :key="item.key" v-for="item in dueSoonItems">
                <div class="genkin-instalment-row__date">
                    <span>{{ item.shortMonth }}</span>
                    <span class="genkin-display">{{ item.day }}</span>
                </div>
                <div class="genkin-instalment-row__text">
                    <span>{{ item.name }}</span>
                    <small>
                        <span class="due-soon-label" :class="{ 'due-soon-label--near': item.daysUntil <= 1 }">{{ item.dueLabel }}</span><template v-if="item.detail"> · {{ item.detail }}</template>
                    </small>
                </div>
                <span class="genkin-instalment-row__amount" :class="item.amountClass">{{ showAmountInHomePage ? item.amountText : '***' }}</span>
            </f7-link>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, watch, onMounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import {
    type DueSoonItem,
    DueSoonItemKind,
    DUE_SOON_DEFAULT_DAYS_AHEAD,
    useDueSoonWidgetBase
} from '@/views/base/overview/DueSoonWidgetBase.ts';

import { useSettingsStore } from '@/stores/setting.ts';

import logger from '@/lib/logger.ts';

// Genkin (fork addition): scheduled transactions and instalment payments due in the next few days, on the phone home screen
const props = defineProps<{
    loading: boolean;
    title?: string;
    daysAhead?: number;
    itemCount?: number;
}>();

const { tt } = useI18n();
const settingsStore = useSettingsStore();

const {
    loading: loadingItems,
    getDueSoonItems,
    reload
} = useDueSoonWidgetBase();

const showAmountInHomePage = computed<boolean>(() => settingsStore.appSettings.showAmountInHomePage);
const currentDaysAhead = computed<number>(() => props.daysAhead && props.daysAhead > 0 ? props.daysAhead : DUE_SOON_DEFAULT_DAYS_AHEAD);
const dueSoonItems = computed<DueSoonItem[]>(() => getDueSoonItems(currentDaysAhead.value, props.itemCount && props.itemCount > 0 ? props.itemCount : 4));

function getItemLink(item: DueSoonItem): string {
    return item.kind === DueSoonItemKind.Instalment ? '/transaction/instalments' : '/schedule/list';
}

function load(): void {
    reload(currentDaysAhead.value).catch(error => {
        logger.warn('failed to load the due soon card', error);
    });
}

watch(currentDaysAhead, () => load());

onMounted(() => load());
</script>

<style>
.due-soon-label--near {
    color: var(--f7-theme-color);
    font-weight: 600;
}
</style>
