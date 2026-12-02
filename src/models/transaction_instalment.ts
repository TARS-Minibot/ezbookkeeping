import type { TransactionCreateRequest } from './transaction.ts';

export interface TransactionInstalmentCreateRequest {
    readonly transaction: TransactionCreateRequest;
    readonly instalmentCount: number;
    readonly frequencyType: number;
    readonly postingMode: number;
}

export interface TransactionInstalmentSettleRequest {
    readonly planId: string;
    readonly time: number;
    readonly utcOffset: number;
    readonly amount: number;
    readonly clientSessionId?: string;
}

export interface TransactionInstalmentDeleteRequest {
    readonly planId: string;
}

export interface TransactionInstalmentPaymentResponse {
    readonly transactionId?: string; // empty for a payment that will be added on its due date
    readonly instalmentNumber: number;
    readonly time: number;
    readonly utcOffset: number;
    readonly amount: number;
    readonly accountId: string;
    readonly posted: boolean;
}

export interface TransactionInstalmentPlanInfoResponse {
    readonly exists: boolean;
    readonly planId?: string;
    readonly totalAmount?: number;
    readonly instalmentCount?: number;
    readonly frequencyType?: number;
    readonly comment?: string;
    readonly postingMode?: number;
    readonly accountId?: string;
    readonly categoryId?: string;
    readonly settled?: boolean;
    readonly settledTransactionId?: string;
    readonly currentNumber: number;
    readonly payments?: TransactionInstalmentPaymentResponse[];
}
