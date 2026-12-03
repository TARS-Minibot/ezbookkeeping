<template>
    <div class="genkin-tiles" :class="{ 'skeleton-text': loading }">
        <f7-link class="genkin-tile" href="/account/list">
            <span class="genkin-tile__label">{{ tt('Net assets') }}</span>
            <span class="genkin-tile__value genkin-display">{{ loading ? '0.00 USD' : netAssets }}</span>
        </f7-link>
        <f7-link class="genkin-tile" href="/account/list">
            <span class="genkin-tile__label">{{ tt('Still owed') }}</span>
            <span class="genkin-tile__value genkin-display text-expense">{{ loading ? '0.00 USD' : totalLiabilities }}</span>
        </f7-link>
    </div>
</template>

<script setup lang="ts">
import { useI18n } from '@/locales/helpers.ts';
import { useAssetSummaryWidgetBase } from '@/views/base/overview/AssetSummaryWidgetBase.ts';

// Genkin (fork addition): two small tiles with net assets and what is still owed
defineProps<{
    loading: boolean;
}>();

const { tt } = useI18n();
const { netAssets, totalLiabilities } = useAssetSummaryWidgetBase('overview');
</script>

<style>
.genkin-tiles {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
    margin: 0 var(--f7-block-inset-side-margin, 16px) 16px;
}

.genkin-tile.link {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
    padding: 14px;
    border-radius: 16px;
    background: var(--f7-list-strong-bg-color, #ffffff);
    border: 1px solid var(--genkin-line-color, #e4ded3);
    color: var(--f7-text-color);
    min-width: 0;
}

.genkin-tile__label {
    font-size: 12px;
    opacity: 0.7;
}

.genkin-tile__value {
    font-size: 19px;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}
</style>
