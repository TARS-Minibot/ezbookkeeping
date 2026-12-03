import { LEAFLET_TILE_SOURCES } from '@/consts/map.ts';
import { getMapProvider } from '@/lib/server_settings.ts';

import type { Coordinate } from '@/core/coordinate.ts';
import type { MapProvider, MapInstance, MapCreateOptions, MapPlaceSuggestion, MapPlace } from './base.ts';
import { LeafletMapProvider } from './leaflet.ts';
import { GoogleMapProvider } from './googlemap.ts';
import { BaiduMapProvider } from './baidumap.ts';
import { AmapMapProvider } from './amap.ts';

let mapProvider: MapProvider | null = null;

export function initMapProvider(language?: string): void {
    const mapProviderType = getMapProvider();

    if (LEAFLET_TILE_SOURCES[mapProviderType] || mapProviderType === 'custom') {
        mapProvider = new LeafletMapProvider(mapProviderType);
    } else if (mapProviderType === 'googlemap') {
        mapProvider = new GoogleMapProvider();
    } else if (mapProviderType === 'baidumap') {
        mapProvider = new BaiduMapProvider();
    } else if (mapProviderType === 'amap') {
        mapProvider = new AmapMapProvider();
    }

    if (mapProvider) {
        mapProvider.asyncLoadAssets(language);
    }
}

export function isMapProviderUseExternalSDK(): boolean {
    const mapProviderType = getMapProvider();

    if (mapProviderType === 'googlemap') {
        return true;
    } else if (mapProviderType === 'baidumap') {
        return true;
    } else if (mapProviderType === 'amap') {
        return true;
    } else {
        return false;
    }
}

export function getMapWebsite(): string {
    return mapProvider?.getWebsite() || '';
}

export function isSupportGetGeoLocationByClick(): boolean {
    return mapProvider?.isSupportGetGeoLocationByClick() || false;
}

// Genkin (fork addition): business / address search on the map
export function isSupportPlaceSearch(): boolean {
    return !!mapProvider?.isSupportPlaceSearch?.();
}

export function searchPlaces(query: string, near?: Coordinate): Promise<MapPlaceSuggestion[]> {
    if (!mapProvider?.searchPlaces) {
        return Promise.resolve([]);
    }

    return mapProvider.searchPlaces(query, near);
}

export function getPlaceDetails(suggestion: MapPlaceSuggestion): Promise<MapPlace | null> {
    if (!mapProvider?.getPlaceDetails) {
        return Promise.resolve(null);
    }

    return mapProvider.getPlaceDetails(suggestion);
}

export function getNearestPlace(coordinate: Coordinate): Promise<MapPlace | null> {
    if (!mapProvider?.getNearestPlace) {
        return Promise.resolve(null);
    }

    return mapProvider.getNearestPlace(coordinate);
}

export function createMapInstance(options: MapCreateOptions): MapInstance | null {
    return mapProvider?.createMapInstance(options) || null;
}
