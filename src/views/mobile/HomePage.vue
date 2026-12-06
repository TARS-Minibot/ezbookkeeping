<template>
    <f7-page class="genkin-home-page" ptr @ptr:refresh="reload" @page:afterin="onPageAfterIn">
        <f7-navbar class="genkin-home-navbar" :outline="false">
            <f7-nav-left>
                <div class="genkin-home-brand">
                    <img alt="" aria-hidden="true" :src="APPLICATION_LOGO_PATH" />
                    <span class="genkin-display">{{ tt('global.app.title') }}</span>
                </div>
            </f7-nav-left>
            <f7-nav-right>
                <f7-link icon-only class="genkin-home-round-button"
                         :aria-label="showAmountInHomePage ? tt('Hide Amount') : tt('Show Amount')"
                         @click="showAmountInHomePage = !showAmountInHomePage">
                    <f7-icon :f7="showAmountInHomePage ? 'eye_slash' : 'eye'"></f7-icon>
                </f7-link>
                <f7-link icon-only class="genkin-home-round-button" href="/settings" :aria-label="tt('Settings')">
                    <f7-icon f7="gear_alt"></f7-icon>
                </f7-link>
            </f7-nav-right>
        </f7-navbar>

        <overview-dashboard :layout="layout" :loading="loading" @navigate="onNavigate" />

        <f7-toolbar tabbar icons bottom class="main-tabbar genkin-tabbar">
            <f7-link class="link" href="/transaction/list" :aria-label="tt('Details')">
                <f7-icon f7="square_list" aria-hidden="true"></f7-icon>
                <span class="tabbar-label">{{ tt('Details') }}</span>
            </f7-link>
            <f7-link class="link" href="/account/list" :aria-label="tt('Accounts')">
                <f7-icon f7="creditcard" aria-hidden="true"></f7-icon>
                <span class="tabbar-label">{{ tt('Accounts') }}</span>
            </f7-link>
            <!-- "homepage-add-button" must have the "dragenabled" class, otherwise the popover disappears immediately after the second long press -->
            <f7-link id="homepage-add-button" class="link dragenabled genkin-add-button"
                     href="/transaction/add"
                     :aria-label="tt('Add Transaction')"
                     @taphold="openTransactionTemplatePopover">
                <f7-icon f7="plus" aria-hidden="true"></f7-icon>
            </f7-link>
            <f7-link class="link" href="/transaction/instalments" :aria-label="tt('Instalments')">
                <f7-icon f7="calendar" aria-hidden="true"></f7-icon>
                <span class="tabbar-label">{{ tt('Instalments') }}</span>
            </f7-link>
            <f7-link class="link" href="/statistic/transaction" :aria-label="tt('Statistics')">
                <f7-icon f7="chart_pie" aria-hidden="true"></f7-icon>
                <span class="tabbar-label">{{ tt('Statistics') }}</span>
            </f7-link>
        </f7-toolbar>

        <f7-popover class="template-popover-menu" target-el="#homepage-add-button"
                    v-model:opened="showTransactionTemplatePopover">
            <f7-list dividers v-if="hasTransactionAddMenuItems">
                <f7-list-item key="AIClipboardTextRecognition" link="#" no-chevron popover-close
                              :title="tt('AI Clipboard Text Recognition')"
                              @click="addByRecognizingClipboardText"
                              v-if="isTransactionFromAITextRecognitionEnabled()">
                    <template #media>
                        <f7-icon f7="wand_stars"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item key="AIImageRecognition" link="#" no-chevron popover-close
                              :title="tt('AI Image Recognition')"
                              @click="showAIReceiptImageRecognitionSheet = true"
                              v-if="isTransactionFromAIImageRecognitionEnabled()">
                    <template #media>
                        <f7-icon f7="wand_stars"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item key="ScanReceiptsAndStatements" link="/transaction/scan" no-chevron popover-close
                              :title="tt('Scan Receipts & Statements')"
                              v-if="isTransactionFromAIImageRecognitionEnabled() && isDataImportingEnabled()">
                    <template #media>
                        <f7-icon f7="doc_text"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item popover-close :key="template.id" :title="template.name"
                              :link="'/transaction/add?templateId=' + template.id"
                              v-for="template in allNormalTransactionTemplates">
                    <template #media>
                        <f7-icon f7="doc_plaintext"></f7-icon>
                    </template>
                </f7-list-item>
            </f7-list>
        </f7-popover>

        <a-i-image-recognition-sheet ref="aiImageRecognitionSheet"
                                     v-model:show="showAIReceiptImageRecognitionSheet"
                                     @recognition:change="onReceiptRecognitionChanged"/>
    </f7-page>
</template>

<script setup lang="ts">
import AIImageRecognitionSheet, { type AIImageRecognitionResult } from '@/components/mobile/AIImageRecognitionSheet.vue';
import OverviewDashboard from './overview/OverviewDashboard.vue';

import { ref, computed, useTemplateRef } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, isiOS } from '@/lib/ui/mobile.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionTemplatesStore } from '@/stores/transactionTemplate.ts';
import { useOverviewStore } from '@/stores/overview.ts';

import type { PartialRecord } from '@/core/base.ts';
import {
    type MobileOverviewLayout,
    OverviewWidgetDataRequirement,
    MobileOverviewWidgetNavigationType
} from '@/core/overview_layout.ts';
import { MOBILE_OVERVIEW_WIDGET_DEFINITIONS, DEFAULT_MOBILE_OVERVIEW_LAYOUT } from '@/consts/overview_layout.ts';

import { APPLICATION_LOGO_PATH } from '@/consts/asset.ts';

import { TransactionTemplate } from '@/models/transaction_template.ts';

import { isFunction } from '@/lib/common.ts';
import {
    getOverviewDataRequirements,
    getOverviewTransactionOverviewMonths,
    getOverviewUnreconciledTransactionAccountIds,
    getOverviewRecentTransactionsQueries,
    getOverviewAssetTrendMonths,
    getOverviewCalendarHeatmapMonths,
    getOverviewTransactionCategoryStatisticDateTypes,
    parseMobileOverviewLayout
} from '@/lib/overview_layout.ts';
import { isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';
import { getShareCacheImageBlob } from '@/lib/cache.ts';
import {
    isDataImportingEnabled,
    isTransactionFromAITextRecognitionEnabled,
    isTransactionFromAIImageRecognitionEnabled
} from '@/lib/server_settings.ts';
import logger from '@/lib/logger.ts';

type AIImageRecognitionSheetType = InstanceType<typeof AIImageRecognitionSheet>;

const props = defineProps<{
    f7router: Router.Router;
}>();

const { tt } = useI18n();
const { showToast } = useI18nUIComponents();

const settingsStore = useSettingsStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const transactionTemplatesStore = useTransactionTemplatesStore();
const overviewStore = useOverviewStore();

const aiImageRecognitionSheet = useTemplateRef<AIImageRecognitionSheetType>('aiImageRecognitionSheet');

const loading = ref<boolean>(true);
const showTransactionTemplatePopover = ref<boolean>(false);
const showAIReceiptImageRecognitionSheet = ref<boolean>(false);

const showAmountInHomePage = computed<boolean>({
    get: () => settingsStore.appSettings.showAmountInHomePage,
    set: (value) => settingsStore.setShowAmountInHomePage(value)
});

const allNormalTransactionTemplates = computed<TransactionTemplate[]>(() => transactionTemplatesStore.allVisibleNormalTemplates);

const layout = computed<MobileOverviewLayout>(() => {
    try {
        return parseMobileOverviewLayout(settingsStore.appSettings.mobileOverviewPageLayout);
    } catch (error) {
        logger.warn('failed to parse mobile overview page layout, fallback to default layout', error);
        return DEFAULT_MOBILE_OVERVIEW_LAYOUT;
    }
});

const hasTransactionAddMenuItems = computed<boolean>(() => isTransactionFromAITextRecognitionEnabled() || isTransactionFromAIImageRecognitionEnabled() || (allNormalTransactionTemplates.value && allNormalTransactionTemplates.value.length > 0));

function openTransactionTemplatePopover(): void {
    if (hasTransactionAddMenuItems.value) {
        showTransactionTemplatePopover.value = true;
    }
}

function init(): void {
    if (isUserLogined() && isUserUnlocked()) {
        loading.value = true;

        const promises: Promise<unknown>[] = [
            getShareCacheImageBlob(),
            accountsStore.loadAllAccounts({ force: false }),
            transactionCategoriesStore.loadAllCategories({ force: false }),
            transactionTemplatesStore.loadAllNormalTemplates({ force: false }),
            ...reloadOverviewData(false)
        ];

        Promise.all(promises).then(responses => {
            if (responses[0] && responses[0] instanceof Blob) {
                aiImageRecognitionSheet.value?.loadImage(responses[0]);
                showAIReceiptImageRecognitionSheet.value = true;
            }

            loading.value = false;
        }).catch(error => {
            loading.value = false;

            if (!error.processed) {
                showToast(error.message || error);
            }
        });
    }
}

function reload(done?: () => void): void {
    const force = !!done;
    const promises: Promise<unknown>[] = reloadOverviewData(force);

    if (promises.length < 1) {
        done?.();
        return;
    }

    Promise.all(promises).then(() => {
        done?.();

        if (force) {
            showToast('Data has been updated');
        }
    }).catch(error => {
        done?.();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function reloadOverviewData(force: boolean): Promise<unknown>[] {
    const requirements: PartialRecord<OverviewWidgetDataRequirement, boolean> = getOverviewDataRequirements(layout.value, MOBILE_OVERVIEW_WIDGET_DEFINITIONS);
    const promises: Promise<unknown>[] = [];

    if (requirements[OverviewWidgetDataRequirement.TransactionOverview]) {
        promises.push(overviewStore.loadTransactionOverview({
            force: force,
            months: getOverviewTransactionOverviewMonths(layout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.AccountUnreconciledTransactionCounts]) {
        promises.push(overviewStore.loadTransactionUnreconciledCounts({
            force: force,
            accountIds: getOverviewUnreconciledTransactionAccountIds(layout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.TransactionCategoryStatistics]) {
        for (const dateType of getOverviewTransactionCategoryStatisticDateTypes(layout.value)) {
            promises.push(overviewStore.loadTransactionCategoryStatistics({
                force: force,
                dateType: dateType
            }));
        }
    }

    if (requirements[OverviewWidgetDataRequirement.AssetTrends]) {
        promises.push(overviewStore.loadTransactionAssetTrends({
            force: force,
            months: getOverviewAssetTrendMonths(layout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.RecentTransactions]) {
        promises.push(overviewStore.loadRecentTransactions({
            force: force,
            queries: getOverviewRecentTransactionsQueries(layout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.CurrentMonthTransactions]) {
        promises.push(overviewStore.loadCurrentMonthTransactions({
            force: force
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.DailyTransactionAmounts]) {
        promises.push(overviewStore.loadTransactionDailyAmounts({
            force: force,
            months: getOverviewCalendarHeatmapMonths(layout.value)
        }));
    }

    return promises;
}

function addByRecognizingClipboardText(): void {
    if (navigator.clipboard && isFunction(navigator.clipboard.readText) && !isiOS()) {
        navigator.clipboard.readText().then(text => {
            const clipboardText = text && text.trim() ? text.trim() : '';
            props.f7router.navigate('/transaction/add', {
                props: {
                    autoRecognizeClipboardText: clipboardText,
                }
            });
        }).catch(error => {
            logger.error('failed to read clipboard', error);
            props.f7router.navigate('/transaction/add', {
                props: {
                    autoRecognizeClipboardText: '',
                }
            });
        });
    } else {
        props.f7router.navigate('/transaction/add', {
            props: {
                autoRecognizeClipboardText: '',
            }
        });
    }
}

function onReceiptRecognitionChanged(result: AIImageRecognitionResult): void {
    const recognizedResponse = result.response;
    const autoUploadRecognizedImage = settingsStore.appSettings.autoUploadTransactionPictureForAIRecognition;
    const params: string[] = [];

    if (recognizedResponse.type) {
        params.push(`type=${recognizedResponse.type}`);
    }

    if (recognizedResponse.time) {
        params.push(`time=${recognizedResponse.time}`);
    }

    if (recognizedResponse.categoryId) {
        params.push(`categoryId=${recognizedResponse.categoryId}`);
    }

    if (recognizedResponse.sourceAccountId) {
        params.push(`accountId=${recognizedResponse.sourceAccountId}`);
    }

    if (recognizedResponse.destinationAccountId) {
        params.push(`destinationAccountId=${recognizedResponse.destinationAccountId}`);
    }

    if (recognizedResponse.sourceAmount) {
        params.push(`amount=${recognizedResponse.sourceAmount}`);
    }

    if (recognizedResponse.destinationAmount) {
        params.push(`destinationAmount=${recognizedResponse.destinationAmount}`);
    }

    if (recognizedResponse.tagIds) {
        params.push(`tagIds=${recognizedResponse.tagIds.join(',')}`);
    }

    if (recognizedResponse.comment) {
        params.push(`comment=${encodeURIComponent(recognizedResponse.comment)}`);
    }

    params.push(`noTransactionDraft=true`);

    props.f7router.navigate(`/transaction/add?${params.join('&')}`, {
        props: {
            autoUploadPicture: autoUploadRecognizedImage ? result.imageFile : undefined,
        }
    });
}

function onNavigate(type: MobileOverviewWidgetNavigationType, path?: string): void {
    if (type === MobileOverviewWidgetNavigationType.Url && path) {
        props.f7router.navigate(path);
    } else if (type === MobileOverviewWidgetNavigationType.AIClipboardTextRecognition) {
        addByRecognizingClipboardText();
    } else if (type === MobileOverviewWidgetNavigationType.AIImageRecognition) {
        showAIReceiptImageRecognitionSheet.value = true;
    }
}

function onPageAfterIn(): void {
    if (!loading.value) {
        reload();
    }
}

init();
</script>

<style>
.home-summary-card {
    background-color: var(--f7-color-yellow);
}

.home-summary-card .home-summary-month {
    font-size: 1.3em;
}

.home-summary-card .month-expense {
    font-size: 1.5em;
}

.home-summary-card .home-summary-misc {
    opacity: 0.6;
}

.home-summary-misc > span {
    margin-inline-end: 4px;
}

.home-summary-misc > span:last-child {
    margin-inline-end: 0;
}

.dark .home-summary-card {
    background-color: var(--f7-theme-color);
}

.dark .home-summary-card a {
    color: var(--f7-text-color);
    opacity: 0.6;
}

.overview-transaction-list .item-title > div {
    overflow: hidden;
    text-overflow: ellipsis;
}

.overview-transaction-list .item-after {
    max-width: 100%;
}

.overview-transaction-list .overview-transaction-footer {
    padding-top: 6px;
    font-size: var(--ebk-large-footer-font-size);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.overview-transaction-list .overview-transaction-footer > span {
    margin-inline-end: 4px;
}

.overview-transaction-list .overview-transaction-amount {
    max-width: 100%;
}

.overview-transaction-list .overview-transaction-amount > div {
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
}

/* Genkin (fork addition): phone home header and bottom bar */
.genkin-home-navbar .navbar-bg {
    background: var(--f7-page-bg-color);
}

.genkin-home-navbar .left,
.genkin-home-navbar .right {
    background: none !important;
    box-shadow: none !important;
    backdrop-filter: none !important;
    -webkit-backdrop-filter: none !important;
}

.page.genkin-home-page {
    --f7-toolbar-height: 64px;
}

.genkin-home-brand {
    display: flex;
    align-items: center;
    gap: 10px;
    padding-inline-start: 2px;
}

.genkin-home-brand > img {
    width: 32px;
    height: 32px;
}

.genkin-home-brand > span {
    font-size: 22px;
}

.genkin-home-navbar .genkin-home-round-button.link {
    width: 40px;
    height: 40px;
    margin-inline-start: 8px;
    border-radius: 20px;
    border: 1px solid var(--genkin-line-color, #e4ded3);
    background: var(--f7-list-strong-bg-color, #ffffff);
    color: var(--f7-text-color);
    justify-content: center;
}

.genkin-home-navbar .genkin-home-round-button.link i {
    font-size: 20px;
}

.tabbar.genkin-tabbar {
    --f7-tabbar-link-inactive-color: #5e5a53;
    background: var(--f7-list-strong-bg-color, #ffffff);
    border-top: 1px solid var(--genkin-line-color, #e4ded3);
    overflow: visible;
}

.dark .tabbar.genkin-tabbar {
    --f7-tabbar-link-inactive-color: #a8a196;
}

.tabbar.genkin-tabbar .toolbar-inner {
    overflow: visible;
}

.tabbar.genkin-tabbar .link .tabbar-label {
    font-size: 11px;
}

.tabbar.genkin-tabbar .link.genkin-add-button {
    flex: 0 0 56px;
    width: 56px;
    height: 56px;
    margin: 0 6px;
    border-radius: 18px;
    background: var(--f7-theme-color);
    color: #ffffff;
    transform: translateY(-10px);
    box-shadow: 0 6px 16px rgba(var(--ebk-primary-color), 0.32);
}

.tabbar.genkin-tabbar .link.genkin-add-button i {
    font-size: 26px;
    font-weight: 700;
    color: #ffffff;
}

.tabbar.main-tabbar .link i + span.tabbar-label {
    margin-top: var(--ebk-icon-text-margin);
}

.tabbar.main-tabbar .link i.ebk-tarbar-big-icon {
    font-size: var(--ebk-big-icon-button-size);
    width: var(--ebk-big-icon-button-size);
    height: var(--ebk-big-icon-button-size);
    line-height: var(--ebk-big-icon-button-size);
}

.template-popover-menu .popover-inner {
    max-height: 400px;
    overflow-y: auto;
}
</style>
