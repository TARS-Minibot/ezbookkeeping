<template>
    <v-card class="overview-widget due-soon-widget h-100" :class="{ disabled: loading || loadingItems }">
        <template #title>
            <overview-widget-header :title="title || tt('Due Soon')" :icon="mdiBellRingOutline" />
        </template>

        <v-card-text class="overview-widget__body">
            <template v-if="loadingItems && !dueSoonItems.length">
                <v-skeleton-loader class="skeleton-no-margin my-3" type="text" :loading="true" :key="index" v-for="index in 3"></v-skeleton-loader>
            </template>

            <div class="overview-widget__caption py-4" v-else-if="!dueSoonItems.length">
                {{ tt('format.misc.dueSoonNothing', { days: currentDaysAhead }) }}
            </div>

            <router-link class="upcoming-instalments-widget__row due-soon-widget__row" :to="getItemLink(item)"
                         :key="item.key" v-for="item in dueSoonItems">
                <div class="upcoming-instalments-widget__date">
                    <span class="upcoming-instalments-widget__month">{{ item.shortMonth }}</span>
                    <span class="upcoming-instalments-widget__day genkin-display">{{ item.day }}</span>
                </div>
                <div class="upcoming-instalments-widget__text">
                    <span class="text-truncate font-weight-medium">{{ item.name }}</span>
                    <span class="text-truncate overview-widget__caption text-body-small">
                        <span :class="{ 'due-soon-widget__label--near': item.daysUntil <= 1 }">{{ item.dueLabel }}</span><span v-if="item.detail"> · {{ item.detail }}</span>
                    </span>
                </div>
                <span class="overview-widget__amount font-weight-bold text-no-wrap" :class="item.amountClass">{{ showAmountInHomePage ? item.amountText : '***' }}</span>
            </router-link>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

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

import {
    mdiBellRingOutline
} from '@mdi/js';

// Genkin (fork addition): scheduled transactions and instalment payments due in the next few days, on the overview
const props = defineProps<{
    loading?: boolean;
    editing?: boolean;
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
const dueSoonItems = computed<DueSoonItem[]>(() => getDueSoonItems(currentDaysAhead.value, props.itemCount && props.itemCount > 0 ? props.itemCount : 5));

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
.due-soon-widget__row {
    color: inherit;
    text-decoration: none;
}

.due-soon-widget__label--near {
    color: rgb(var(--v-theme-primary));
    font-weight: 600;
}
</style>
