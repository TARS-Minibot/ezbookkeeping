// Receipts and statements (fork addition): helpers shared by the desktop import dialog and the mobile scan page

import { TransactionType } from '@/core/transaction.ts';
import type { Account } from '@/models/account.ts';
import type { ImportTransaction } from '@/models/imported_transaction.ts';
import type { TransactionDuplicateCheckItem } from '@/models/transaction_duplicate.ts';

import { convertPdfToImageFiles, isPdfFile, PdfPasswordCancelledError, PdfTooManyPagesError } from '@/lib/pdf.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

export const RECEIPT_AND_STATEMENT_FILE_EXTENSIONS: string = '.jpg,.jpeg,.png,.gif,.webp,.pdf';

export type PdfPasswordAsker = (fileName: string, incorrectPassword: boolean) => Promise<string | null>;

export interface ExpandedImportFiles {
    readonly imageFiles: File[];
    readonly errors: string[];
    // technical reasons for "Unable to open this PDF file" (not translated), to help find the cause
    readonly errorDetails: string[];
}

/**
 * Keeps image files as they are and turns each PDF into one image per page.
 * A PDF that cannot be opened is skipped and the reason is returned in errors (as a translatable message).
 */
export async function expandReceiptAndStatementFiles(files: File[], askPassword: PdfPasswordAsker): Promise<ExpandedImportFiles> {
    const imageFiles: File[] = [];
    const errors: string[] = [];
    const errorDetails: string[] = [];

    for (const file of files) {
        if (!isPdfFile(file)) {
            imageFiles.push(file);
            continue;
        }

        try {
            const pageImages = await convertPdfToImageFiles(file, incorrectPassword => askPassword(file.name, incorrectPassword));
            imageFiles.push(...pageImages);
        } catch (error) {
            if (error instanceof PdfPasswordCancelledError) {
                errors.push('A password is needed to open this PDF');
            } else if (error instanceof PdfTooManyPagesError) {
                errors.push('This PDF has too many pages. Split it into files of 30 pages or fewer');
            } else {
                logger.error('failed to open pdf file', error);
                errors.push('Unable to open this PDF file');
                errorDetails.push(error instanceof Error ? `${error.name}: ${error.message}` : String(error));
            }
        }
    }

    return { imageFiles, errors, errorDetails };
}

/**
 * Tells the AI which account a statement belongs to, followed by anything the user typed themselves
 */
export function buildStatementAdditionalPrompt(statementAccount: Account | undefined, userPrompt: string | undefined): string | undefined {
    const parts: string[] = [];

    if (statementAccount) {
        const name = statementAccount.name.replace(/"/g, '\'');
        parts.push(`These files are statements of the account "${name}". Use "${name}" as the account of every expense and income on them. A payment into this account is a transfer with "${name}" as the destination account.`);
    }

    if (userPrompt) {
        parts.push(userPrompt);
    }

    return parts.length ? parts.join('\n') : undefined;
}

/**
 * Puts every expense and income row on the statement's account, and fills in the missing side of a transfer
 */
export function applyStatementAccount(transactions: ImportTransaction[], statementAccount: Account | undefined): void {
    if (!statementAccount) {
        return;
    }

    for (const transaction of transactions) {
        if (transaction.type === TransactionType.Expense || transaction.type === TransactionType.Income) {
            transaction.sourceAccountId = statementAccount.id;
            transaction.actualSourceAccountName = statementAccount.name;
        } else if (transaction.type === TransactionType.Transfer) {
            const hasSource = !!transaction.sourceAccountId && transaction.sourceAccountId !== '0';
            const hasDestination = !!transaction.destinationAccountId && transaction.destinationAccountId !== '0';

            if (!hasDestination && transaction.sourceAccountId !== statementAccount.id) {
                transaction.destinationAccountId = statementAccount.id;
                transaction.actualDestinationAccountName = statementAccount.name;
            } else if (!hasSource && transaction.destinationAccountId !== statementAccount.id) {
                transaction.sourceAccountId = statementAccount.id;
                transaction.actualSourceAccountName = statementAccount.name;
            }

            if (!transaction.destinationAmount) {
                transaction.destinationAmount = transaction.sourceAmount;
            }
        }

        transaction.valid = transaction.isTransactionValid();
    }
}

export function getDuplicateCheckItem(transaction: ImportTransaction): TransactionDuplicateCheckItem {
    return {
        type: transaction.type,
        time: transaction.time,
        sourceAccountId: transaction.sourceAccountId && transaction.sourceAccountId !== '0' ? transaction.sourceAccountId : '0',
        sourceAmount: transaction.sourceAmount,
        destinationAccountId: transaction.destinationAccountId && transaction.destinationAccountId !== '0' ? transaction.destinationAccountId : '0',
        destinationAmount: transaction.destinationAmount || 0
    };
}

/**
 * Ticks every complete row, except rows that look like a transaction that already exists, which are flagged and left unticked.
 * If the check cannot be done, every complete row is still ticked, so the import can go on.
 */
export async function selectRowsAndMarkPossibleDuplicates(transactions: ImportTransaction[]): Promise<number> {
    let duplicateFlags: boolean[] = [];

    if (transactions.length > 0) {
        try {
            const response = await services.checkDuplicateTransactions({
                items: transactions.map(transaction => getDuplicateCheckItem(transaction))
            });

            if (response.data && response.data.success && response.data.result) {
                duplicateFlags = response.data.result;
            }
        } catch (error) {
            logger.warn('failed to check duplicate transactions', error);
        }
    }

    let duplicateCount = 0;

    for (let i = 0; i < transactions.length; i++) {
        const transaction = transactions[i] as ImportTransaction;
        transaction.possibleDuplicate = !!duplicateFlags[i];
        transaction.selected = transaction.valid && !transaction.possibleDuplicate;

        if (transaction.possibleDuplicate) {
            duplicateCount++;
        }
    }

    return duplicateCount;
}

/**
 * Receipts only: a scanned page is attached to the transaction found on it when it is the only one on the page
 * and no statement account was chosen. A page with several transactions, or of a chosen account, is a statement.
 */
export function shouldAttachScannedPage(transactionCountOnPage: number, statementAccount: Account | undefined): boolean {
    return transactionCountOnPage === 1 && !statementAccount;
}

/**
 * Checks one row again after its amount, date or account changed. If the check cannot be done, the row is not flagged.
 */
export async function checkPossibleDuplicate(transaction: ImportTransaction): Promise<boolean> {
    try {
        const response = await services.checkDuplicateTransactions({
            items: [getDuplicateCheckItem(transaction)]
        });

        return !!(response.data && response.data.success && response.data.result && response.data.result[0]);
    } catch (error) {
        logger.warn('failed to check duplicate transaction', error);
        return false;
    }
}
