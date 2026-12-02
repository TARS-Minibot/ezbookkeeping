import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useOverviewStore } from '@/stores/overview.ts';

import type { BigDecimal } from '@/core/numeral.ts';
import { DateRange } from '@/core/datetime.ts';

import {
    DISPLAY_HIDDEN_AMOUNT,
    DISPLAY_HIDDEN_PERCENT,
    INCOMPLETE_AMOUNT_SUFFIX
} from '@/consts/numeral.ts';

import { isInteger } from '@/lib/common.ts';
import { BIG_DECIMAL_ZERO } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime, isPayCycleEnabled } from '@/lib/datetime.ts';

import type {
    TransactionAmountsRequestType,
    TransactionOverviewData,
    TransactionOverviewDisplayTime,
    TransactionOverviewDataItem
} from '@/models/transaction.ts';

export interface CommonPeriodStatisticsWidgetProps {
    dateType?: number;
}

export function usePeriodStatisticsWidgetBase(props: CommonPeriodStatisticsWidgetProps) {
    const {
        tt,
        formatRange,
        formatDateTimeToLongDate,
        formatDateTimeToLongMonthDay,
        formatDateTimeToGregorianLikeLongYear,
        formatDateTimeToGregorianLikeLongMonth,
        formatAmountToLocalizedNumeralsWithCurrency,
        formatPercentToLocalizedNumerals
    } = useI18n();

    const settingsStore = useSettingsStore();
    const userStore = useUserStore();
    const overviewStore = useOverviewStore();

    const showAmountInHomePage = computed<boolean>({
        get: () => settingsStore.appSettings.showAmountInHomePage,
        set: (value) => settingsStore.setShowAmountInHomePage(value)
    });

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

    const transactionOverview = computed<TransactionOverviewData>(() => overviewStore.transactionOverview);

    // when a pay cycle is set, the overview's "this month" and "last month" follow the pay cycle
    const payCycleEnabled = computed<boolean>(() => isPayCycleEnabled(settingsStore.appSettings.payCycleStartDay));
    const thisMonthDataKey = computed<TransactionAmountsRequestType>(() => payCycleEnabled.value ? 'thisPayCycle' : 'thisMonth');
    const lastMonthDataKey = computed<TransactionAmountsRequestType>(() => payCycleEnabled.value ? 'lastPayCycle' : 'lastMonth');

    const displayDateRange = computed<TransactionOverviewDisplayTime>(() => {
        return {
            today: {
                displayTime: formatDateTimeToLongDate(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.today.startTime)),
            },
            thisWeek: {
                startTime: formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.thisWeek.startTime)),
                endTime: formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.thisWeek.endTime))
            },
            thisMonth: {
                displayTime: formatDateTimeToGregorianLikeLongMonth(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.thisMonth.startTime)),
                startTime: formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.thisMonth.startTime)),
                endTime: formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.thisMonth.endTime))
            },
            thisYear: {
                displayTime: formatDateTimeToGregorianLikeLongYear(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.thisYear.startTime))
            },
            thisPayCycle: {
                displayTime: formatDateTimeToGregorianLikeLongMonth(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.thisPayCycle.endTime)), // a pay cycle is named after the month it ends in
                startTime: formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.thisPayCycle.startTime)),
                endTime: formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(overviewStore.transactionDataRange.thisPayCycle.endTime))
            }
        };
    });

    const currentOverviewItem = computed<TransactionOverviewDataItem | undefined>(() => getOverviewItem(props.dateType));
    const currentPeriodTitle = computed<string>(() => {
        const dateType = getEffectiveDateType(props.dateType);
        return tt(isInteger(dateType) ? (DateRange.valueOf(dateType)?.name ?? 'Unknown') : 'Unknown');
    });
    const currentDisplayMonthName = computed<string>(() => displayDateRange.value[thisMonthDataKey.value]?.displayTime ?? '');
    const thisMonthOverviewItem = computed<TransactionOverviewDataItem | undefined>(() => transactionOverview.value[thisMonthDataKey.value]);
    const lastMonthOverviewItem = computed<TransactionOverviewDataItem | undefined>(() => transactionOverview.value[lastMonthDataKey.value]);
    const currentMonthElapsedPercent = computed<number>(() => {
        const range = overviewStore.transactionDataRange[thisMonthDataKey.value];
        const totalSeconds = range.endTime - range.startTime + 1;
        const elapsedSeconds = overviewStore.transactionDataRange.today.endTime - range.startTime + 1;

        if (totalSeconds <= 0) {
            return 1;
        }

        return Math.min(1, Math.max(0, elapsedSeconds / totalSeconds));
    });
    const currentDisplayDateTime = computed<string>(() => getDisplayDateTime(props.dateType));

    const currentIncomeAmount = computed<BigDecimal>(() => currentOverviewItem.value?.incomeAmount ?? BIG_DECIMAL_ZERO);
    const currentExpenseAmount = computed<BigDecimal>(() => currentOverviewItem.value?.expenseAmount ?? BIG_DECIMAL_ZERO);
    const currentNetIncomeAmount = computed<BigDecimal>(() => currentIncomeAmount.value.subtract(currentExpenseAmount.value));

    const currentDisplayIncomeAmount = computed<string>(() => currentOverviewItem.value?.valid ? getDisplayIncomeAmount(currentOverviewItem.value) : '');
    const currentDisplayExpenseAmount = computed<string>(() => currentOverviewItem.value?.valid ? getDisplayExpenseAmount(currentOverviewItem.value) : '');
    const currentDisplayNetIncomeAmount = computed<string>(() => {
        if (!currentOverviewItem.value?.valid) {
            return '';
        }

        const netIncomeAmount: BigDecimal = currentNetIncomeAmount.value;
        const incomplete: boolean = currentOverviewItem.value.incompleteIncomeAmount || currentOverviewItem.value.incompleteExpenseAmount;

        return getDisplayAmount(netIncomeAmount, incomplete);
    });

    const currentDisplaySavingsRate = computed<string>(() => {
        if (!showAmountInHomePage.value) {
            return DISPLAY_HIDDEN_PERCENT;
        }

        if (!currentOverviewItem.value?.valid) {
            return '';
        }

        const incomeAmount: BigDecimal = currentIncomeAmount.value;
        const expenseAmount: BigDecimal = currentExpenseAmount.value;

        if (incomeAmount.isZero()) {
            return expenseAmount.isZero() ? formatPercentToLocalizedNumerals(0, 2, '<0.01') : '-';
        }

        const rate = incomeAmount.subtract(expenseAmount).divide(incomeAmount).multiply(100).toDoubleNumber();
        return formatPercentToLocalizedNumerals(rate, 2, '<0.01');
    });

    const currentDetailsUrl = computed<string>(() => {
        return `/transaction/list?${overviewStore.getTransactionListPageParams({ dateType: props.dateType })}`
    });

    function getEffectiveDateType(dateType: number | undefined): number | undefined {
        if (dateType === DateRange.ThisMonth.type && payCycleEnabled.value) {
            return DateRange.ThisPayCycle.type;
        }

        return dateType;
    }

    function getOverviewItem(dateType: number | undefined): TransactionOverviewDataItem | undefined {
        dateType = getEffectiveDateType(dateType);

        if (dateType === DateRange.Today.type) {
            return transactionOverview.value.today;
        } else if (dateType === DateRange.ThisWeek.type) {
            return transactionOverview.value.thisWeek;
        } else if (dateType === DateRange.ThisMonth.type) {
            return transactionOverview.value.thisMonth;
        } else if (dateType === DateRange.ThisYear.type) {
            return transactionOverview.value.thisYear;
        } else if (dateType === DateRange.ThisPayCycle.type) {
            return transactionOverview.value.thisPayCycle;
        } else {
            return undefined;
        }
    }

    function getDisplayDateTime(dateType: number | undefined): string {
        dateType = getEffectiveDateType(dateType);

        if (dateType === DateRange.Today.type) {
            return displayDateRange.value.today?.displayTime || '';
        } else if (dateType === DateRange.ThisWeek.type) {
            return formatRange(displayDateRange.value.thisWeek?.startTime ?? '', displayDateRange.value.thisWeek?.endTime ?? '');
        } else if (dateType === DateRange.ThisMonth.type) {
            return formatRange(displayDateRange.value.thisMonth?.startTime ?? '', displayDateRange.value.thisMonth?.endTime ?? '');
        } else if (dateType === DateRange.ThisYear.type) {
            return displayDateRange.value.thisYear?.displayTime || '';
        } else if (dateType === DateRange.ThisPayCycle.type) {
            return formatRange(displayDateRange.value.thisPayCycle?.startTime ?? '', displayDateRange.value.thisPayCycle?.endTime ?? '');
        } else {
            return '';
        }
    }

    function getDisplayAmount(amount: BigDecimal, incomplete: boolean): string {
        if (!showAmountInHomePage.value) {
            return formatAmountToLocalizedNumeralsWithCurrency(DISPLAY_HIDDEN_AMOUNT, defaultCurrency.value);
        }

        return formatAmountToLocalizedNumeralsWithCurrency(amount, defaultCurrency.value) + (incomplete ? INCOMPLETE_AMOUNT_SUFFIX : '');
    }

    function getDisplayIncomeAmount(category: TransactionOverviewDataItem): string {
        return getDisplayAmount(category.incomeAmount, category.incompleteIncomeAmount);
    }

    function getDisplayExpenseAmount(category: TransactionOverviewDataItem): string {
        return getDisplayAmount(category.expenseAmount, category.incompleteExpenseAmount);
    }

    return {
        // computed states
        showAmountInHomePage,
        defaultCurrency,
        transactionOverview,
        displayDateRange,
        currentOverviewItem,
        payCycleEnabled,
        currentPeriodTitle,
        currentDisplayMonthName,
        thisMonthOverviewItem,
        lastMonthOverviewItem,
        currentMonthElapsedPercent,
        currentDisplayDateTime,
        currentIncomeAmount,
        currentExpenseAmount,
        currentNetIncomeAmount,
        currentDisplayIncomeAmount,
        currentDisplayExpenseAmount,
        currentDisplayNetIncomeAmount,
        currentDisplaySavingsRate,
        currentDetailsUrl,
        // functions
        getEffectiveDateType,
        getOverviewItem,
        getDisplayDateTime,
        getDisplayAmount,
        getDisplayIncomeAmount,
        getDisplayExpenseAmount
    };
}
