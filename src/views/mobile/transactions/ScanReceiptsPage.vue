<template>
    <f7-page>
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')" :class="{ 'disabled': recognizing || importing }"></f7-nav-left>
            <f7-nav-title :title="tt('Scan Receipts & Statements')"></f7-nav-title>
        </f7-navbar>

        <!-- AI reading is switched off on the server -->
        <f7-block strong inset class="margin-top" v-if="!aiEnabled">
            <p class="no-margin">{{ tt('AI reading of receipts and statements is not set up on the server yet.') }}</p>
        </f7-block>

        <!-- Step 1: choose files -->
        <template v-if="aiEnabled && step === 'chooseFiles'">
            <f7-list strong inset dividers class="margin-top">
                <f7-list-item link="#" :title="tt('Statement Account (Optional)')"
                              :footer="tt('Choose the account if these files are statements of one account')"
                              @click="showStatementAccountPopup = true">
                    <template #after>
                        <span style="white-space: normal; text-align: end">{{ statementAccount?.name ?? tt('None') }}</span>
                    </template>
                    <list-item-selection-popup value-type="item"
                                               key-field="id" value-field="id"
                                               title-field="name"
                                               :title="tt('Statement Account (Optional)')"
                                               :enable-filter="true"
                                               :filter-placeholder="tt('Find account')"
                                               :filter-no-items-text="tt('No available account')"
                                               :items="statementAccountOptions"
                                               v-model:show="showStatementAccountPopup"
                                               v-model="statementAccountId">
                    </list-item-selection-popup>
                </f7-list-item>
            </f7-list>

            <f7-block-title>{{ tt('Files') }}</f7-block-title>
            <f7-list strong inset dividers>
                <f7-list-item :key="index" v-for="(file, index) in imageFiles" :title="file.name">
                    <template #media>
                        <img class="scan-receipt-thumbnail" :src="previewUrls[index]" alt="" />
                    </template>
                    <template #after>
                        <f7-link icon-f7="trash" :aria-label="tt('Remove')" @click="removeFile(index)"></f7-link>
                    </template>
                </f7-list-item>
                <f7-list-button :class="{ 'disabled': openingFiles }" @click="chooseFiles">
                    <f7-preloader size="18" class="margin-right-half" v-if="openingFiles"></f7-preloader>
                    {{ tt('Add Photos or PDF') }}
                </f7-list-button>
            </f7-list>
            <f7-block class="no-margin-top text-color-gray" style="font-size: 13px">
                <p class="no-margin">{{ tt('Add photos or screenshots of receipts and statements, or PDF files. Each PDF page is read separately.') }}</p>
                <p class="margin-top-half no-margin-bottom">{{ tt('Uploaded image and personal data will be sent to the large language model, please be aware of potential privacy risks.') }}</p>
            </f7-block>

            <f7-block>
                <f7-button large fill :class="{ 'disabled': !imageFiles.length || openingFiles }" @click="recognize">{{ tt('Read with AI') }}</f7-button>
            </f7-block>
        </template>

        <!-- Step 2: reading -->
        <template v-if="aiEnabled && step === 'recognizing'">
            <f7-block strong inset class="margin-top text-align-center">
                <p>{{ tt('format.misc.readingFileProgress', { current: Math.min(recognizedCount + 1, imageFiles.length), total: imageFiles.length }) }}</p>
                <f7-progressbar :progress="imageFiles.length ? Math.round(recognizedCount * 100 / imageFiles.length) : 0"></f7-progressbar>
                <p class="text-color-gray" style="font-size: 13px">{{ tt('This can take a minute for a long statement.') }}</p>
            </f7-block>
            <f7-block>
                <f7-button large @click="cancelRecognize">{{ tt('Cancel') }}</f7-button>
            </f7-block>
        </template>

        <!-- Step 3: review -->
        <template v-if="aiEnabled && step === 'review'">
            <f7-block class="margin-top-half margin-bottom-half text-color-gray" style="font-size: 13px">
                {{ tt('format.misc.scanReviewSummary', { found: rows.length, selected: selectedRows.length }) }}
                <span v-if="failedFileCount > 0" class="text-color-red"> {{ tt('format.misc.scanFailedFiles', { count: failedFileCount }) }}</span>
            </f7-block>
            <f7-list strong inset dividers media-list>
                <f7-list-item checkbox :key="row.index" v-for="row in rows"
                              :checked="row.selected"
                              :disabled="!row.valid"
                              @change="row.selected = ($event.target as HTMLInputElement).checked">
                    <template #title>
                        <div style="white-space: normal">{{ row.comment || getCategoryName(row) || tt('No description') }}</div>
                    </template>
                    <template #after>
                        <span :class="getAmountClass(row)">{{ getDisplayAmount(row) }}</span>
                    </template>
                    <template #subtitle>
                        <div style="white-space: normal">{{ getDisplayDate(row) }} · {{ getCategoryName(row) || tt('No category') }} · {{ getAccountName(row) || tt('No account') }}</div>
                    </template>
                    <template #text>
                        <div class="display-flex" style="gap: 6px; flex-wrap: wrap">
                            <f7-chip color="orange" :text="tt('Possible Duplicate')" v-if="row.possibleDuplicate"></f7-chip>
                            <f7-chip color="red" :text="tt('Needs details')" v-if="!row.valid"></f7-chip>
                            <f7-chip :text="tt('Receipt attached')" v-if="rowPageFiles.has(row.index)">
                                <template #media><f7-icon f7="paperclip" size="14px"></f7-icon></template>
                            </f7-chip>
                            <f7-link :text="tt('Edit')" @click.stop.prevent="editRow(row)"></f7-link>
                        </div>
                    </template>
                </f7-list-item>
            </f7-list>
            <f7-block class="text-color-gray" style="font-size: 13px" v-if="rows.some(row => row.possibleDuplicate)">
                {{ tt('Possible duplicates match an existing transaction with the same account, type and amount within 3 days, so they are not ticked.') }}
            </f7-block>
            <f7-block>
                <f7-button large fill :class="{ 'disabled': !selectedRows.length || importing }" @click="importSelected">
                    {{ tt('format.misc.addSelectedTransactions', { count: selectedRows.length }) }}
                </f7-button>
                <f7-button large class="margin-top" :class="{ 'disabled': importing }" @click="startOver">{{ tt('Start Over') }}</f7-button>
            </f7-block>
        </template>

        <list-item-selection-popup value-type="item"
                                   key-field="id" value-field="id"
                                   title-field="name"
                                   :title="tt('Category')"
                                   :enable-filter="true"
                                   :filter-placeholder="tt('Find category')"
                                   :filter-no-items-text="tt('No available category')"
                                   :items="editingRowCategoryOptions"
                                   v-model:show="showCategoryPopup"
                                   :model-value="editingRow?.categoryId ?? ''"
                                   @update:model-value="setEditingRowCategory">
        </list-item-selection-popup>
        <list-item-selection-popup value-type="item"
                                   key-field="id" value-field="id"
                                   title-field="name"
                                   :title="tt('Account')"
                                   :enable-filter="true"
                                   :filter-placeholder="tt('Find account')"
                                   :filter-no-items-text="tt('No available account')"
                                   :items="statementAccountOptions"
                                   v-model:show="showAccountPopup"
                                   :model-value="editingRow?.sourceAccountId ?? ''"
                                   @update:model-value="setEditingRowAccount">
        </list-item-selection-popup>
        <list-item-selection-popup value-type="item"
                                   key-field="id" value-field="id"
                                   title-field="name"
                                   :title="tt('Destination Account')"
                                   :enable-filter="true"
                                   :filter-placeholder="tt('Find account')"
                                   :filter-no-items-text="tt('No available account')"
                                   :items="statementAccountOptions"
                                   v-model:show="showDestinationAccountPopup"
                                   :model-value="editingRow?.destinationAccountId ?? ''"
                                   @update:model-value="setEditingRowDestinationAccount">
        </list-item-selection-popup>

        <number-pad-sheet :min-value="TRANSACTION_MIN_AMOUNT"
                          :max-value="TRANSACTION_MAX_AMOUNT"
                          :currency="editingRowCurrency"
                          :hint="tt('Amount')"
                          v-model:show="showAmountSheet"
                          :model-value="editingRow?.sourceAmount ?? 0"
                          @update:model-value="setEditingRowAmount">
        </number-pad-sheet>
        <date-time-selection-sheet :timezone-utc-offset="editingRow?.utcOffset ?? 0"
                                   v-model:show="showDateTimeSheet"
                                   :model-value="editingRow?.time ?? 0"
                                   @update:model-value="setEditingRowTime">
        </date-time-selection-sheet>

        <f7-actions close-by-outside-click close-on-escape :opened="showEditActions" @actions:closed="showEditActions = false">
            <f7-actions-group>
                <f7-actions-button @click="showAmountSheet = true">{{ tt('Change Amount') }}</f7-actions-button>
                <f7-actions-button @click="showDateTimeSheet = true">{{ tt('Change Date & Time') }}</f7-actions-button>
                <f7-actions-button @click="editRowDescription">{{ tt('Change Description') }}</f7-actions-button>
                <f7-actions-button @click="showCategoryPopup = true" v-if="editingRow && editingRow.type !== TransactionType.ModifyBalance">{{ tt('Change Category') }}</f7-actions-button>
                <f7-actions-button @click="showAccountPopup = true">{{ editingRow?.type === TransactionType.Transfer ? tt('Change Source Account') : tt('Change Account') }}</f7-actions-button>
                <f7-actions-button @click="showDestinationAccountPopup = true" v-if="editingRow?.type === TransactionType.Transfer">{{ tt('Change Destination Account') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <input ref="fileInput" type="file" multiple style="display: none"
               accept="image/*,.pdf,application/pdf"
               @change="onFilesChosen($event)" />
    </f7-page>
</template>

<script setup lang="ts">
import { ref, computed, useTemplateRef, onBeforeUnmount } from 'vue';
import type { Router } from 'framework7/types';
import { f7ready } from 'framework7-vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useUserStore } from '@/stores/user.ts';
import { useSettingsStore } from '@/stores/setting.ts';

import { TransactionType } from '@/core/transaction.ts';
import { TRANSACTION_MIN_AMOUNT, TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import { ImageUploadQualityType } from '@/core/image.ts';
import { KnownFileType } from '@/core/file.ts';
import { ImportTransaction } from '@/models/imported_transaction.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';
import { transactionTypeToCategoryType } from '@/lib/category.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { isTransactionFromAIImageRecognitionEnabled } from '@/lib/server_settings.ts';
import { compressJpgImageByQuality } from '@/lib/ui/common.ts';
import { isEnableAnimate } from '@/lib/settings.ts';
import {
    applyStatementAccount,
    checkPossibleDuplicate,
    buildStatementAdditionalPrompt,
    expandReceiptAndStatementFiles,
    selectRowsAndMarkPossibleDuplicates,
    shouldAttachScannedPage
} from '@/lib/statement_import.ts';

// Receipts and statements (fork addition): read photos, screenshots and PDF files with AI on the phone,
// check the rows and add the ticked ones in one go

type ScanStep = 'chooseFiles' | 'recognizing' | 'review';

interface IdAndName {
    readonly id: string;
    readonly name: string;
}

const props = defineProps<{
    f7router: Router.Router;
}>();

const { tt, te, formatDateTimeToShortDate, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();
const { showToast, showAlert, showConfirm, showPrompt } = useI18nUIComponents();

const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const transactionTagsStore = useTransactionTagsStore();
const transactionsStore = useTransactionsStore();
const userStore = useUserStore();
const settingsStore = useSettingsStore();

const fileInput = useTemplateRef<HTMLInputElement>('fileInput');

const aiEnabled = isTransactionFromAIImageRecognitionEnabled();
const step = ref<ScanStep>('chooseFiles');
const statementAccountId = ref<string>('');
const imageFiles = ref<File[]>([]);
const previewUrls = ref<string[]>([]);
const openingFiles = ref<boolean>(false);
const recognizing = ref<boolean>(false);
const recognizedCount = ref<number>(0);
const failedFileCount = ref<number>(0);
const importing = ref<boolean>(false);
const rows = ref<ImportTransaction[]>([]);
const editingRow = ref<ImportTransaction | null>(null);
const showStatementAccountPopup = ref<boolean>(false);
const showEditActions = ref<boolean>(false);
const showCategoryPopup = ref<boolean>(false);
const showAccountPopup = ref<boolean>(false);
const showDestinationAccountPopup = ref<boolean>(false);
const showAmountSheet = ref<boolean>(false);
const showDateTimeSheet = ref<boolean>(false);

// receipts only: the scanned page each receipt row was read from (by row index), attached when the row is added
const rowPageFiles = ref<Map<number, File>>(new Map());

let cancelRecognizingUuid: string = '';

const statementAccountOptions = computed<IdAndName[]>(() => accountsStore.allVisiblePlainAccounts.map(account => ({ id: account.id, name: account.name })));
const statementAccount = computed(() => statementAccountId.value ? accountsStore.allAccountsMap[statementAccountId.value] : undefined);
const selectedRows = computed<ImportTransaction[]>(() => rows.value.filter(row => row.selected && row.valid));
const editingRowCurrency = computed<string>(() => editingRow.value ? getRowCurrency(editingRow.value) : userStore.currentUserDefaultCurrency);

const editingRowCategoryOptions = computed<IdAndName[]>(() => {
    const row = editingRow.value;

    if (!row) {
        return [];
    }

    const categoryType = transactionTypeToCategoryType(row.type);
    const categories = categoryType ? transactionCategoriesStore.allTransactionCategories[categoryType] ?? [] : [];
    const options: IdAndName[] = [];

    for (const category of categories) {
        if (!category.visible) {
            continue;
        }

        for (const subCategory of category.subCategories ?? []) {
            if (subCategory.visible) {
                options.push({ id: subCategory.id, name: `${category.name} > ${subCategory.name}` });
            }
        }
    }

    return options;
});

function askPdfPassword(fileName: string, incorrectPassword: boolean): Promise<string | null> {
    return new Promise(resolve => {
        f7ready(f7 => {
            const message = incorrectPassword ? tt('The password is incorrect. Please try again.') : tt('This PDF is protected with a password. Enter it to open the file.');

            f7.dialog.create({
                title: fileName,
                text: message,
                content: '<div class="dialog-input-field input"><input type="password" class="dialog-input" autocomplete="off"></div>',
                animate: isEnableAnimate(),
                buttons: [
                    {
                        text: tt('Cancel'),
                        onClick: () => resolve(null)
                    },
                    {
                        text: tt('Open'),
                        strong: true,
                        onClick: dialog => resolve(dialog.$el.find('.dialog-input').val() || null)
                    }
                ]
            }).open();
        });
    });
}

function chooseFiles(): void {
    fileInput.value?.click();
}

function onFilesChosen(event: Event): void {
    const el = event.target as HTMLInputElement;

    if (!el.files || !el.files.length) {
        return;
    }

    const files = Array.from(el.files);
    el.value = '';
    openingFiles.value = true;

    expandReceiptAndStatementFiles(files, askPdfPassword).then(result => {
        openingFiles.value = false;

        for (const file of result.imageFiles) {
            imageFiles.value.push(file);
            previewUrls.value.push(URL.createObjectURL(file));
        }

        if (result.errors.length) {
            // the technical reason (if any) goes after the message, so a screenshot shows why the file could not be opened
            const details = result.errorDetails.length ? `\n(${result.errorDetails.join('; ')})` : '';
            showAlert(result.errors.map(error => te(error)).join('\n') + details);
        }
    });
}

function removeFile(index: number): void {
    const url = previewUrls.value[index];

    if (url) {
        URL.revokeObjectURL(url);
    }

    imageFiles.value.splice(index, 1);
    previewUrls.value.splice(index, 1);
}

function recognizeFile(file: File, additionalPrompt: string | undefined): Promise<ImportTransaction[]> {
    return compressJpgImageByQuality(file, ImageUploadQualityType.FHD1080P).then(blob => {
        cancelRecognizingUuid = generateRandomUUID();

        return transactionsStore.parseImportTransaction({
            fileType: 'ai_image',
            aiAdditionalPrompt: additionalPrompt,
            importFile: KnownFileType.JPG.createFileFromBlob(blob, 'image'),
            cancelableUuid: cancelRecognizingUuid
        });
    }).then(response => (response.items || []).map(item => ImportTransaction.of(item, 0)));
}

async function recognize(): Promise<void> {
    if (!imageFiles.value.length) {
        return;
    }

    step.value = 'recognizing';
    recognizing.value = true;
    recognizedCount.value = 0;
    failedFileCount.value = 0;

    const additionalPrompt = buildStatementAdditionalPrompt(statementAccount.value, undefined);
    const allRows: ImportTransaction[] = [];
    const pageFiles = new Map<number, File>();
    let lastError: unknown = null;

    for (const file of imageFiles.value) {
        if (!recognizing.value) {
            return;
        }

        try {
            const fileRows = await recognizeFile(file, additionalPrompt);

            if (shouldAttachScannedPage(fileRows.length, statementAccount.value)) {
                pageFiles.set(allRows.length, file);
            }

            for (const row of fileRows) {
                row.index = allRows.length;
                allRows.push(row);
            }
        } catch (error) {
            failedFileCount.value++;
            lastError = error;
        }

        recognizedCount.value++;
    }

    if (!recognizing.value) {
        return;
    }

    recognizing.value = false;

    if (!allRows.length) {
        step.value = 'chooseFiles';
        const error = lastError as { message?: string, error?: { errorMessage?: string } } | null;
        showAlert(error?.error?.errorMessage ? `error.${error.error.errorMessage}` : (error?.message || 'No data to import'));
        return;
    }

    applyStatementAccount(allRows, statementAccount.value);
    const duplicateCount = await selectRowsAndMarkPossibleDuplicates(allRows);

    rows.value = allRows;
    rowPageFiles.value = pageFiles;
    step.value = 'review';

    if (duplicateCount > 0) {
        showToast(tt('format.misc.possibleDuplicatesFound', { count: duplicateCount }));
    }
}

function cancelRecognize(): void {
    recognizing.value = false;

    if (cancelRecognizingUuid) {
        transactionsStore.cancelRecognizeReceiptImage(cancelRecognizingUuid);
    }

    step.value = 'chooseFiles';
    showToast('User Canceled');
}

function startOver(): void {
    showConfirm('Are you sure you want to discard the transactions found?', () => {
        rows.value = [];
        rowPageFiles.value = new Map();
        step.value = 'chooseFiles';
    });
}

function editRow(row: ImportTransaction): void {
    editingRow.value = row;
    showEditActions.value = true;
}

function refreshEditingRow(): void {
    const row = editingRow.value;

    if (!row) {
        return;
    }

    const wasValid = row.valid;
    row.valid = row.isTransactionValid();

    // a row that just became complete is ticked, unless it may be a duplicate
    if (!wasValid && row.valid && !row.possibleDuplicate) {
        row.selected = true;
    } else if (!row.valid) {
        row.selected = false;
    }
}

function setEditingRowCategory(categoryId: string): void {
    if (editingRow.value) {
        editingRow.value.categoryId = categoryId;
        editingRow.value.actualCategoryName = transactionCategoriesStore.allTransactionCategoriesMap[categoryId]?.name ?? '';
        refreshEditingRow();
    }
}

function setEditingRowAccount(accountId: string): void {
    if (editingRow.value) {
        editingRow.value.sourceAccountId = accountId;
        editingRow.value.actualSourceAccountName = accountsStore.allAccountsMap[accountId]?.name ?? '';
        refreshEditingRow();
        recheckPossibleDuplicate(editingRow.value);
    }
}

function setEditingRowDestinationAccount(accountId: string): void {
    if (editingRow.value) {
        editingRow.value.destinationAccountId = accountId;
        editingRow.value.actualDestinationAccountName = accountsStore.allAccountsMap[accountId]?.name ?? '';

        if (!editingRow.value.destinationAmount) {
            editingRow.value.destinationAmount = editingRow.value.sourceAmount;
        }

        refreshEditingRow();
        recheckPossibleDuplicate(editingRow.value);
    }
}

function setEditingRowAmount(amount: number): void {
    const row = editingRow.value;

    if (!row) {
        return;
    }

    // a transfer whose two amounts were the same keeps them the same
    if (row.type === TransactionType.Transfer && row.destinationAmount === row.sourceAmount) {
        row.destinationAmount = amount;
    }

    row.sourceAmount = amount;
    refreshEditingRow();
    recheckPossibleDuplicate(row);
}

function setEditingRowTime(unixTime: number): void {
    const row = editingRow.value;

    if (!row) {
        return;
    }

    row.time = unixTime;
    refreshEditingRow();
    recheckPossibleDuplicate(row);
}

function editRowDescription(): void {
    const row = editingRow.value;

    if (!row) {
        return;
    }

    showPrompt('Description', row.comment, value => {
        row.comment = (value ?? '').trim();
        refreshEditingRow();
    });
}

// after the amount, date or account of a row changes, it may now look like (or no longer look like) an existing transaction
function recheckPossibleDuplicate(row: ImportTransaction): void {
    checkPossibleDuplicate(row).then(isDuplicate => {
        const wasDuplicate = row.possibleDuplicate;
        row.possibleDuplicate = isDuplicate;

        if (isDuplicate && !wasDuplicate) {
            row.selected = false;
        } else if (!isDuplicate && wasDuplicate && row.valid) {
            row.selected = true;
        }
    });
}

// receipts only: uploads the scanned page of each ticked receipt row, so it is attached when the row is added.
// A row keeps its picture id, so trying again after an error does not upload the page twice.
async function uploadReceiptPages(transactions: ImportTransaction[]): Promise<void> {
    const quality = ImageUploadQualityType.valueOf(settingsStore.appSettings.transactionPictureQuality) ?? ImageUploadQualityType.Default;

    for (const row of transactions) {
        const pageFile = rowPageFiles.value.get(row.index);

        if (!pageFile || row.pictureIds.length) {
            continue;
        }

        const blob = await compressJpgImageByQuality(pageFile, quality);
        const pictureInfo = await transactionsStore.uploadTransactionPicture({
            pictureFile: KnownFileType.JPG.createFileFromBlob(blob, 'image')
        });

        row.pictureIds = [pictureInfo.pictureId];
    }
}

async function importSelected(): Promise<void> {
    const transactions = selectedRows.value;

    if (!transactions.length || importing.value) {
        return;
    }

    importing.value = true;

    try {
        await uploadReceiptPages(transactions);
    } catch (error) {
        importing.value = false;
        const reason = (error as { message?: string } | null)?.message;
        showAlert(tt('Unable to attach the receipt. Please try again.') + (reason ? `\n(${te(reason)})` : ''));
        return;
    }

    transactionsStore.importTransactions({
        transactions: transactions,
        clientSessionId: generateRandomUUID()
    }).then(() => {
        importing.value = false;
        accountsStore.updateAccountListInvalidState(true);
        transactionsStore.updateTransactionListInvalidState(true);
        showToast(tt('format.misc.youHaveAddedTransactions', { count: transactions.length }));
        props.f7router.back();
    }).catch(error => {
        importing.value = false;

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function getCategoryName(row: ImportTransaction): string {
    if (row.categoryId && row.categoryId !== '0') {
        return transactionCategoriesStore.allTransactionCategoriesMap[row.categoryId]?.name ?? row.actualCategoryName;
    }

    return '';
}

function getAccountName(row: ImportTransaction): string {
    const sourceName = row.sourceAccountId && row.sourceAccountId !== '0' ? accountsStore.allAccountsMap[row.sourceAccountId]?.name ?? '' : '';

    if (row.type !== TransactionType.Transfer) {
        return sourceName;
    }

    const destinationName = row.destinationAccountId && row.destinationAccountId !== '0' ? accountsStore.allAccountsMap[row.destinationAccountId]?.name ?? '' : '';
    return `${sourceName || '?'} → ${destinationName || '?'}`;
}

function getDisplayDate(row: ImportTransaction): string {
    return formatDateTimeToShortDate(parseDateTimeFromUnixTimeWithTimezoneOffset(row.time, row.utcOffset));
}

function getRowCurrency(row: ImportTransaction): string {
    const account = row.sourceAccountId ? accountsStore.allAccountsMap[row.sourceAccountId] : undefined;
    return account?.currency || row.originalSourceAccountCurrency || userStore.currentUserDefaultCurrency;
}

function getDisplayAmount(row: ImportTransaction): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(row.sourceAmount), getRowCurrency(row));
}

function getAmountClass(row: ImportTransaction): string {
    if (row.type === TransactionType.Expense) {
        return 'text-expense';
    } else if (row.type === TransactionType.Income) {
        return 'text-income';
    }

    return '';
}

Promise.all([
    accountsStore.loadAllAccounts({ force: false }),
    transactionCategoriesStore.loadAllCategories({ force: false }),
    transactionTagsStore.loadAllTags({ force: false })
]).catch(error => {
    if (!error.processed) {
        showToast(error.message || error);
    }
});

onBeforeUnmount(() => {
    recognizing.value = false;

    for (const url of previewUrls.value) {
        URL.revokeObjectURL(url);
    }
});
</script>

<style>
.scan-receipt-thumbnail {
    width: 44px;
    height: 44px;
    object-fit: cover;
    border-radius: 6px;
}
</style>
