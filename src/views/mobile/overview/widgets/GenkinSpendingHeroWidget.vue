<template>
    <f7-link class="genkin-hero" :class="{ 'skeleton-text': loading }" :href="currentDetailsUrl">
        <div class="genkin-hero__top">
            <span class="genkin-hero__range">{{ title || (payCycleEnabled ? tt('This pay cycle') : tt('This month')) }} · {{ currentDisplayDateTime }}</span>
            <span class="genkin-hero__chip">{{ tt('format.misc.periodElapsedPercent', { percent: displayElapsedPercent }) }}</span>
        </div>

        <div class="genkin-hero__spent">
            <span class="genkin-hero__label">{{ tt('Spent so far') }}</span>
            <span class="genkin-hero__amount genkin-display" v-if="loading && !currentDisplayExpenseAmount">0.00 USD</span>
            <span class="genkin-hero__amount genkin-display" v-else>{{ currentDisplayExpenseAmount || tt('No data') }}</span>
        </div>

        <div class="genkin-hero__bar" role="img"
             :aria-label="tt('format.misc.spendingVersusLastPeriod', { percent: displaySpentPercent, elapsed: displayElapsedPercent })">
            <div class="genkin-hero__bar-fill" :style="{ width: `${spentPercentOfLastPeriod}%` }"></div>
            <div class="genkin-hero__bar-tick" :style="{ left: `${currentMonthElapsedPercent * 100}%` }"></div>
        </div>

        <div class="genkin-hero__facts">
            <span>{{ payCycleEnabled ? tt('Last pay cycle total') : tt('Last month total') }} <b>{{ displayLastPeriodExpense }}</b></span>
            <span>{{ tt('Income') }} <b class="genkin-hero__income">{{ displayIncome }}</b></span>
        </div>
    </f7-link>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { usePeriodStatisticsWidgetBase } from '@/views/base/overview/PeriodStatisticsWidgetBase.ts';

import type { BigDecimal } from '@/core/numeral.ts';
import { DateRange } from '@/core/datetime.ts';

import { BIG_DECIMAL_ZERO } from '@/lib/numeral.ts';

// Genkin (fork addition): the dark "spent this pay cycle" card at the top of the phone home screen
defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt, formatPercentToLocalizedNumerals } = useI18n();
const {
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
const displayIncome = computed<string>(() => getDisplayAmount(currentIncomeAmount.value, !!thisMonthOverviewItem.value?.incompleteIncomeAmount));
</script>

<style>
.genkin-hero.link {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 14px;
    margin: 0 var(--f7-block-inset-side-margin, 16px) 16px;
    padding: 20px;
    border-radius: 20px;
    background: #1c1b19;
    color: #f7f4ee;
    text-align: start;
}

.dark .genkin-hero.link {
    background: #2b2823;
    border: 1px solid #3a3630;
}

.genkin-hero__top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
}

.genkin-hero__range {
    font-size: 13px;
    color: #cfc8bc;
    min-width: 0;
}

.genkin-hero__chip {
    flex: 0 0 auto;
    padding: 3px 8px;
    border-radius: 6px;
    background: var(--f7-theme-color);
    color: #ffffff;
    font-size: 12px;
    font-weight: 700;
}

.genkin-hero__spent {
    display: flex;
    flex-direction: column;
    gap: 2px;
}

.genkin-hero__label {
    font-size: 13px;
    color: #cfc8bc;
}

.genkin-hero__amount {
    font-size: 34px;
    line-height: 1.1;
    font-variant-numeric: tabular-nums;
    overflow-wrap: anywhere;
}

.genkin-hero__bar {
    position: relative;
    height: 8px;
    border-radius: 4px;
    background: #3a3833;
}

.genkin-hero__bar-fill {
    position: absolute;
    inset: 0 auto 0 0;
    border-radius: 4px;
    background: var(--f7-theme-color);
}

.genkin-hero__bar-tick {
    position: absolute;
    top: -4px;
    width: 2px;
    height: 16px;
    background: #f7f4ee;
}

.genkin-hero__facts {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 4px 12px;
    font-size: 13px;
    color: #cfc8bc;
}

.genkin-hero__facts b {
    color: #f7f4ee;
    font-weight: 700;
}

.genkin-hero__facts b.genkin-hero__income {
    color: #9fbf86;
}
</style>
