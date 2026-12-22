import { describe, expect, test, vi } from 'vitest';

vi.mock('@/lib/services.ts', () => ({
    default: {
        checkDuplicateTransactions: vi.fn()
    }
}));

vi.mock('@/lib/pdf.ts', () => ({
    convertPdfToImageFiles: vi.fn(),
    isPdfFile: vi.fn(),
    PdfPasswordCancelledError: class extends Error {},
    PdfTooManyPagesError: class extends Error {}
}));

import services from '@/lib/services.ts';
import { checkPossibleDuplicate, shouldAttachScannedPage } from '@/lib/statement_import.ts';
import { ImportTransaction, type ImportTransactionResponse } from '@/models/imported_transaction.ts';
import type { Account } from '@/models/account.ts';

function createRow(): ImportTransaction {
    return ImportTransaction.of({
        type: 3, // expense
        categoryId: '100',
        originalCategoryName: 'Petrol & Fuel',
        time: 1797851460,
        utcOffset: 480,
        sourceAccountId: '200',
        originalSourceAccountName: 'Card',
        originalSourceAccountCurrency: 'MYR',
        sourceAmount: 5000,
        comment: 'PETRONAS'
    } as ImportTransactionResponse, 0);
}

describe('shouldAttachScannedPage', () => {
    test('attaches a page with exactly one transaction (a receipt)', () => {
        expect(shouldAttachScannedPage(1, undefined)).toBe(true);
    });

    test('does not attach a page with several transactions or none (a statement, or nothing found)', () => {
        expect(shouldAttachScannedPage(0, undefined)).toBe(false);
        expect(shouldAttachScannedPage(2, undefined)).toBe(false);
        expect(shouldAttachScannedPage(25, undefined)).toBe(false);
    });

    test('does not attach pages read as statements of a chosen account', () => {
        expect(shouldAttachScannedPage(1, { id: '200', name: 'Card' } as Account)).toBe(false);
    });
});

describe('ImportTransaction.toCreateRequest', () => {
    test('sends no pictures by default', () => {
        expect(createRow().toCreateRequest().pictureIds).toEqual([]);
    });

    test('sends the attached receipt page', () => {
        const row = createRow();
        row.pictureIds = ['3860985317154619392'];
        expect(row.toCreateRequest().pictureIds).toEqual(['3860985317154619392']);
    });
});

describe('checkPossibleDuplicate', () => {
    test('returns the result of the duplicate check for one row', async () => {
        vi.mocked(services.checkDuplicateTransactions).mockResolvedValue({ data: { success: true, result: [true] } } as never);
        expect(await checkPossibleDuplicate(createRow())).toBe(true);

        vi.mocked(services.checkDuplicateTransactions).mockResolvedValue({ data: { success: true, result: [false] } } as never);
        expect(await checkPossibleDuplicate(createRow())).toBe(false);
    });

    test('does not flag the row when the check fails', async () => {
        vi.mocked(services.checkDuplicateTransactions).mockRejectedValue(new Error('network'));
        expect(await checkPossibleDuplicate(createRow())).toBe(false);
    });
});
