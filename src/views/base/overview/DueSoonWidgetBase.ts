// Genkin (fork addition): what is due in the next few days, scheduled transactions and instalment payments together

import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useInstalmentListPageBase } from '@/views/base/transactions/InstalmentListPageBase.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionTemplatesStore } from '@/stores/transactionTemplate.ts';
import { useUserStore } from '@/stores/user.ts';

import type { TextualYearMonthDay } from '@/core/datetime.ts';
import { TransactionType } from '@/core/transaction.ts';
import { ScheduledTransactionStatus } from '@/core/template.ts';

import type { TransactionTemplate, ScheduledTransactionOccurrenceResponse } from '@/models/transaction_template.ts';

import { getCurrentUnixTime, getTodayFirstUnixTime, getTimezoneOffsetMinutes, parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';
import logger from '@/lib/logger.ts';

export const DUE_SOON_DEFAULT_DAYS_AHEAD = 7;
export const DUE_SOON_DAYS_AHEAD_VALUES = [3, 7, 14];

export enum DueSoonItemKind {
    Schedule = 'schedule',
    Instalment = 'instalment'
}

export interface DueSoonItem {
    readonly key: string;
    readonly kind: DueSoonItemKind;
    readonly name: string;
    readonly detail: string;
    readonly date: TextualYearMonthDay;
    readonly daysUntil: number; // 0 is today, 1 is tomorrow
    readonly dueLabel: string; // "Tomorrow", "In 3 days", ...
    readonly shortMonth: string;
    readonly day: string;
    readonly amountText: string;
    readonly amountClass: string;
}

interface DueSoonRawItem {
    readonly key: string;
    readonly kind: DueSoonItemKind;
    readonly name: string;
    readonly detail: string;
    readonly unixTime: number;
    readonly utcOffset: number;
    readonly amount: number;
    readonly currency: string;
    readonly amountClass: string;
}

// days between two local calendar dates ('YYYY-MM-DD'), counted in whole days whatever the time zone
function getDaysBetween(from: TextualYearMonthDay, to: TextualYearMonthDay): number {
    const [fromYear, fromMonth, fromDay] = from.split('-').map(part => parseInt(part));
    const [toYear, toMonth, toDay] = to.split('-').map(part => parseInt(part));
    const fromTime = Date.UTC(fromYear as number, (fromMonth as number) - 1, fromDay as number);
    const toTime = Date.UTC(toYear as number, (toMonth as number) - 1, toDay as number);
    return Math.round((toTime - fromTime) / 86400000);
}

export function useDueSoonWidgetBase() {
    const { tt, getWeekdayShortName, formatDateTimeToGregorianLikeShortMonth } = useI18n();

    const accountsStore = useAccountsStore();
    const transactionTemplatesStore = useTransactionTemplatesStore();
    const userStore = useUserStore();

    const {
        allPlanItems,
        formatAmount,
        reload: reloadInstalments
    } = useInstalmentListPageBase();

    const loading = ref<boolean>(true);
    const scheduledTemplates = ref<Record<string, TransactionTemplate>>({});
    const scheduledOccurrences = ref<ScheduledTransactionOccurrenceResponse[]>([]);
    const today = ref<TextualYearMonthDay>(getLocalToday());

    function getLocalToday(): TextualYearMonthDay {
        const now = getCurrentUnixTime();
        return parseDateTimeFromUnixTimeWithTimezoneOffset(now, getTimezoneOffsetMinutes(now)).getGregorianCalendarYearDashMonthDashDay();
    }

    function getAccountName(accountId: string | undefined): string {
        const account = accountId ? accountsStore.allAccountsMap[accountId] : undefined;
        return account?.name ?? '';
    }

    function getAccountCurrency(accountId: string | undefined): string {
        const account = accountId ? accountsStore.allAccountsMap[accountId] : undefined;
        return account?.currency || userStore.currentUserDefaultCurrency;
    }

    function getAmountClass(transactionType: number): string {
        if (transactionType === TransactionType.Expense) {
            return 'text-expense';
        } else if (transactionType === TransactionType.Income) {
            return 'text-income';
        }

        return '';
    }

    // the words shown for when something is due, before the account name ("Tomorrow · Ambank")
    // daysUntil: 0 is today, 1 is tomorrow, 2 the day after, ... up to the days the card looks ahead (3, 7 or 14)
    // weekday: the short name of that day, such as "Mon"
    // texts ready to use: tt('Today'), tt('Tomorrow'), tt('format.misc.dueInDays', { count: daysUntil }) gives "In 3 days"
    function getDueLabel(daysUntil: number, weekday: string): string {
        // the user's rule: "Tomorrow", then the weekday name, then "In N days"
        // (a weekday name is only clear within the next 6 days, so from 7 days on it is "In N days")
        if (daysUntil <= 0) {
            return tt('Today');
        } else if (daysUntil === 1) {
            return tt('Tomorrow');
        } else if (daysUntil <= 6) {
            return weekday;
        }

        return tt('format.misc.dueInDays', { count: daysUntil });
    }

    function getScheduleRawItems(): DueSoonRawItem[] {
        const items: DueSoonRawItem[] = [];

        for (const occurrence of scheduledOccurrences.value) {
            const template = scheduledTemplates.value[occurrence.templateId];

            if (!template) {
                continue;
            }

            const sourceAccountName = getAccountName(template.sourceAccountId);
            const destinationAccountName = getAccountName(template.destinationAccountId);
            let detail = sourceAccountName;

            if (template.type === TransactionType.Transfer && destinationAccountName) {
                detail = `${sourceAccountName} → ${destinationAccountName}`;
            } else if (template.type === TransactionType.Income) {
                detail = destinationAccountName || sourceAccountName;
            }

            items.push({
                key: `schedule-${template.id}-${occurrence.scheduledTime}`,
                kind: DueSoonItemKind.Schedule,
                name: template.name,
                detail: detail,
                unixTime: occurrence.scheduledTime,
                utcOffset: template.timeZone ? getTimezoneOffsetMinutes(occurrence.scheduledTime, template.timeZone) : template.utcOffset,
                amount: template.sourceAmount,
                currency: getAccountCurrency(template.sourceAccountId),
                amountClass: getAmountClass(template.type)
            });
        }

        return items;
    }

    // every instalment payment from the start of today, recorded or not (a plan may record its payments ahead, but the
    // money still goes out on the due date); finished plans are included, as the last payment may be due today
    function getInstalmentRawItems(): DueSoonRawItem[] {
        const items: DueSoonRawItem[] = [];
        const todayStart = getTodayFirstUnixTime();

        for (const plan of allPlanItems.value) {
            if (plan.status === 'settled') {
                continue; // settled early: nothing more goes out
            }

            for (const payment of plan.payments) {
                if (payment.time < todayStart) {
                    continue;
                }

                const accountName = getAccountName(payment.accountId) || plan.accountName;

                items.push({
                    key: `instalment-${plan.planId}-${payment.instalmentNumber}`,
                    kind: DueSoonItemKind.Instalment,
                    name: plan.name,
                    detail: tt('format.misc.instalmentPositionShort', { number: payment.instalmentNumber, count: plan.instalmentCount }) + (accountName ? ` · ${accountName}` : ''),
                    unixTime: payment.time,
                    utcOffset: payment.utcOffset,
                    amount: payment.amount,
                    currency: accountsStore.allAccountsMap[payment.accountId]?.currency || plan.currency,
                    amountClass: 'text-expense'
                });
            }
        }

        return items;
    }

    // everything due from today up to daysAhead days from now, soonest first
    function getDueSoonItems(daysAhead: number, maxCount: number): DueSoonItem[] {
        const rawItems = [...getScheduleRawItems(), ...getInstalmentRawItems()];
        const items: DueSoonItem[] = [];

        rawItems.sort((a, b) => a.unixTime - b.unixTime);

        for (const rawItem of rawItems) {
            const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(rawItem.unixTime, rawItem.utcOffset);
            const date = dateTime.getGregorianCalendarYearDashMonthDashDay();
            const daysUntil = getDaysBetween(today.value, date);

            if (daysUntil < 0 || daysUntil > daysAhead) {
                continue;
            }

            if (items.length >= maxCount) {
                break;
            }

            items.push({
                key: rawItem.key,
                kind: rawItem.kind,
                name: rawItem.name,
                detail: rawItem.detail,
                date: date,
                daysUntil: daysUntil,
                dueLabel: getDueLabel(daysUntil, getWeekdayShortName(dateTime.getWeekDay())),
                shortMonth: formatDateTimeToGregorianLikeShortMonth(dateTime).toUpperCase(),
                day: dateTime.getGregorianCalendarDay().toString(),
                amountText: formatAmount(rawItem.amount, rawItem.currency),
                amountClass: rawItem.amountClass
            });
        }

        return items;
    }

    // schedule dates come by calendar month, so the months the window touches are asked for
    function getMonthsToLoad(daysAhead: number): { year: number, month: number }[] {
        const [year, month, day] = today.value.split('-').map(part => parseInt(part)) as [number, number, number];
        const last = new Date(Date.UTC(year, month - 1, day + daysAhead));
        const months = [{ year: year, month: month }];

        if (last.getUTCFullYear() !== year || last.getUTCMonth() + 1 !== month) {
            months.push({ year: last.getUTCFullYear(), month: last.getUTCMonth() + 1 });
        }

        return months;
    }

    function reload(daysAhead: number): Promise<void> {
        loading.value = true;
        today.value = getLocalToday();

        const loadSchedules = transactionTemplatesStore.loadAllScheduledTransactions({ status: ScheduledTransactionStatus.Active }).then(templates => {
            const templatesMap: Record<string, TransactionTemplate> = {};

            for (const template of templates) {
                templatesMap[template.id] = template;
            }

            scheduledTemplates.value = templatesMap;

            return Promise.all(getMonthsToLoad(daysAhead).map(month => transactionTemplatesStore.loadScheduledTransactionsInMonth(month)));
        }).then(monthOccurrences => {
            scheduledOccurrences.value = monthOccurrences.flat();
        }).catch(error => {
            logger.warn('failed to load scheduled transactions for the due soon card', error);
            scheduledOccurrences.value = [];
        });

        const loadInstalments = reloadInstalments().catch(error => {
            logger.warn('failed to load instalment plans for the due soon card', error);
        });

        return Promise.all([loadSchedules, loadInstalments]).then(() => {
            loading.value = false;
        });
    }

    return {
        // states
        loading,
        // functions
        getDueSoonItems,
        reload
    };
}
