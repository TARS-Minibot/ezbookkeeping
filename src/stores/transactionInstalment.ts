import { defineStore } from 'pinia';

import { useTransactionsStore } from './transaction.ts';

import type {
    TransactionInstalmentPlanInfoResponse,
    TransactionInstalmentSettleRequest
} from '@/models/transaction_instalment.ts';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

// Instalment plans (fork addition): looks up, settles and deletes the instalment plan of an expense
export const useTransactionInstalmentsStore = defineStore('transactionInstalments', () => {
    const transactionsStore = useTransactionsStore();

    function markAllTransactionDataChanged(): void {
        transactionsStore.updateStoreInvalidState({
            transactionList: true,
            reconciliationStatement: true,
            accountList: true,
            overview: true,
            statistics: true,
            explorer: true
        });
    }

    function getAllInstalmentPlans(): Promise<TransactionInstalmentPlanInfoResponse[]> {
        return new Promise((resolve, reject) => {
            services.getAllTransactionInstalmentPlans().then(response => {
                const data = response.data;

                if (!data || !data.success || !data.result) {
                    reject({ message: 'Unable to retrieve instalment plans' });
                    return;
                }

                resolve(data.result);
            }).catch(error => {
                logger.error('failed to retrieve instalment plans', error);
                rejectWithError(error, 'Unable to retrieve instalment plans', reject);
            });
        });
    }

    function getInstalmentPlan({ transactionId }: { transactionId: string }): Promise<TransactionInstalmentPlanInfoResponse> {
        return new Promise((resolve, reject) => {
            services.getTransactionInstalmentPlan({ transactionId }).then(response => {
                const data = response.data;

                if (!data || !data.success || !data.result) {
                    reject({ message: 'Unable to retrieve instalment plan' });
                    return;
                }

                resolve(data.result);
            }).catch(error => {
                logger.error('failed to retrieve instalment plan', error);
                rejectWithError(error, 'Unable to retrieve instalment plan', reject);
            });
        });
    }

    function settleInstalmentPlan(req: TransactionInstalmentSettleRequest): Promise<void> {
        return new Promise((resolve, reject) => {
            services.settleTransactionInstalmentPlan(req).then(response => {
                const data = response.data;

                if (!data || !data.success || !data.result) {
                    reject({ message: 'Unable to settle instalment plan' });
                    return;
                }

                markAllTransactionDataChanged();
                resolve();
            }).catch(error => {
                logger.error('failed to settle instalment plan', error);
                rejectWithError(error, 'Unable to settle instalment plan', reject);
            });
        });
    }

    function deleteInstalmentPlan({ planId }: { planId: string }): Promise<void> {
        return new Promise((resolve, reject) => {
            services.deleteTransactionInstalmentPlan({ planId }).then(response => {
                const data = response.data;

                if (!data || !data.success || !data.result) {
                    reject({ message: 'Unable to delete instalment plan' });
                    return;
                }

                markAllTransactionDataChanged();
                resolve();
            }).catch(error => {
                logger.error('failed to delete instalment plan', error);
                rejectWithError(error, 'Unable to delete instalment plan', reject);
            });
        });
    }

    function rejectWithError(error: { response?: { data?: { errorMessage?: string } }, processed?: boolean }, defaultMessage: string, reject: (reason?: unknown) => void): void {
        if (error.response && error.response.data && error.response.data.errorMessage) {
            reject({ error: error.response.data });
        } else if (!error.processed) {
            reject({ message: defaultMessage });
        } else {
            reject(error);
        }
    }

    return {
        getAllInstalmentPlans,
        getInstalmentPlan,
        settleInstalmentPlan,
        deleteInstalmentPlan
    };
});
