<template>
    <!-- Genkin (fork addition): search for a business or address and drop the pin there -->
    <div class="map-place-search">
        <div class="map-place-search__field">
            <svg class="map-place-search__icon" viewBox="0 0 24 24" aria-hidden="true">
                <path fill="currentColor" d="M9.5 3a6.5 6.5 0 0 1 5.25 10.34l5.46 5.45-1.42 1.42-5.45-5.46A6.5 6.5 0 1 1 9.5 3m0 2a4.5 4.5 0 1 0 0 9 4.5 4.5 0 0 0 0-9" />
            </svg>
            <input type="search" class="map-place-search__input" autocomplete="off" enterkeyhint="search"
                   :placeholder="tt('Search for a business or address')"
                   :aria-label="tt('Search for a business or address')"
                   v-model="query" @input="onInput" @keydown.enter.prevent="searchNow" />
        </div>
        <div class="map-place-search__results" role="listbox" v-if="showResults">
            <div class="map-place-search__status" v-if="searching && !suggestions.length">{{ tt('Searching...') }}</div>
            <div class="map-place-search__status" v-else-if="errorText">{{ errorText }}</div>
            <div class="map-place-search__status" v-else-if="!suggestions.length">{{ tt('No places found') }}</div>
            <button type="button" role="option" class="map-place-search__result"
                    :key="suggestion.id" v-for="suggestion in suggestions"
                    @click="choose(suggestion)">
                <span class="map-place-search__main">{{ suggestion.mainText }}</span>
                <span class="map-place-search__secondary" v-if="suggestion.secondaryText">{{ suggestion.secondaryText }}</span>
            </button>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import type { Coordinate } from '@/core/coordinate.ts';
import type { MapPlace, MapPlaceSuggestion } from '@/lib/map/base.ts';
import { searchPlaces, getPlaceDetails } from '@/lib/map/index.ts';
import logger from '@/lib/logger.ts';

const props = defineProps<{
    near?: Coordinate;
}>();

const emit = defineEmits<{
    (e: 'select', place: MapPlace): void;
}>();

const { tt } = useI18n();

const query = ref<string>('');
const suggestions = ref<MapPlaceSuggestion[]>([]);
const searching = ref<boolean>(false);
const errorText = ref<string>('');
const searchedQuery = ref<string>('');

const showResults = computed<boolean>(() => !!query.value.trim() && (searching.value || !!searchedQuery.value));

let debounceTimer: ReturnType<typeof setTimeout> | null = null;
let requestSequence = 0;

function onInput(): void {
    if (debounceTimer) {
        clearTimeout(debounceTimer);
    }

    if (!query.value.trim()) {
        suggestions.value = [];
        searchedQuery.value = '';
        errorText.value = '';
        return;
    }

    // wait until typing pauses so we don't send a request for every letter
    debounceTimer = setTimeout(searchNow, 400);
}

function searchNow(): void {
    if (debounceTimer) {
        clearTimeout(debounceTimer);
        debounceTimer = null;
    }

    const text = query.value.trim();

    if (!text) {
        return;
    }

    const sequence = ++requestSequence;
    searching.value = true;
    errorText.value = '';

    searchPlaces(text, props.near).then(result => {
        if (sequence !== requestSequence) {
            return;
        }

        suggestions.value = result;
        searchedQuery.value = text;
        searching.value = false;
    }).catch(error => {
        if (sequence !== requestSequence) {
            return;
        }

        logger.warn('failed to search places', error);
        suggestions.value = [];
        searchedQuery.value = text;
        errorText.value = tt('Unable to search places. Please check the map settings.');
        searching.value = false;
    });
}

function choose(suggestion: MapPlaceSuggestion): void {
    searching.value = true;

    getPlaceDetails(suggestion).then(place => {
        searching.value = false;

        if (!place) {
            errorText.value = tt('Unable to get the location of this place');
            return;
        }

        query.value = place.name;
        suggestions.value = [];
        searchedQuery.value = '';
        emit('select', place);
    }).catch(error => {
        logger.warn('failed to get place details', error);
        searching.value = false;
        errorText.value = tt('Unable to get the location of this place');
    });
}
</script>

<style>
.map-place-search {
    --map-place-search-bg: #ffffff;
    --map-place-search-text: #1c1b19;
    --map-place-search-muted: #5e5a53;
    --map-place-search-line: #e4ded3;
    position: relative;
    z-index: 5;
    color: var(--map-place-search-text);
}

.v-theme--dark .map-place-search,
.dark .map-place-search {
    --map-place-search-bg: #1f1e1b;
    --map-place-search-text: #f2eee6;
    --map-place-search-muted: #a8a196;
    --map-place-search-line: #34312c;
}

.map-place-search__field {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 44px;
    padding: 0 12px;
    border-radius: 12px;
    border: 1px solid var(--map-place-search-line);
    background: var(--map-place-search-bg);
}

.map-place-search__icon {
    flex: 0 0 auto;
    width: 20px;
    height: 20px;
    color: var(--map-place-search-muted);
}

.map-place-search__input {
    flex: 1 1 auto;
    min-width: 0;
    height: 100%;
    border: none;
    outline: none;
    background: transparent;
    color: inherit;
    font: inherit;
    font-size: 15px;
}

.map-place-search__results {
    position: absolute;
    inset-inline: 0;
    top: calc(100% + 6px);
    max-height: 260px;
    overflow-y: auto;
    border-radius: 12px;
    border: 1px solid var(--map-place-search-line);
    background: var(--map-place-search-bg);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.16);
}

.map-place-search__status {
    padding: 12px 14px;
    font-size: 14px;
    color: var(--map-place-search-muted);
}

.map-place-search__result {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 2px;
    width: 100%;
    padding: 10px 14px;
    border: none;
    border-top: 1px solid var(--map-place-search-line);
    background: transparent;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
}

.map-place-search__result:first-of-type {
    border-top: none;
}

.map-place-search__result:hover,
.map-place-search__result:focus-visible {
    background: rgba(179, 50, 42, 0.08);
    outline: none;
}

.map-place-search__main {
    font-size: 14px;
    font-weight: 500;
}

.map-place-search__secondary {
    font-size: 12px;
    color: var(--map-place-search-muted);
}
</style>
