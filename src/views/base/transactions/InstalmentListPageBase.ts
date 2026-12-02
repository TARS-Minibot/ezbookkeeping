import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionInstalmentsStore } from '@/stores/transactionInstalment.ts';
import { useUserStore } from '@/stores/user.ts';

import {
    TransactionInstalmentFrequencyType,
    TransactionInstalmentPostingMode,
    TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER
} from '@/core/transaction_instalment.ts';

import type {
    TransactionInstalmentPlanInfoResponse,
    TransactionInstalmentPaymentResponse
} from '@/models/transaction_instalment.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getCurrentUnixTime, parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';

export type InstalmentPlanStatus = 'active' | 'settled' | 'completed';

export interface InstalmentPlanListItem {
    readonly planId: string;
    readonly name: string;
    readonly accountName: string;
    readonly currency: string;
    readonly frequencyName: string;
    readonly postingModeName: string;
    readonly isPostingOnDueDate: boolean;
    readonly totalAmount: number;
    readonly instalmentCount: number;
    readonly paidCount: number;
    readonly paidAmount: number;
    readonly remainingCount: number;
    readonly remainingAmount: number;
    readonly progressPercent: number;
    readonly nextPayment: TransactionInstalmentPaymentResponse | null;
    readonly status: InstalmentPlanStatus;
    readonly firstTransactionId: string | null;
    readonly payments: TransactionInstalmentPaymentResponse[];
}

export interface InstalmentUpcomingPayment {
    readonly key: string;
    readonly planId: string;
    readonly planName: string;
    readonly instalmentNumber: number;
    readonly instalmentCount: number;
    readonly time: number;
    readonly utcOffset: number;
    readonly displayDate: string;
    readonly amount: number;
    readonly currency: string;
    readonly accountName: string;
    readonly posted: boolean;
}

export interface InstalmentUpcomingPaymentMonth {
    readonly yearMonth: string;
    readonly displayName: string;
    readonly totalAmountText: string;
    readonly payments: InstalmentUpcomingPayment[];
}

export interface InstalmentCurrencyTotal {
    readonly currency: string;
    readonly amount: number;
}

// Instalment plans (fork addition): data shared by the desktop and mobile "Upcoming Instalments" pages
export function useInstalmentListPageBase() {
    const {
        tt,
        formatAmountToLocalizedNumeralsWithCurrency,
        formatDateTimeToLongDate,
        formatDateTimeToGregorianLikeLongYearMonth
    } = useI18n();

    const accountsStore = useAccountsStore();
    const transactionCategoriesStore = useTransactionCategoriesStore();
    const transactionInstalmentsStore = useTransactionInstalmentsStore();
    const userStore = useUserStore();

    const loading = ref<boolean>(true);
    const showFinishedPlans = ref<boolean>(false);
    const allPlans = ref<TransactionInstalmentPlanInfoResponse[]>([]);
    const currentUnixTime = ref<number>(getCurrentUnixTime());

    function getAccountCurrency(accountId: string | undefined): string {
        const account = accountId ? accountsStore.allAccountsMap[accountId] : undefined;
        return account?.currency || userStore.currentUserDefaultCurrency;
    }

    function getAccountName(accountId: string | undefined): string {
        const account = accountId ? accountsStore.allAccountsMap[accountId] : undefined;
        return account?.name ?? '';
    }

    function getPlanName(plan: TransactionInstalmentPlanInfoResponse): string {
        if (plan.comment) {
            return plan.comment;
        }

        const category = plan.categoryId ? transactionCategoriesStore.allTransactionCategoriesMap[plan.categoryId] : undefined;
        return category?.name || tt('Instalment Plan');
    }

    function formatAmount(amount: number, currency: string): string {
        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(amount), currency);
    }

    function getPaymentDisplayDate(payment: TransactionInstalmentPaymentResponse): string {
        return formatDateTimeToLongDate(parseDateTimeFromUnixTimeWithTimezoneOffset(payment.time, payment.utcOffset));
    }

    const allPlanItems = computed<InstalmentPlanListItem[]>(() => {
        const now = currentUnixTime.value;
        const items: InstalmentPlanListItem[] = [];

        for (const plan of allPlans.value) {
            if (!plan.exists || !plan.planId) {
                continue;
            }

            const payments = (plan.payments ?? []).filter(payment => payment.instalmentNumber !== TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER);
            const settlement = (plan.payments ?? []).find(payment => payment.instalmentNumber === TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER);
            let paidCount = 0;
            let paidAmount = 0;
            let remainingCount = 0;
            let remainingAmount = 0;
            let nextPayment: TransactionInstalmentPaymentResponse | null = null;
            let firstTransactionId: string | null = null;

            for (const payment of payments) {
                if (payment.posted && payment.transactionId && !firstTransactionId) {
                    firstTransactionId = payment.transactionId;
                }

                if (payment.time > now) {
                    remainingCount++;
                    remainingAmount += payment.amount;

                    if (!nextPayment || payment.time < nextPayment.time) {
                        nextPayment = payment;
                    }
                } else {
                    paidCount++;
                    paidAmount += payment.amount;
                }
            }

            if (settlement) {
                paidAmount += settlement.amount;
            }

            const instalmentCount = plan.instalmentCount ?? payments.length;
            let status: InstalmentPlanStatus = 'active';

            if (plan.settled) {
                status = 'settled';
            } else if (remainingCount < 1) {
                status = 'completed';
            }

            const postingMode = TransactionInstalmentPostingMode.valueOf(plan.postingMode ?? 0) ?? TransactionInstalmentPostingMode.AllAtOnce;

            items.push({
                planId: plan.planId,
                name: getPlanName(plan),
                accountName: getAccountName(plan.accountId),
                currency: getAccountCurrency(plan.accountId),
                frequencyName: tt(TransactionInstalmentFrequencyType.valueOf(plan.frequencyType ?? 0)?.name ?? ''),
                postingModeName: tt(postingMode.name),
                isPostingOnDueDate: postingMode === TransactionInstalmentPostingMode.OnDueDate,
                totalAmount: plan.totalAmount ?? 0,
                instalmentCount: instalmentCount,
                paidCount: status === 'settled' ? instalmentCount : paidCount,
                paidAmount: paidAmount,
                remainingCount: status === 'active' ? remainingCount : 0,
                remainingAmount: status === 'active' ? remainingAmount : 0,
                progressPercent: status === 'active' && instalmentCount > 0 ? Math.round(paidCount * 100 / instalmentCount) : 100,
                nextPayment: status === 'active' ? nextPayment : null,
                status: status,
                firstTransactionId: firstTransactionId,
                payments: payments
            });
        }

        // plans with the soonest next payment first, finished plans last
        return items.sort((a, b) => {
            if (a.nextPayment && b.nextPayment) {
                return a.nextPayment.time - b.nextPayment.time;
            } else if (a.nextPayment) {
                return -1;
            } else if (b.nextPayment) {
                return 1;
            }

            return 0;
        });
    });

    const activePlanItems = computed<InstalmentPlanListItem[]>(() => allPlanItems.value.filter(item => item.status === 'active'));
    const finishedPlanItems = computed<InstalmentPlanListItem[]>(() => allPlanItems.value.filter(item => item.status !== 'active'));
    const displayPlanItems = computed<InstalmentPlanListItem[]>(() => showFinishedPlans.value ? allPlanItems.value : activePlanItems.value);

    const remainingTotals = computed<InstalmentCurrencyTotal[]>(() => {
        const totals: Record<string, number> = {};
        const currencies: string[] = [];

        for (const item of activePlanItems.value) {
            if (totals[item.currency] === undefined) {
                totals[item.currency] = 0;
                currencies.push(item.currency);
            }

            totals[item.currency] = (totals[item.currency] ?? 0) + item.remainingAmount;
        }

        return currencies.map(currency => ({ currency, amount: totals[currency] ?? 0 }));
    });

    const remainingTotalText = computed<string>(() => {
        if (!remainingTotals.value.length) {
            return formatAmount(0, userStore.currentUserDefaultCurrency);
        }

        return remainingTotals.value.map(total => formatAmount(total.amount, total.currency)).join(' + ');
    });

    const upcomingPaymentMonths = computed<InstalmentUpcomingPaymentMonth[]>(() => {
        const now = currentUnixTime.value;
        const payments: InstalmentUpcomingPayment[] = [];

        for (const item of activePlanItems.value) {
            for (const payment of item.payments) {
                if (payment.time <= now) {
                    continue;
                }

                const currency = getAccountCurrency(payment.accountId) || item.currency;

                payments.push({
                    key: `${item.planId}-${payment.instalmentNumber}`,
                    planId: item.planId,
                    planName: item.name,
                    instalmentNumber: payment.instalmentNumber,
                    instalmentCount: item.instalmentCount,
                    time: payment.time,
                    utcOffset: payment.utcOffset,
                    displayDate: getPaymentDisplayDate(payment),
                    amount: payment.amount,
                    currency: currency,
                    accountName: getAccountName(payment.accountId) || item.accountName,
                    posted: payment.posted
                });
            }
        }

        payments.sort((a, b) => a.time - b.time);

        const months: { yearMonth: string, displayName: string, payments: InstalmentUpcomingPayment[] }[] = [];

        for (const payment of payments) {
            const localDateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(payment.time, payment.utcOffset);
            const yearMonth = localDateTime.getGregorianCalendarYearDashMonth();
            let month = months.length ? months[months.length - 1] : undefined;

            if (!month || month.yearMonth !== yearMonth) {
                month = {
                    yearMonth: yearMonth,
                    displayName: formatDateTimeToGregorianLikeLongYearMonth(localDateTime),
                    payments: []
                };
                months.push(month);
            }

            month.payments.push(payment);
        }

        return months.map(month => {
            const totals: Record<string, number> = {};
            const currencies: string[] = [];

            for (const payment of month.payments) {
                if (totals[payment.currency] === undefined) {
                    totals[payment.currency] = 0;
                    currencies.push(payment.currency);
                }

                totals[payment.currency] = (totals[payment.currency] ?? 0) + payment.amount;
            }

            return {
                yearMonth: month.yearMonth,
                displayName: month.displayName,
                totalAmountText: currencies.map(currency => formatAmount(totals[currency] ?? 0, currency)).join(' + '),
                payments: month.payments
            };
        });
    });

    function getRemainingAmountOfPlanAfter(planId: string, unixTime: number): { amount: number, count: number } {
        const item = allPlanItems.value.find(planItem => planItem.planId === planId);
        let amount = 0;
        let count = 0;

        if (!item) {
            return { amount, count };
        }

        for (const payment of item.payments) {
            if (payment.time > unixTime) {
                amount += payment.amount;
                count++;
            }
        }

        return { amount, count };
    }

    function getPlanProgressText(item: InstalmentPlanListItem): string {
        if (item.status !== 'active') {
            return tt('format.misc.instalmentPaidInTotal', { amount: formatAmount(item.paidAmount, item.currency) });
        }

        return tt('format.misc.instalmentPlanProgress', {
            paidCount: item.paidCount,
            count: item.instalmentCount,
            amount: formatAmount(item.remainingAmount, item.currency)
        });
    }

    function getNextPaymentText(item: InstalmentPlanListItem): string {
        if (!item.nextPayment) {
            return '';
        }

        return tt('format.misc.instalmentNextPaymentFull', {
            amount: formatAmount(item.nextPayment.amount, item.currency),
            date: getPaymentDisplayDate(item.nextPayment)
        });
    }

    function getNextPaymentShortText(item: InstalmentPlanListItem): string {
        if (!item.nextPayment) {
            return '';
        }

        return tt('format.misc.instalmentAmountOnDate', {
            amount: formatAmount(item.nextPayment.amount, item.currency),
            date: getPaymentDisplayDate(item.nextPayment)
        });
    }

    function reload(): Promise<void> {
        loading.value = true;
        currentUnixTime.value = getCurrentUnixTime();

        return Promise.all([
            accountsStore.loadAllAccounts({ force: false }),
            transactionCategoriesStore.loadAllCategories({ force: false })
        ]).then(() => {
            return transactionInstalmentsStore.getAllInstalmentPlans();
        }).then(plans => {
            allPlans.value = plans;
            loading.value = false;
        }).catch(error => {
            loading.value = false;
            throw error;
        });
    }

    return {
        // states
        loading,
        showFinishedPlans,
        allPlans,
        // computed states
        allPlanItems,
        activePlanItems,
        finishedPlanItems,
        displayPlanItems,
        remainingTotals,
        remainingTotalText,
        upcomingPaymentMonths,
        // functions
        formatAmount,
        getRemainingAmountOfPlanAfter,
        getPlanProgressText,
        getNextPaymentText,
        getNextPaymentShortText,
        reload
    };
}
