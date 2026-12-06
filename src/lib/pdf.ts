// PDF statements and receipts (fork addition): turns each page of a PDF into an image,
// so it can go through the same AI image recognition as receipt photos.
// pdf.js is loaded only when a PDF is actually opened, to keep the app itself small.

export const PDF_PAGE_IMAGE_MAX_LONG_EDGE: number = 2000;
export const PDF_MAX_PAGE_COUNT: number = 30;

export type PdfPasswordPrompt = (incorrectPassword: boolean) => Promise<string | null>;

export class PdfPasswordCancelledError extends Error {
    public constructor() {
        super('PDF password is required');
        this.name = 'PdfPasswordCancelledError';
    }
}

export class PdfTooManyPagesError extends Error {
    public readonly pageCount: number;

    public constructor(pageCount: number) {
        super('PDF has too many pages');
        this.name = 'PdfTooManyPagesError';
        this.pageCount = pageCount;
    }
}

export function isPdfFile(file: File): boolean {
    return file.type === 'application/pdf' || file.name.toLowerCase().endsWith('.pdf');
}

export function getPdfPageImageFileName(pdfFileName: string, pageNumber: number): string {
    const baseName = pdfFileName.replace(/\.pdf$/i, '');
    return `${baseName} (page ${pageNumber}).jpg`;
}

export function getPdfPageRenderScale(pageWidth: number, pageHeight: number, maxLongEdge: number = PDF_PAGE_IMAGE_MAX_LONG_EDGE): number {
    const longEdge = Math.max(pageWidth, pageHeight);

    if (longEdge <= 0) {
        return 1;
    }

    return maxLongEdge / longEdge;
}

/**
 * Renders every page of the PDF to a JPEG image file.
 * For a password-protected PDF, askPassword is called (again with incorrectPassword = true after a wrong password);
 * returning null cancels and rejects with PdfPasswordCancelledError.
 */
export async function convertPdfToImageFiles(file: File, askPassword: PdfPasswordPrompt): Promise<File[]> {
    // the "legacy" build fills in very new JavaScript features (such as Map.getOrInsertComputed and Math.sumPrecise)
    // that iPhone Safari does not have yet; the default build uses them directly, so it fails to open PDFs there
    const pdfjs = await import('pdfjs-dist/legacy/build/pdf.mjs');
    const workerUrl = (await import('pdfjs-dist/legacy/build/pdf.worker.min.mjs?url')).default;

    if (pdfjs.GlobalWorkerOptions.workerSrc !== workerUrl) {
        pdfjs.GlobalWorkerOptions.workerSrc = workerUrl;
    }

    const data = new Uint8Array(await file.arrayBuffer());
    const loadingTask = pdfjs.getDocument({ data });
    let passwordCancelled = false;

    loadingTask.onPassword = (updatePassword: (password: string) => void, reason: number) => {
        askPassword(reason === pdfjs.PasswordResponses.INCORRECT_PASSWORD).then(password => {
            if (password === null) {
                passwordCancelled = true;
                loadingTask.destroy();
                return;
            }

            updatePassword(password);
        });
    };

    let pdfDocument;

    try {
        pdfDocument = await loadingTask.promise;
    } catch (error) {
        if (passwordCancelled) {
            throw new PdfPasswordCancelledError();
        }

        throw error;
    }

    try {
        if (pdfDocument.numPages > PDF_MAX_PAGE_COUNT) {
            throw new PdfTooManyPagesError(pdfDocument.numPages);
        }

        const imageFiles: File[] = [];

        for (let pageNumber = 1; pageNumber <= pdfDocument.numPages; pageNumber++) {
            const page = await pdfDocument.getPage(pageNumber);
            const baseViewport = page.getViewport({ scale: 1 });
            const viewport = page.getViewport({ scale: getPdfPageRenderScale(baseViewport.width, baseViewport.height) });

            const canvas = document.createElement('canvas');
            canvas.width = Math.ceil(viewport.width);
            canvas.height = Math.ceil(viewport.height);

            const context = canvas.getContext('2d');

            if (!context) {
                throw new Error('Unable to load image');
            }

            // statements are often transparent PDFs, so paint a white page first
            context.fillStyle = '#ffffff';
            context.fillRect(0, 0, canvas.width, canvas.height);

            await page.render({ canvas, canvasContext: context, viewport }).promise;

            const blob = await new Promise<Blob | null>(resolve => canvas.toBlob(resolve, 'image/jpeg', 0.9));
            page.cleanup();

            if (!blob) {
                throw new Error('Unable to load image');
            }

            imageFiles.push(new File([blob], getPdfPageImageFileName(file.name, pageNumber), { type: 'image/jpeg' }));
        }

        return imageFiles;
    } finally {
        await loadingTask.destroy();
    }
}
