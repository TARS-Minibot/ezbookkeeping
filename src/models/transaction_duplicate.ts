// Duplicate check for imported statements (fork addition)

export interface TransactionDuplicateCheckItem {
    readonly type: number;
    readonly time: number;
    readonly sourceAccountId: string;
    readonly sourceAmount: number;
    readonly destinationAccountId: string;
    readonly destinationAmount: number;
}

export interface TransactionDuplicateCheckRequest {
    readonly items: TransactionDuplicateCheckItem[];
}
