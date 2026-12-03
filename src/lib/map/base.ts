import type { Coordinate } from '@/core/coordinate.ts';

export interface MapProvider {
    getWebsite(): string;
    isSupportGetGeoLocationByClick(): boolean;
    asyncLoadAssets(language?: string): Promise<unknown>;
    createMapInstance(options: MapCreateOptions): MapInstance | null;
    // Genkin (fork addition): optional business / address search, only Google Maps supports it for now
    isSupportPlaceSearch?(): boolean;
    searchPlaces?(query: string, near?: Coordinate): Promise<MapPlaceSuggestion[]>;
    getPlaceDetails?(suggestion: MapPlaceSuggestion): Promise<MapPlace | null>;
    getNearestPlace?(coordinate: Coordinate): Promise<MapPlace | null>;
}

export interface MapPlaceSuggestion {
    readonly id: string;
    readonly mainText: string;
    readonly secondaryText: string;
    readonly source: unknown;
}

export interface MapPlace {
    readonly name: string;
    readonly address: string;
    readonly coordinate: Coordinate;
}

export interface MapInstance {
    dependencyLoaded: boolean;
    inited: boolean;
    initMapInstance(mapContainer: HTMLElement, options: MapInstanceInitOptions): void;
    getDefaultZoomLevel(): number;
    getMinZoomLevel(): number;
    getMaxZoomLevel(): number;
    getZoomLevel(): number;
    setMapCenterTo(center: Coordinate, zoomLevel: number): void;
    setMapCenterMarker(position: Coordinate): void;
    removeMapCenterMarker(): void;
    zoomIn(): void;
    zoomOut(): void;
}

export interface MapCreateOptions {
    readonly enableZoomControl?: boolean;
}

export interface MapInstanceInitOptions {
    readonly language?: string;
    readonly initCenter: Coordinate;
    readonly zoomLevel: number;
    readonly text: {
        readonly zoomIn: string;
        readonly zoomOut: string;
    };
    readonly getCurrentToken?: () => string | null;
    readonly onClick?: (position: Coordinate) => void;
    readonly onZoomChange?: (level: number) => void;
}
