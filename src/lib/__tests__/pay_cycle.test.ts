import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import moment from 'moment-timezone';

import { DateRange, DateRangeScene, WeekDay } from '@/core/datetime.ts';
import {
    normalizePayCycleStartDay,
    setPayCycleStartDay,
    getPayCycleStartDay,
    isPayCycleEnabled,
    getPayCycleYearMonth,
    getPayCycleYearMonthFromUnixTime,
    getAllPayCyclesStartAndEndUnixTimes,
    getDateRangeByDateType,
    getDateTypeByDateRange,
    getShiftedDateRangeAndDateType
} from '@/lib/datetime.ts';

const firstDayOfWeek = WeekDay.Monday.type;
const fiscalYearStart = 0x0101;

function toUnixTime(dateTime: string, timezone: string): number {
    return moment.tz(dateTime, 'YYYY-MM-DD HH:mm:ss', timezone).unix();
}

function setToday(dateTime: string, timezone: string): void {
    vi.setSystemTime(new Date(toUnixTime(dateTime, timezone) * 1000));
}

afterEach(() => {
    setPayCycleStartDay(1);
    moment.tz.setDefault();
    vi.useRealTimers();
});

describe('normalizePayCycleStartDay', () => {
    it('should keep valid days', () => {
        expect(normalizePayCycleStartDay(1)).toBe(1);
        expect(normalizePayCycleStartDay(26)).toBe(26);
        expect(normalizePayCycleStartDay(28)).toBe(28);
    });

    it('should fall back to 1 (calendar month) for invalid days', () => {
        expect(normalizePayCycleStartDay(0)).toBe(1);
        expect(normalizePayCycleStartDay(29)).toBe(1);
        expect(normalizePayCycleStartDay(31)).toBe(1);
        expect(normalizePayCycleStartDay(2.5)).toBe(1);
        expect(normalizePayCycleStartDay('26')).toBe(1);
        expect(normalizePayCycleStartDay(undefined)).toBe(1);
    });

    it('should only be enabled for start days after the 1st', () => {
        setPayCycleStartDay(26);
        expect(getPayCycleStartDay()).toBe(26);
        expect(isPayCycleEnabled()).toBe(true);
        expect(isPayCycleEnabled(1)).toBe(false);

        setPayCycleStartDay(40);
        expect(getPayCycleStartDay()).toBe(1);
        expect(isPayCycleEnabled()).toBe(false);
    });
});

describe('getPayCycleYearMonth', () => {
    it('should name a pay cycle after the month it ends in', () => {
        expect(getPayCycleYearMonth(2026, 11, 25, 26)).toEqual({ year: 2026, month1base: 11 });
        expect(getPayCycleYearMonth(2026, 11, 26, 26)).toEqual({ year: 2026, month1base: 12 });
        expect(getPayCycleYearMonth(2026, 12, 1, 26)).toEqual({ year: 2026, month1base: 12 });
        expect(getPayCycleYearMonth(2026, 12, 31, 26)).toEqual({ year: 2027, month1base: 1 });
    });

    it('should be the calendar month when the pay cycle starts on the 1st', () => {
        expect(getPayCycleYearMonth(2026, 12, 31, 1)).toEqual({ year: 2026, month1base: 12 });
    });

    it('should return a zero-padded text year month from unix time', () => {
        moment.tz.setDefault('Asia/Shanghai');
        expect(getPayCycleYearMonthFromUnixTime(toUnixTime('2026-08-26 00:00:00', 'Asia/Shanghai'), 26)).toBe('2026-09');
        expect(getPayCycleYearMonthFromUnixTime(toUnixTime('2026-08-25 23:59:59', 'Asia/Shanghai'), 26)).toBe('2026-08');
        expect(getPayCycleYearMonthFromUnixTime(0, 26)).toBe('');
    });
});

describe('getAllPayCyclesStartAndEndUnixTimes', () => {
    const timezone = 'Asia/Shanghai';

    beforeEach(() => {
        moment.tz.setDefault(timezone);
    });

    it('should return pay cycles from the 26th of the previous month to the 25th', () => {
        const cycles = getAllPayCyclesStartAndEndUnixTimes('2026-01', '2026-03', 26);

        expect(cycles.map(cycle => ({ year: cycle.year, month0base: cycle.month0base, minUnixTime: cycle.minUnixTime, maxUnixTime: cycle.maxUnixTime }))).toEqual([
            { year: 2026, month0base: 0, minUnixTime: toUnixTime('2025-12-26 00:00:00', timezone), maxUnixTime: toUnixTime('2026-01-25 23:59:59', timezone) },
            { year: 2026, month0base: 1, minUnixTime: toUnixTime('2026-01-26 00:00:00', timezone), maxUnixTime: toUnixTime('2026-02-25 23:59:59', timezone) },
            { year: 2026, month0base: 2, minUnixTime: toUnixTime('2026-02-26 00:00:00', timezone), maxUnixTime: toUnixTime('2026-03-25 23:59:59', timezone) }
        ]);
    });

    it('should return calendar months when the pay cycle starts on the 1st', () => {
        const cycles = getAllPayCyclesStartAndEndUnixTimes('2026-02', '2026-02', 1);

        expect(cycles.length).toBe(1);
        expect(cycles[0]?.minUnixTime).toBe(toUnixTime('2026-02-01 00:00:00', timezone));
        expect(cycles[0]?.maxUnixTime).toBe(toUnixTime('2026-02-28 23:59:59', timezone));
    });

    it('should handle daylight saving time changes inside a pay cycle (America/New_York)', () => {
        moment.tz.setDefault('America/New_York');
        const cycles = getAllPayCyclesStartAndEndUnixTimes('2026-03', '2026-03', 26);

        expect(cycles[0]?.minUnixTime).toBe(toUnixTime('2026-02-26 00:00:00', 'America/New_York'));
        expect(cycles[0]?.maxUnixTime).toBe(toUnixTime('2026-03-25 23:59:59', 'America/New_York'));
    });
});

describe('pay cycle date ranges', () => {
    const timezone = 'Asia/Shanghai';

    beforeEach(() => {
        vi.useFakeTimers();
        moment.tz.setDefault(timezone);
    });

    it('should return this and last pay cycle before the start day', () => {
        setPayCycleStartDay(26);
        setToday('2026-12-02 10:00:00', timezone);

        expect(getDateRangeByDateType(DateRange.ThisPayCycle.type, firstDayOfWeek, fiscalYearStart)).toEqual({
            dateType: DateRange.ThisPayCycle.type,
            minTime: toUnixTime('2026-11-26 00:00:00', timezone),
            maxTime: toUnixTime('2026-12-25 23:59:59', timezone)
        });

        expect(getDateRangeByDateType(DateRange.LastPayCycle.type, firstDayOfWeek, fiscalYearStart)).toEqual({
            dateType: DateRange.LastPayCycle.type,
            minTime: toUnixTime('2026-10-26 00:00:00', timezone),
            maxTime: toUnixTime('2026-11-25 23:59:59', timezone)
        });
    });

    it('should start a new pay cycle on the start day and cross the year end', () => {
        setPayCycleStartDay(26);
        setToday('2026-12-26 00:00:00', timezone);

        expect(getDateRangeByDateType(DateRange.ThisPayCycle.type, firstDayOfWeek, fiscalYearStart)).toEqual({
            dateType: DateRange.ThisPayCycle.type,
            minTime: toUnixTime('2026-12-26 00:00:00', timezone),
            maxTime: toUnixTime('2027-01-25 23:59:59', timezone)
        });
    });

    it('should handle a pay cycle that covers February', () => {
        setPayCycleStartDay(26);
        setToday('2027-03-10 08:00:00', timezone);

        expect(getDateRangeByDateType(DateRange.ThisPayCycle.type, firstDayOfWeek, fiscalYearStart)).toEqual({
            dateType: DateRange.ThisPayCycle.type,
            minTime: toUnixTime('2027-02-26 00:00:00', timezone),
            maxTime: toUnixTime('2027-03-25 23:59:59', timezone)
        });
    });

    it('should be the same as this month and last month when the pay cycle starts on the 1st', () => {
        setToday('2026-12-02 10:00:00', timezone);

        const thisMonth = getDateRangeByDateType(DateRange.ThisMonth.type, firstDayOfWeek, fiscalYearStart);
        const lastMonth = getDateRangeByDateType(DateRange.LastMonth.type, firstDayOfWeek, fiscalYearStart);
        const thisPayCycle = getDateRangeByDateType(DateRange.ThisPayCycle.type, firstDayOfWeek, fiscalYearStart);
        const lastPayCycle = getDateRangeByDateType(DateRange.LastPayCycle.type, firstDayOfWeek, fiscalYearStart);

        expect(thisPayCycle?.minTime).toBe(thisMonth?.minTime);
        expect(thisPayCycle?.maxTime).toBe(thisMonth?.maxTime);
        expect(lastPayCycle?.minTime).toBe(lastMonth?.minTime);
        expect(lastPayCycle?.maxTime).toBe(lastMonth?.maxTime);

        // "This month" is listed first, so a calendar month is still recognised as "This month"
        expect(getDateTypeByDateRange(thisMonth!.minTime, thisMonth!.maxTime, firstDayOfWeek, fiscalYearStart, DateRangeScene.Normal)).toBe(DateRange.ThisMonth.type);
    });

    it('should recognise pay cycle ranges and move between them with previous / next', () => {
        setPayCycleStartDay(26);
        setToday('2026-12-02 10:00:00', timezone);

        const thisPayCycle = getDateRangeByDateType(DateRange.ThisPayCycle.type, firstDayOfWeek, fiscalYearStart)!;

        expect(getDateTypeByDateRange(thisPayCycle.minTime, thisPayCycle.maxTime, firstDayOfWeek, fiscalYearStart, DateRangeScene.Normal)).toBe(DateRange.ThisPayCycle.type);

        const previous = getShiftedDateRangeAndDateType(thisPayCycle.minTime, thisPayCycle.maxTime, -1, firstDayOfWeek, fiscalYearStart, DateRangeScene.Normal);

        expect(previous).toEqual({
            dateType: DateRange.LastPayCycle.type,
            minTime: toUnixTime('2026-10-26 00:00:00', timezone),
            maxTime: toUnixTime('2026-11-25 23:59:59', timezone)
        });

        const next = getShiftedDateRangeAndDateType(thisPayCycle.minTime, thisPayCycle.maxTime, 1, firstDayOfWeek, fiscalYearStart, DateRangeScene.Normal);

        expect(next).toEqual({
            dateType: DateRange.Custom.type,
            minTime: toUnixTime('2026-12-26 00:00:00', timezone),
            maxTime: toUnixTime('2027-01-25 23:59:59', timezone)
        });
    });
});
