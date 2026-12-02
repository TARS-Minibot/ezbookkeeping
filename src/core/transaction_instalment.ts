import type { TypeAndName } from './base.ts';

export const TRANSACTION_INSTALMENT_MIN_COUNT: number = 2;
export const TRANSACTION_INSTALMENT_MAX_COUNT: number = 60;
export const TRANSACTION_INSTALMENT_DEFAULT_COUNT: number = 12;
export const TRANSACTION_INSTALMENT_SETTLEMENT_NUMBER: number = 0;

export class TransactionInstalmentFrequencyType implements TypeAndName {
    private static readonly allInstances: TransactionInstalmentFrequencyType[] = [];
    private static readonly allInstancesByType: Record<number, TransactionInstalmentFrequencyType> = {};

    public static readonly Weekly = new TransactionInstalmentFrequencyType(1, 'Weekly');
    public static readonly Biweekly = new TransactionInstalmentFrequencyType(2, 'Every 2 Weeks');
    public static readonly Monthly = new TransactionInstalmentFrequencyType(3, 'Monthly');
    public static readonly Yearly = new TransactionInstalmentFrequencyType(4, 'Yearly');

    public static readonly Default = TransactionInstalmentFrequencyType.Monthly;

    public readonly type: number;
    public readonly name: string;

    private constructor(type: number, name: string) {
        this.type = type;
        this.name = name;

        TransactionInstalmentFrequencyType.allInstances.push(this);
        TransactionInstalmentFrequencyType.allInstancesByType[type] = this;
    }

    public static values(): TransactionInstalmentFrequencyType[] {
        return TransactionInstalmentFrequencyType.allInstances;
    }

    public static valueOf(type: number): TransactionInstalmentFrequencyType | undefined {
        return TransactionInstalmentFrequencyType.allInstancesByType[type];
    }
}

export class TransactionInstalmentPostingMode implements TypeAndName {
    private static readonly allInstances: TransactionInstalmentPostingMode[] = [];
    private static readonly allInstancesByType: Record<number, TransactionInstalmentPostingMode> = {};

    public static readonly AllAtOnce = new TransactionInstalmentPostingMode(1, 'Add all payments now', 'Your balance shows the full amount owed straight away');
    public static readonly OnDueDate = new TransactionInstalmentPostingMode(2, 'Add each payment on its due date', 'Your balance only goes down when a payment is due');

    public readonly type: number;
    public readonly name: string;
    public readonly description: string;

    private constructor(type: number, name: string, description: string) {
        this.type = type;
        this.name = name;
        this.description = description;

        TransactionInstalmentPostingMode.allInstances.push(this);
        TransactionInstalmentPostingMode.allInstancesByType[type] = this;
    }

    public static values(): TransactionInstalmentPostingMode[] {
        return TransactionInstalmentPostingMode.allInstances;
    }

    public static valueOf(type: number): TransactionInstalmentPostingMode | undefined {
        return TransactionInstalmentPostingMode.allInstancesByType[type];
    }

    /**
     * Credit cards and debts show the full amount owed at once,
     * other accounts (cash, bank, e-wallet, etc.) only lose money when a payment is due.
     */
    public static getDefault(isLiabilityAccount: boolean): TransactionInstalmentPostingMode {
        return isLiabilityAccount ? TransactionInstalmentPostingMode.AllAtOnce : TransactionInstalmentPostingMode.OnDueDate;
    }
}

export interface TransactionInstalmentOptions {
    readonly count: number;
    readonly frequencyType: number;
    readonly postingMode: number;
}

/**
 * Splits the total amount into payments, in the same way as the server does:
 * the amount is shared evenly and anything left over is added to the first payment.
 */
export function getTransactionInstalmentAmounts(totalAmount: number, count: number): number[] {
    if (!Number.isInteger(count) || count < 1) {
        return [];
    }

    const baseAmount = Math.trunc(totalAmount / count);
    const remainder = totalAmount - baseAmount * count;
    const amounts: number[] = new Array(count).fill(baseAmount);
    amounts[0] = baseAmount + remainder;

    return amounts;
}

export function isValidTransactionInstalmentCount(count: unknown): boolean {
    return typeof count === 'number' && Number.isInteger(count) && count >= TRANSACTION_INSTALMENT_MIN_COUNT && count <= TRANSACTION_INSTALMENT_MAX_COUNT;
}
