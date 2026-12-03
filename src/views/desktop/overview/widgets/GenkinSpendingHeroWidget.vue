<template>
    <v-card class="overview-widget genkin-spending-hero h-100" :class="{ disabled: loading }">
        <div class="genkin-spending-hero__body">
            <div class="genkin-spending-hero__top">
                <div class="genkin-spending-hero__heading">
                    <span class="genkin-spending-hero__label">{{ title || (payCycleEnabled ? tt('Spent this pay cycle') : tt('Spent this month')) }}</span>
                    <span class="genkin-spending-hero__range">{{ currentDisplayDateTime }}</span>
                </div>
                <div class="d-flex align-center ga-2">
                    <span class="genkin-spending-hero__chip">{{ tt('format.misc.periodElapsedPercent', { percent: displayElapsedPercent }) }}</span>
                    <v-btn density="compact" variant="text" color="white" :icon="true"
                           :aria-label="showAmountInHomePage ? tt('Hide Amount') : tt('Show Amount')"
                           @click="showAmountInHomePage = !showAmountInHomePage">
                        <v-icon size="20" :icon="showAmountInHomePage ? mdiEyeOffOutline : mdiEyeOutline" />
                        <v-tooltip activator="parent">{{ showAmountInHomePage ? tt('Hide Amount') : tt('Show Amount') }}</v-tooltip>
                    </v-btn>
                </div>
            </div>

            <div class="genkin-spending-hero__amount genkin-display" v-if="!loading || currentDisplayExpenseAmount">
                {{ currentDisplayExpenseAmount !== '' ? currentDisplayExpenseAmount : tt('No data') }}
            </div>
            <v-skeleton-loader class="skeleton-no-margin genkin-spending-hero__skeleton" type="heading" width="260px" :loading="true"
                               v-else-if="loading && !currentDisplayExpenseAmount"></v-skeleton-loader>

            <div class="genkin-spending-hero__bar" role="img"
                 :aria-label="tt('format.misc.spendingVersusLastPeriod', { percent: displaySpentPercent, elapsed: displayElapsedPercent })">
                <div class="genkin-spending-hero__bar-fill" :style="{ width: `${spentPercentOfLastPeriod}%` }"></div>
                <div class="genkin-spending-hero__bar-tick" :style="{ left: `${currentMonthElapsedPercent * 100}%` }"></div>
            </div>

            <div class="genkin-spending-hero__facts">
                <span>{{ payCycleEnabled ? tt('Last pay cycle total') : tt('Last month total') }} <b>{{ displayLastPeriodExpense }}</b></span>
                <span>{{ tt('On track to spend') }} <b>{{ displayEstimatedExpense }}</b></span>
                <span>{{ tt('Received') }} <b class="genkin-spending-hero__income">{{ displayIncome }}</b></span>
                <router-link class="genkin-spending-hero__link" :to="currentDetailsUrl">{{ tt('View Details') }}</router-link>
            </div>
        </div>
    </v-card>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { usePeriodStatisticsWidgetBase } from '@/views/base/overview/PeriodStatisticsWidgetBase.ts';

import type { BigDecimal } from '@/core/numeral.ts';
import { DateRange } from '@/core/datetime.ts';

import { BIG_DECIMAL_ZERO } from '@/lib/numeral.ts';

import {
    mdiEyeOutline,
    mdiEyeOffOutline
} from '@mdi/js';

// Genkin (fork addition): the dark "spent this pay cycle" card at the top of the overview
defineProps<{
    loading?: boolean;
    editing?: boolean;
    title?: string;
}>();

const { tt, formatPercentToLocalizedNumerals } = useI18n();
const {
    showAmountInHomePage,
    payCycleEnabled,
    thisMonthOverviewItem,
    lastMonthOverviewItem,
    currentMonthElapsedPercent,
    currentDisplayDateTime,
    currentExpenseAmount,
    currentIncomeAmount,
    currentDisplayExpenseAmount,
    currentDetailsUrl,
    getDisplayAmount
} = usePeriodStatisticsWidgetBase({
    dateType: DateRange.ThisMonth.type
});

const lastPeriodExpense = computed<BigDecimal>(() => lastMonthOverviewItem.value?.expenseAmount ?? BIG_DECIMAL_ZERO);
const estimatedExpense = computed<BigDecimal>(() => currentMonthElapsedPercent.value > 0 ? currentExpenseAmount.value.divide(currentMonthElapsedPercent.value) : currentExpenseAmount.value);

const spentRatioOfLastPeriod = computed<number>(() => {
    const last = Number(lastPeriodExpense.value.toString());
    const current = Number(currentExpenseAmount.value.toString());

    if (!last || last <= 0) {
        return current > 0 ? 1 : 0;
    }

    return current / last;
});

const spentPercentOfLastPeriod = computed<number>(() => Math.min(100, Math.max(0, spentRatioOfLastPeriod.value * 100)));

const displayElapsedPercent = computed<string>(() => formatPercentToLocalizedNumerals(currentMonthElapsedPercent.value * 100.0, 0, '<1'));
const displaySpentPercent = computed<string>(() => formatPercentToLocalizedNumerals(spentRatioOfLastPeriod.value * 100.0, 0, '<1'));
const displayLastPeriodExpense = computed<string>(() => getDisplayAmount(lastPeriodExpense.value, !!lastMonthOverviewItem.value?.incompleteExpenseAmount));
const displayEstimatedExpense = computed<string>(() => getDisplayAmount(estimatedExpense.value, !!thisMonthOverviewItem.value?.incompleteExpenseAmount));
const displayIncome = computed<string>(() => getDisplayAmount(currentIncomeAmount.value, !!thisMonthOverviewItem.value?.incompleteIncomeAmount));
</script>

<style>
.overview-widget.genkin-spending-hero {
    background: #1c1b19 !important;
    color: #f7f4ee;
    border-color: #1c1b19 !important;
}

.v-theme--dark .overview-widget.genkin-spending-hero {
    background: #2b2823 !important;
    border-color: #3a3630 !important;
}

.genkin-spending-hero__body {
    display: flex;
    flex-direction: column;
    gap: 14px;
    height: 100%;
    padding: 22px 26px;
    box-sizing: border-box;
}

.genkin-spending-hero__top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
}

.genkin-spending-hero__heading {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
}

.genkin-spending-hero__label {
    font-size: 15px;
    color: #cfc8bc;
}

.genkin-spending-hero__range {
    font-size: 13px;
    color: #a8a196;
}

.genkin-spending-hero__chip {
    padding: 4px 10px;
    border-radius: 8px;
    background: rgb(var(--v-theme-primary));
    color: #ffffff;
    font-size: 12px;
    font-weight: 700;
    white-space: nowrap;
}

.genkin-spending-hero__amount {
    font-size: clamp(32px, 7cqi, 54px);
    line-height: 1.05;
    font-variant-numeric: tabular-nums;
    overflow-wrap: anywhere;
}

.genkin-spending-hero__skeleton {
    background: transparent !important;
}

.genkin-spending-hero__bar {
    position: relative;
    height: 10px;
    border-radius: 5px;
    background: #3a3833;
}

.genkin-spending-hero__bar-fill {
    position: absolute;
    inset: 0 auto 0 0;
    border-radius: 5px;
    background: rgb(var(--v-theme-primary));
}

.genkin-spending-hero__bar-tick {
    position: absolute;
    top: -5px;
    width: 2px;
    height: 20px;
    background: #f7f4ee;
}

.genkin-spending-hero__facts {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 8px 24px;
    font-size: 14px;
    color: #cfc8bc;
    margin-top: auto;
}

.genkin-spending-hero__facts b {
    color: #f7f4ee;
    font-weight: 700;
}

.genkin-spending-hero__facts b.genkin-spending-hero__income {
    color: #9fbf86;
}

.genkin-spending-hero__link {
    margin-inline-start: auto;
    color: #f7f4ee !important;
    font-weight: 500;
    text-decoration: underline;
    text-underline-offset: 3px;
}
</style>
