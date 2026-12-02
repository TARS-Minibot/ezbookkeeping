import { describe, expect, test } from 'vitest';

import {
    TransactionInstalmentPostingMode,
    getTransactionInstalmentAmounts,
    isValidTransactionInstalmentCount
} from '@/core/transaction_instalment.ts';

describe('getTransactionInstalmentAmounts', () => {
    test('splits evenly when possible', () => {
        expect(getTransactionInstalmentAmounts(120000, 12)).toEqual(new Array(12).fill(10000));
    });

    test('adds the leftover cents to the first payment (same as the server)', () => {
        expect(getTransactionInstalmentAmounts(10000, 3)).toEqual([3334, 3333, 3333]);
        expect(getTransactionInstalmentAmounts(100000, 3)).toEqual([33334, 33333, 33333]);
    });

    test('always adds up to the total', () => {
        const amounts = getTransactionInstalmentAmounts(99999, 7);
        expect(amounts.reduce((sum, amount) => sum + amount, 0)).toBe(99999);
    });

    test('returns nothing for an invalid count', () => {
        expect(getTransactionInstalmentAmounts(100, 0)).toEqual([]);
        expect(getTransactionInstalmentAmounts(100, 1.5)).toEqual([]);
    });
});

describe('isValidTransactionInstalmentCount', () => {
    test('accepts 2 to 60 whole payments', () => {
        expect(isValidTransactionInstalmentCount(2)).toBe(true);
        expect(isValidTransactionInstalmentCount(60)).toBe(true);
        expect(isValidTransactionInstalmentCount(1)).toBe(false);
        expect(isValidTransactionInstalmentCount(61)).toBe(false);
        expect(isValidTransactionInstalmentCount(12.5)).toBe(false);
        expect(isValidTransactionInstalmentCount('12')).toBe(false);
    });
});

describe('TransactionInstalmentPostingMode.getDefault', () => {
    test('adds all payments now for credit cards and debts', () => {
        expect(TransactionInstalmentPostingMode.getDefault(true)).toBe(TransactionInstalmentPostingMode.AllAtOnce);
    });

    test('adds each payment on its due date for other accounts', () => {
        expect(TransactionInstalmentPostingMode.getDefault(false)).toBe(TransactionInstalmentPostingMode.OnDueDate);
    });

    test('uses the same numbers as the server', () => {
        expect(TransactionInstalmentPostingMode.AllAtOnce.type).toBe(1);
        expect(TransactionInstalmentPostingMode.OnDueDate.type).toBe(2);
    });
});
