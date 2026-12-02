import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTransactionInstalmentsStore } from '@/stores/transactionInstalment.ts';
import { useAccountsStore } from '@/stores/account.ts';

import { TransactionType } from '@/core/transaction.ts';
import { AccountCategory } from '@/core/account.ts';
import {
    type TransactionInstalmentOptions,
    TransactionInstalmentFrequencyType,
    TransactionInstalmentPostingMode,
    TRANSACTION_INSTALMENT_DEFAULT_COUNT,
    TRANSACTION_INSTALMENT_MIN_COUNT,
    TRANSACTION_INSTALMENT_MAX_COUNT,
    TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER,
    getTransactionInstalmentAmounts,
    isValidTransactionInstalmentCount
} from '@/core/transaction_instalment.ts';

import type {
    TransactionInstalmentPlanInfoResponse,
    TransactionInstalmentPaymentResponse
} from '@/models/transaction_instalment.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getCurrentUnixTime, parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';

export interface TransactionInstalmentFrequencyItem {
    readonly type: number;
    readonly displayName: string;
}

export interface TransactionInstalmentPostingModeItem {
    readonly type: number;
    readonly displayName: string;
    readonly description: string;
}

export interface TransactionInstalmentPlanSummary {
    readonly planId: string;
    readonly currentNumber: number;
    readonly instalmentCount: number;
    readonly isSettlementTransaction: boolean;
    readonly settled: boolean;
    readonly paidCount: number;
    readonly remainingCount: number;
    readonly remainingAmount: number;
    readonly nextPayment: TransactionInstalmentPaymentResponse | null;
}

// Instalment plans (fork addition): state and helpers shared by the desktop and mobile transaction edit pages
export function useTransactionInstalmentBase() {
    const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToLongDate } = useI18n();

    const transactionInstalmentsStore = useTransactionInstalmentsStore();
    const accountsStore = useAccountsStore();

    const instalmentEnabled = ref<boolean>(false);
    const instalmentCount = ref<number>(TRANSACTION_INSTALMENT_DEFAULT_COUNT);
    const instalmentFrequencyType = ref<number>(TransactionInstalmentFrequencyType.Default.type);
    const instalmentPostingMode = ref<number>(TransactionInstalmentPostingMode.OnDueDate.type);
    const instalmentPostingModeChosenByUser = ref<boolean>(false);
    const instalmentPlan = ref<TransactionInstalmentPlanInfoResponse | null>(null);
    const loadingInstalmentPlan = ref<boolean>(false);

    const allInstalmentFrequencyTypes = computed<TransactionInstalmentFrequencyItem[]>(() => TransactionInstalmentFrequencyType.values().map(frequencyType => ({
        type: frequencyType.type,
        displayName: tt(frequencyType.name)
    })));

    const allInstalmentPostingModes = computed<TransactionInstalmentPostingModeItem[]>(() => TransactionInstalmentPostingMode.values().map(postingMode => ({
        type: postingMode.type,
        displayName: tt(postingMode.name),
        description: tt(postingMode.description)
    })));

    const instalmentPostingModeDescription = computed<string>(() => {
        const postingMode = TransactionInstalmentPostingMode.valueOf(instalmentPostingMode.value);
        return postingMode ? tt(postingMode.description) : '';
    });

    const allInstalmentCounts = computed<TransactionInstalmentFrequencyItem[]>(() => {
        const items: TransactionInstalmentFrequencyItem[] = [];

        for (let count = TRANSACTION_INSTALMENT_MIN_COUNT; count <= TRANSACTION_INSTALMENT_MAX_COUNT; count++) {
            items.push({ type: count, displayName: count.toString() });
        }

        return items;
    });

    const instalmentCountValid = computed<boolean>(() => isValidTransactionInstalmentCount(instalmentCount.value));

    const instalmentPlanPayments = computed<TransactionInstalmentPaymentResponse[]>(() => {
        if (!instalmentPlan.value || !instalmentPlan.value.exists || !instalmentPlan.value.payments) {
            return [];
        }

        return instalmentPlan.value.payments.filter(payment => payment.instalmentNumber !== TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER);
    });

    const instalmentPlanSummary = computed<TransactionInstalmentPlanSummary | null>(() => {
        const plan = instalmentPlan.value;

        if (!plan || !plan.exists || !plan.planId) {
            return null;
        }

        const now = getCurrentUnixTime();
        let paidCount = 0;
        let remainingCount = 0;
        let remainingAmount = 0;
        let nextPayment: TransactionInstalmentPaymentResponse | null = null;

        for (const payment of instalmentPlanPayments.value) {
            if (payment.time > now) {
                remainingCount++;
                remainingAmount += payment.amount;

                if (!nextPayment || payment.time < nextPayment.time) {
                    nextPayment = payment;
                }
            } else {
                paidCount++;
            }
        }

        return {
            planId: plan.planId,
            currentNumber: plan.currentNumber,
            instalmentCount: plan.instalmentCount ?? 0,
            isSettlementTransaction: plan.currentNumber === TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER,
            settled: !!plan.settled,
            paidCount: paidCount,
            remainingCount: remainingCount,
            remainingAmount: remainingAmount,
            nextPayment: nextPayment
        };
    });

    function resetInstalmentOptions(): void {
        instalmentEnabled.value = false;
        instalmentCount.value = TRANSACTION_INSTALMENT_DEFAULT_COUNT;
        instalmentFrequencyType.value = TransactionInstalmentFrequencyType.Default.type;
        instalmentPostingMode.value = TransactionInstalmentPostingMode.OnDueDate.type;
        instalmentPostingModeChosenByUser.value = false;
    }

    function isLiabilityAccount(accountId: string | null | undefined): boolean {
        if (!accountId) {
            return false;
        }

        const account = accountsStore.allAccountsMap[accountId];

        if (!account) {
            return false;
        }

        return !!AccountCategory.valueOf(account.category)?.isLiability;
    }

    // picks "add all now" for credit cards and debts, and "on due date" for other accounts, until the user picks one themselves
    function updateDefaultInstalmentPostingMode(accountId: string | null | undefined): void {
        if (instalmentPostingModeChosenByUser.value) {
            return;
        }

        instalmentPostingMode.value = TransactionInstalmentPostingMode.getDefault(isLiabilityAccount(accountId)).type;
    }

    function chooseInstalmentPostingMode(postingMode: number): void {
        instalmentPostingMode.value = postingMode;
        instalmentPostingModeChosenByUser.value = true;
    }

    function getInstalmentOptions(transactionType: number): TransactionInstalmentOptions | undefined {
        if (!instalmentEnabled.value || transactionType !== TransactionType.Expense) {
            return undefined;
        }

        return {
            count: instalmentCount.value,
            frequencyType: instalmentFrequencyType.value,
            postingMode: instalmentPostingMode.value
        };
    }

    function getInstalmentSavedMessage(instalment: TransactionInstalmentOptions): string {
        if (instalment.postingMode === TransactionInstalmentPostingMode.OnDueDate.type) {
            return tt('format.misc.instalmentPlanAddedOnDueDate', { count: instalment.count });
        }

        return tt('format.misc.instalmentPaymentsAdded', { count: instalment.count });
    }

    function formatInstalmentAmount(amount: number, currency: string): string {
        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(amount), currency);
    }

    function getInstalmentPreviewText(totalAmount: number, currency: string): string {
        if (!instalmentCountValid.value) {
            return tt('format.misc.instalmentCountRange', { min: TRANSACTION_INSTALMENT_MIN_COUNT, max: TRANSACTION_INSTALMENT_MAX_COUNT });
        }

        const amounts = getTransactionInstalmentAmounts(totalAmount, instalmentCount.value);

        if (!amounts.length || !amounts[0] || amounts[amounts.length - 1]! <= 0) {
            return tt('The total amount is too small to split into this many payments');
        }

        const frequencyName = tt(TransactionInstalmentFrequencyType.valueOf(instalmentFrequencyType.value)?.name ?? '');

        if (amounts[0] === amounts[amounts.length - 1]) {
            return tt('format.misc.instalmentPreviewEven', {
                count: instalmentCount.value,
                amount: formatInstalmentAmount(amounts[0], currency),
                frequency: frequencyName
            });
        }

        return tt('format.misc.instalmentPreviewUneven', {
            count: instalmentCount.value,
            firstAmount: formatInstalmentAmount(amounts[0], currency),
            amount: formatInstalmentAmount(amounts[amounts.length - 1]!, currency),
            frequency: frequencyName
        });
    }

    function getInstalmentPlanStatusText(currency: string): string {
        const summary = instalmentPlanSummary.value;

        if (!summary) {
            return '';
        }

        if (summary.isSettlementTransaction) {
            return tt('This expense settled the rest of an instalment plan early');
        }

        const position = tt('format.misc.instalmentPosition', {
            number: summary.currentNumber,
            count: summary.instalmentCount
        });

        if (summary.settled) {
            return `${position} · ${tt('Settled early')}`;
        }

        if (summary.remainingCount < 1) {
            return `${position} · ${tt('All payments made')}`;
        }

        const remainingText = tt('format.misc.instalmentRemaining', {
            amount: formatInstalmentAmount(summary.remainingAmount, currency),
            count: summary.remainingCount
        });

        if (!summary.nextPayment) {
            return `${position} · ${remainingText}`;
        }

        const nextPaymentText = tt('format.misc.instalmentNextPayment', {
            amount: formatInstalmentAmount(summary.nextPayment.amount, currency),
            date: getInstalmentPaymentDisplayDate(summary.nextPayment)
        });

        return `${position} · ${nextPaymentText} · ${remainingText}`;
    }

    function getRemainingAmountAfter(unixTime: number): { amount: number, count: number } {
        let amount = 0;
        let count = 0;

        for (const payment of instalmentPlanPayments.value) {
            if (payment.time > unixTime) {
                amount += payment.amount;
                count++;
            }
        }

        return { amount, count };
    }

    function getInstalmentPaymentDisplayDate(payment: TransactionInstalmentPaymentResponse): string {
        return formatDateTimeToLongDate(parseDateTimeFromUnixTimeWithTimezoneOffset(payment.time, payment.utcOffset));
    }

    function loadInstalmentPlan(transactionId: string | null | undefined): Promise<void> {
        instalmentPlan.value = null;

        if (!transactionId) {
            return Promise.resolve();
        }

        loadingInstalmentPlan.value = true;

        return transactionInstalmentsStore.getInstalmentPlan({ transactionId }).then(plan => {
            instalmentPlan.value = plan && plan.exists ? plan : null;
            loadingInstalmentPlan.value = false;
        }).catch(() => {
            // the instalment panel is optional, so a failure here must not stop the transaction from opening
            instalmentPlan.value = null;
            loadingInstalmentPlan.value = false;
        });
    }

    return {
        // states
        instalmentEnabled,
        instalmentCount,
        instalmentFrequencyType,
        instalmentPostingMode,
        instalmentPlan,
        loadingInstalmentPlan,
        // computed states
        allInstalmentFrequencyTypes,
        allInstalmentPostingModes,
        instalmentPostingModeDescription,
        allInstalmentCounts,
        instalmentCountValid,
        instalmentPlanPayments,
        instalmentPlanSummary,
        // functions
        resetInstalmentOptions,
        updateDefaultInstalmentPostingMode,
        chooseInstalmentPostingMode,
        getInstalmentOptions,
        getInstalmentSavedMessage,
        formatInstalmentAmount,
        getInstalmentPreviewText,
        getInstalmentPlanStatusText,
        getRemainingAmountAfter,
        getInstalmentPaymentDisplayDate,
        loadInstalmentPlan
    };
}
