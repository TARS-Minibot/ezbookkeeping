// Scheduled transactions: "Ends: Never / On a Date / After a Number of Times", and the past dates to add when a schedule is saved (fork addition)

import { ref, computed, watch, type Ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTransactionTemplatesStore } from '@/stores/transactionTemplate.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';

import type { TextualYearMonthDay } from '@/core/datetime.ts';
import { TemplateType, ScheduledTemplateFrequencyType } from '@/core/template.ts';

import type { Transaction } from '@/models/transaction.ts';
import {
    type ScheduledTransactionPreviewRequest,
    type ScheduledTransactionPreviewResponse,
    TransactionTemplate
} from '@/models/transaction_template.ts';

import { getBrowserTimezoneName, getTimezoneOffsetMinutes, getCurrentUnixTime } from '@/lib/datetime.ts';
import logger from '@/lib/logger.ts';

export enum ScheduleEndingMode {
    Never = 'never',
    OnDate = 'date',
    AfterTimes = 'count'
}

export const SCHEDULE_DEFAULT_TOTAL_COUNT = 12;
export const SCHEDULE_MAX_TOTAL_COUNT = 600;

export interface ScheduledPastDateItem {
    readonly unixTime: number;
    readonly date: TextualYearMonthDay;
    readonly displayDate: string;
}

export interface ScheduledPastDatesToConfirm {
    readonly items: ScheduledPastDateItem[];
    readonly tooMany: boolean;
}

// what saving a schedule should do about its past dates
export interface ScheduledPastDatesSaveDecision {
    // true: show the tick list before saving; false: save with tickedTimes as they are
    readonly needConfirm: boolean;
    readonly pastDates: ScheduledPastDatesToConfirm;
    readonly tickedTimes: number[];
}

export function useScheduledTransactionEndingBase(transaction: Ref<Transaction | TransactionTemplate>, getEditingTemplateId: () => string) {
    const { tt, te, formatGregorianTextualYearMonthDayToLongDate } = useI18n();

    const transactionTemplatesStore = useTransactionTemplatesStore();
    const transactionsStore = useTransactionsStore();

    const endingMode = ref<ScheduleEndingMode>(ScheduleEndingMode.Never);
    const countEndDate = ref<TextualYearMonthDay | undefined>(undefined);
    const countEndDateError = ref<string>('');

    // the past dates of the schedule as it is being edited, and the ones chosen in the "Past Dates" row
    const pastDates = ref<ScheduledPastDatesToConfirm>({ items: [], tooMany: false });
    const pastDatesTicked = ref<number[]>([]);
    const pastDatesChosen = ref<boolean>(false);

    let lastChosenFromTimes: number[] = [];
    let previewSequence = 0;
    let previewTimer: ReturnType<typeof setTimeout> | undefined = undefined;

    const scheduledTemplate = computed<TransactionTemplate | null>(() => {
        const template = transaction.value;

        if (template instanceof TransactionTemplate && template.templateType === TemplateType.Schedule.type) {
            return template;
        }

        return null;
    });

    const displayEndingMode = computed<string>(() => {
        switch (endingMode.value) {
            case ScheduleEndingMode.OnDate:
                return tt('On a Date');
            case ScheduleEndingMode.AfterTimes:
                return tt('After a Number of Times');
            default:
                return tt('Never');
        }
    });

    const allEndingModes = computed<{ value: ScheduleEndingMode, displayName: string }[]>(() => [
        { value: ScheduleEndingMode.Never, displayName: tt('Never') },
        { value: ScheduleEndingMode.OnDate, displayName: tt('On a Date') },
        { value: ScheduleEndingMode.AfterTimes, displayName: tt('After a Number of Times') }
    ]);

    // "Last one: 14 Nov 2027", or the reason it cannot be worked out
    const displayCountEndDate = computed<string>(() => {
        if (countEndDateError.value) {
            return countEndDateError.value;
        }

        if (!countEndDate.value) {
            return '';
        }

        return tt('format.misc.scheduleLastTime', { date: formatGregorianTextualYearMonthDayToLongDate(countEndDate.value) });
    });

    const displayProgress = computed<string>(() => {
        const template = scheduledTemplate.value;

        if (!template || !template.scheduledTotalCount || template.scheduledPassedCount === undefined) {
            return '';
        }

        return tt('format.misc.scheduleProgress', { count: template.scheduledPassedCount, totalCount: template.scheduledTotalCount });
    });

    // "1 of 3 will be added"
    const displayPastDatesSummary = computed<string>(() => {
        return tt('format.misc.schedulePastDatesSummary', { count: pastDatesTicked.value.length, totalCount: pastDates.value.items.length });
    });

    function initEndingMode(): void {
        const template = scheduledTemplate.value;

        if (!template) {
            endingMode.value = ScheduleEndingMode.Never;
        } else if (template.scheduledTotalCount > 0) {
            endingMode.value = ScheduleEndingMode.AfterTimes;
        } else if (template.scheduledEndDate) {
            endingMode.value = ScheduleEndingMode.OnDate;
        } else {
            endingMode.value = ScheduleEndingMode.Never;
        }
    }

    function setEndingMode(mode: ScheduleEndingMode): void {
        const template = scheduledTemplate.value;
        endingMode.value = mode;

        if (!template) {
            return;
        }

        if (mode !== ScheduleEndingMode.AfterTimes) {
            template.scheduledTotalCount = 0;
            countEndDate.value = undefined;
            countEndDateError.value = '';
        } else if (!template.scheduledTotalCount) {
            template.scheduledTotalCount = SCHEDULE_DEFAULT_TOTAL_COUNT;
        }

        if (mode !== ScheduleEndingMode.OnDate) {
            template.scheduledEndDate = undefined;
        }
    }

    function setTotalCount(count: number | string | null | undefined): void {
        const template = scheduledTemplate.value;

        if (!template) {
            return;
        }

        let value = typeof count === 'string' ? parseInt(count) : (count ?? 0);

        if (!Number.isFinite(value) || value < 1) {
            value = 1;
        } else if (value > SCHEDULE_MAX_TOTAL_COUNT) {
            value = SCHEDULE_MAX_TOTAL_COUNT;
        }

        template.scheduledTotalCount = Math.floor(value);
    }

    function buildPreviewRequest(template: TransactionTemplate): ScheduledTransactionPreviewRequest {
        const timeZone = template.timeZone || getBrowserTimezoneName();

        return {
            templateId: getEditingTemplateId() || '0',
            scheduledFrequencyType: template.scheduledFrequencyType ?? ScheduledTemplateFrequencyType.Disabled.type,
            scheduledFrequency: template.scheduledFrequency ?? '',
            scheduledStartDate: template.scheduledStartDate || undefined,
            scheduledEndDate: !template.scheduledTotalCount && template.scheduledEndDate ? template.scheduledEndDate : undefined,
            scheduledTotalCount: template.scheduledTotalCount || 0,
            timeZone: timeZone,
            utcOffset: getTimezoneOffsetMinutes(getCurrentUnixTime(), timeZone)
        };
    }

    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    function getErrorText(error: any): string {
        if (error && error.error) {
            return te({ error: error.error });
        } else if (error && error.message) {
            return te(error.message);
        }

        return tt('Unable to check the dates of this schedule');
    }

    function isScheduleEnabled(template: TransactionTemplate | null): template is TransactionTemplate {
        return !!template && !!template.scheduledFrequencyType && template.scheduledFrequencyType !== ScheduledTemplateFrequencyType.Disabled.type && !!template.scheduledFrequency;
    }

    function clearPastDates(): void {
        pastDates.value = { items: [], tooMany: false };
        pastDatesTicked.value = [];
    }

    // after the past dates change, keep the dates still chosen, or start with the default ticks if none were chosen yet
    function setPastDates(newPastDates: ScheduledPastDatesToConfirm): void {
        const isEdit = !!getEditingTemplateId();
        pastDates.value = newPastDates;

        if (pastDatesChosen.value) {
            const stillThere = new Set(newPastDates.items.map(item => item.unixTime));
            pastDatesTicked.value = pastDatesTicked.value.filter(time => stillThere.has(time));
        } else {
            pastDatesTicked.value = getDefaultTickedPastTimes(newPastDates.items, isEdit);
        }
    }

    // works out the "after N times" end date and the past dates, as the schedule is edited
    function refreshPreview(): void {
        const template = scheduledTemplate.value;
        const needEndDate = endingMode.value === ScheduleEndingMode.AfterTimes && !!template?.scheduledTotalCount;

        if (!needEndDate) {
            countEndDate.value = undefined;
            countEndDateError.value = '';
        }

        if (!isScheduleEnabled(template)) {
            ++previewSequence;
            countEndDate.value = undefined;
            countEndDateError.value = '';
            clearPastDates();
            return;
        }

        const sequence = ++previewSequence;
        const request = buildPreviewRequest(template);

        transactionTemplatesStore.previewScheduledTransaction(request).then((response: ScheduledTransactionPreviewResponse) => {
            if (sequence !== previewSequence) {
                return; // a newer preview has been requested
            }

            if (needEndDate) {
                countEndDate.value = response.endDate;
                countEndDateError.value = '';
            }

            setPastDates(toPastDates(response, request.timeZone));
        }).catch(error => {
            if (sequence !== previewSequence) {
                return;
            }

            logger.warn('failed to check the dates of the schedule', error);

            if (needEndDate) {
                countEndDate.value = undefined;
                countEndDateError.value = getErrorText(error);
            }

            clearPastDates(); // saving checks again and shows the reason
        });
    }

    function unixTimeToTextualDate(unixTime: number, timeZone: string): TextualYearMonthDay {
        // en-CA formats dates as YYYY-MM-DD
        return new Intl.DateTimeFormat('en-CA', { timeZone: timeZone, year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date(unixTime * 1000)) as TextualYearMonthDay;
    }

    function toPastDates(response: ScheduledTransactionPreviewResponse, timeZone: string): ScheduledPastDatesToConfirm {
        const items: ScheduledPastDateItem[] = response.pastTimes.map(unixTime => {
            const date = unixTimeToTextualDate(unixTime, timeZone);

            return {
                unixTime: unixTime,
                date: date,
                displayDate: formatGregorianTextualYearMonthDayToLongDate(date)
            };
        });

        return { items: items, tooMany: response.tooManyPastTimes };
    }

    // asks the server which past dates of the schedule have not been added yet (empty when there are none)
    function getPastDatesToConfirm(): Promise<ScheduledPastDatesToConfirm> {
        const template = scheduledTemplate.value;

        if (!isScheduleEnabled(template)) {
            return Promise.resolve({ items: [], tooMany: false });
        }

        const request = buildPreviewRequest(template);

        return transactionTemplatesStore.previewScheduledTransaction(request).then(response => toPastDates(response, request.timeZone));
    }

    function sameTimes(items: ScheduledPastDateItem[], times: number[]): boolean {
        return items.length === times.length && items.every((item, index) => item.unixTime === times[index]);
    }

    // the ticks chosen in the "Past Dates" row, and the dates they were chosen from
    function choosePastTimes(tickedTimes: number[]): void {
        pastDatesChosen.value = true;
        pastDatesTicked.value = tickedTimes;
        lastChosenFromTimes = pastDates.value.items.map(item => item.unixTime);
    }

    // on save: checks the past dates again; if they are the ones chosen in the "Past Dates" row, saves with those ticks,
    // otherwise (never opened, or the dates changed since) the tick list is shown first
    function getPastDatesSaveDecision(isEdit: boolean): Promise<ScheduledPastDatesSaveDecision> {
        return getPastDatesToConfirm().then(latest => {
            setPastDates(latest);

            if (latest.items.length < 1) {
                return { needConfirm: false, pastDates: latest, tickedTimes: [] };
            }

            if (pastDatesChosen.value && sameTimes(latest.items, lastChosenFromTimes)) {
                return { needConfirm: false, pastDates: latest, tickedTimes: [...pastDatesTicked.value] };
            }

            return { needConfirm: true, pastDates: latest, tickedTimes: pastDatesChosen.value ? [...pastDatesTicked.value] : getDefaultTickedPastTimes(latest.items, isEdit) };
        });
    }

    // which past dates start ticked in the list (the user can still change every tick before saving).
    // items: the past dates not added yet, oldest first; each has unixTime (the value to return) and date ('YYYY-MM-DD').
    // isEdit: false for a new schedule, true when an existing schedule is being saved again.
    // Returns the unixTime of each date that should start ticked.
    // eslint-disable-next-line @typescript-eslint/no-unused-vars
    function getDefaultTickedPastTimes(items: ScheduledPastDateItem[], isEdit: boolean): number[] {
        // only the latest past date (the one that just came due) starts ticked, for new and edited schedules alike;
        // older dates are often already logged by hand, so the user ticks those on purpose
        const latest = items[items.length - 1];
        return latest ? [latest.unixTime] : [];
    }

    function setPastTimesToAdd(pastTimes: number[]): void {
        const template = scheduledTemplate.value;

        if (template) {
            template.scheduledPastTimesToAdd = pastTimes;
        }
    }

    // after saving, past transactions change balances and lists, so they are loaded again
    function afterScheduleSaved(): number {
        const template = scheduledTemplate.value;
        const addedCount = template ? template.scheduledPastTimesToAdd.length : 0;

        if (template) {
            template.scheduledPastTimesToAdd = [];
        }

        if (addedCount > 0) {
            transactionsStore.updateStoreInvalidState({
                transactionList: true,
                reconciliationStatement: true,
                accountList: true,
                overview: true,
                statistics: true,
                explorer: true
            });
        }

        return addedCount;
    }

    function getSavedMessage(isEdit: boolean, addedCount: number): string {
        if (addedCount > 0) {
            return tt('format.misc.schedulePastTransactionsAdded', { count: addedCount });
        }

        return isEdit ? tt('You have saved this template') : tt('You have added a new template');
    }

    // the end date of "after N times" and the past dates follow the frequency, dates and count as they are edited
    watch(() => {
        const template = scheduledTemplate.value;
        return [endingMode.value, template?.scheduledFrequencyType, template?.scheduledFrequency, template?.scheduledStartDate, template?.scheduledEndDate, template?.scheduledTotalCount, template?.timeZone];
    }, () => {
        if (previewTimer) {
            clearTimeout(previewTimer);
        }

        previewTimer = setTimeout(refreshPreview, 300);
    });

    return {
        // states
        endingMode,
        countEndDate,
        pastDates,
        pastDatesTicked,
        // computed states
        scheduledTemplate,
        displayEndingMode,
        allEndingModes,
        displayCountEndDate,
        displayProgress,
        displayPastDatesSummary,
        // functions
        initEndingMode,
        setEndingMode,
        setTotalCount,
        getPastDatesToConfirm,
        getDefaultTickedPastTimes,
        choosePastTimes,
        getPastDatesSaveDecision,
        setPastTimesToAdd,
        afterScheduleSaved,
        getSavedMessage
    };
}
