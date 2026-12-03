import { describe, expect, test } from 'vitest';

import { getPdfPageImageFileName, getPdfPageRenderScale, isPdfFile } from '@/lib/pdf.ts';

describe('isPdfFile', () => {
    test('detects PDF files by type or extension', () => {
        expect(isPdfFile(new File([''], 'statement.pdf', { type: 'application/pdf' }))).toBe(true);
        expect(isPdfFile(new File([''], 'STATEMENT.PDF'))).toBe(true);
        expect(isPdfFile(new File([''], 'receipt.jpg', { type: 'image/jpeg' }))).toBe(false);
    });
});

describe('getPdfPageImageFileName', () => {
    test('names each page after the PDF', () => {
        expect(getPdfPageImageFileName('UOB Dec 2026.pdf', 2)).toBe('UOB Dec 2026 (page 2).jpg');
    });
});

describe('getPdfPageRenderScale', () => {
    test('scales the long edge of the page to the target size', () => {
        expect(getPdfPageRenderScale(595, 842, 2000)).toBeCloseTo(2000 / 842);
        expect(getPdfPageRenderScale(842, 595, 2000)).toBeCloseTo(2000 / 842);
        expect(getPdfPageRenderScale(0, 0, 2000)).toBe(1);
    });
});
