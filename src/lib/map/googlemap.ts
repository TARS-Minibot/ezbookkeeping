// eslint-disable-next-line @typescript-eslint/ban-ts-comment
// @ts-nocheck
import type { Coordinate } from '@/core/coordinate.ts';
import type { MapProvider, MapInstance, MapCreateOptions, MapInstanceInitOptions, MapPlaceSuggestion, MapPlace } from './base.ts';

import { isFunction } from '@/lib/common.ts';
import { asyncLoadAssets } from '@/lib/misc.ts';
import services from '@/lib/services.ts';

export class GoogleMapProvider implements MapProvider {
    // https://developers.google.com/maps/documentation/javascript/reference/map
    public static GoogleMap: unknown = null;
    public static ControlPosition = {
        LEFT_TOP: (window.google && window.google.maps && window.google.maps.ControlPosition) ? window.google.maps.ControlPosition.LEFT_TOP : 5
    };

    public getWebsite(): string {
        return 'https://maps.google.com';
    }

    public isSupportGetGeoLocationByClick(): boolean {
        return true;
    }

    public asyncLoadAssets(language?: string): Promise<unknown> {
        if (GoogleMapProvider.GoogleMap) {
            return Promise.resolve();
        }

        if (!window.onGoogleMapCallback) {
            window.onGoogleMapCallback = () => {
                if (window.google) {
                    GoogleMapProvider.GoogleMap = window.google.maps;
                    GoogleMapProvider.ControlPosition.LEFT_TOP = (window.google && window.google.maps && window.google.maps.ControlPosition) ? window.google.maps.ControlPosition.LEFT_TOP : 5;
                }
            };
        }

        return asyncLoadAssets('js', services.generateGoogleMapJavascriptUrl(language, 'onGoogleMapCallback'));
    }

    public createMapInstance(options: MapCreateOptions): MapInstance | null {
        return new GoogleMapInstance(options);
    }

    // Genkin (fork addition): business / address search with the Places API (New)
    // https://developers.google.com/maps/documentation/javascript/place-autocomplete-data
    private placeSessionToken: unknown = null;

    public isSupportPlaceSearch(): boolean {
        return true;
    }

    public async searchPlaces(query: string, near?: Coordinate): Promise<MapPlaceSuggestion[]> {
        const places = GoogleMapProvider.GoogleMap?.places;

        if (!places || !places.AutocompleteSuggestion || !query) {
            return [];
        }

        if (!this.placeSessionToken) {
            // one session covers the typing and the final pick, which is how Google bills it
            this.placeSessionToken = new places.AutocompleteSessionToken();
        }

        const request = {
            input: query,
            sessionToken: this.placeSessionToken
        };

        if (near && (near.latitude || near.longitude)) {
            request.locationBias = {
                center: { lat: near.latitude, lng: near.longitude },
                radius: 50000
            };
        }

        const { suggestions } = await places.AutocompleteSuggestion.fetchAutocompleteSuggestions(request);
        const result: MapPlaceSuggestion[] = [];

        for (const suggestion of suggestions || []) {
            const prediction = suggestion.placePrediction;

            if (!prediction) {
                continue;
            }

            result.push({
                id: prediction.placeId,
                mainText: prediction.mainText?.text || prediction.text?.text || '',
                secondaryText: prediction.secondaryText?.text || '',
                source: prediction
            });
        }

        return result;
    }

    public async getPlaceDetails(suggestion: MapPlaceSuggestion): Promise<MapPlace | null> {
        const prediction = suggestion.source;

        if (!prediction || !isFunction(prediction.toPlace)) {
            return null;
        }

        const place = prediction.toPlace();
        await place.fetchFields({ fields: ['displayName', 'formattedAddress', 'location'] });
        this.placeSessionToken = null;

        if (!place.location) {
            return null;
        }

        return {
            name: place.displayName || suggestion.mainText,
            address: place.formattedAddress || suggestion.secondaryText,
            coordinate: {
                latitude: place.location.lat(),
                longitude: place.location.lng()
            }
        };
    }

    // the closest business or landmark to a spot (from the phone's position or a tap on the map), like Google Maps shows
    public async getNearestPlace(coordinate: Coordinate): Promise<MapPlace | null> {
        const places = GoogleMapProvider.GoogleMap?.places;

        if (!places || !places.Place || !isFunction(places.Place.searchNearby)) {
            return null;
        }

        const request = {
            fields: ['displayName', 'formattedAddress', 'location'],
            locationRestriction: {
                center: { lat: coordinate.latitude, lng: coordinate.longitude },
                radius: 60
            },
            maxResultCount: 1
        };

        if (places.SearchNearbyRankPreference) {
            request.rankPreference = places.SearchNearbyRankPreference.DISTANCE;
        }

        const { places: result } = await places.Place.searchNearby(request);
        const place = result && result.length ? result[0] : null;

        if (!place) {
            return null;
        }

        return {
            name: place.displayName || '',
            address: place.formattedAddress || '',
            coordinate: coordinate
        };
    }
}

export class GoogleMapInstance implements MapInstance {
    public dependencyLoaded: boolean = false;
    public inited: boolean = false;

    private readonly defaultZoomLevel: number = 14;
    private readonly minZoomLevel: number = 0;
    private readonly maxZoomLevel: number = 19;

    private readonly mapCreateOptions: MapCreateOptions;
    private googleMapInstance: unknown = null;
    private googleMapCenterMarker: unknown | null;

    public constructor(options: MapCreateOptions) {
        this.dependencyLoaded = !!GoogleMapProvider.GoogleMap;
        this.mapCreateOptions = options;
    }

    public initMapInstance(mapContainer: HTMLElement, options: MapInstanceInitOptions): void {
        if (!GoogleMapProvider.GoogleMap) {
            return;
        }

        const googleMap = GoogleMapProvider.GoogleMap;
        const googleMapInstance = new googleMap.Map(mapContainer, {
            zoom: options.zoomLevel,
            center: {
                lat: options.initCenter.latitude,
                lng: options.initCenter.longitude
            },
            maxZoom: 19,
            zoomControl: !!this.mapCreateOptions.enableZoomControl,
            mapTypeControl: false,
            scaleControl: false,
            streetViewControl: false,
            rotateControl: false,
            fullscreenControl: false,
            gestureHandling: 'greedy',
            zoomControlOptions: this.mapCreateOptions.enableZoomControl ? {
                position: GoogleMapProvider.ControlPosition.LEFT_TOP
            } : undefined
        });

        googleMapInstance.addListener('click', function(e) {
            if (options.onClick) {
                options.onClick({
                    latitude: e.latLng.lat(),
                    longitude: e.latLng.lng()
                });
            }
        });

        googleMapInstance.addListener('zoom_changed', function() {
            if (options.onZoomChange && isFunction(googleMapInstance.getZoom)) {
                options.onZoomChange(googleMapInstance.getZoom());
            }
        });

        this.googleMapInstance = googleMapInstance;
        this.inited = true;
    }

    public getDefaultZoomLevel(): number {
        return this.defaultZoomLevel;
    }

    public getMinZoomLevel(): number {
        return this.minZoomLevel;
    }

    public getMaxZoomLevel(): number {
        return this.maxZoomLevel;
    }

    public getZoomLevel(): number {
        if (!this.googleMapInstance || !isFunction(this.googleMapInstance.getZoom)) {
            return this.defaultZoomLevel;
        }

        return this.googleMapInstance.getZoom() ?? this.defaultZoomLevel;
    }

    public setMapCenterTo(center: Coordinate, zoomLevel: number): void {
        if (!GoogleMapProvider.GoogleMap || !this.googleMapInstance) {
            return;
        }

        this.googleMapInstance.setCenter({
            lat: center.latitude,
            lng: center.longitude
        });
        this.googleMapInstance.setZoom(zoomLevel);
    }

    public setMapCenterMarker(position: Coordinate): void {
        if (!GoogleMapProvider.GoogleMap || !this.googleMapInstance) {
            return;
        }

        const googleMap = GoogleMapProvider.GoogleMap;

        if (!this.googleMapCenterMarker) {
            this.googleMapCenterMarker = new googleMap.Marker({
                position: {
                    lat: position.latitude,
                    lng: position.longitude
                },
                map: this.googleMapInstance
            });
        } else {
            this.googleMapCenterMarker.setPosition({
                lat: position.latitude,
                lng: position.longitude
            });
        }
    }

    public zoomIn(): void {
        if (!this.googleMapInstance) {
            return;
        }

        this.googleMapInstance.setZoom(this.googleMapInstance.getZoom() + 1);
    }

    public zoomOut(): void {
        if (!this.googleMapInstance) {
            return;
        }

        this.googleMapInstance.setZoom(this.googleMapInstance.getZoom() - 1);
    }

    public removeMapCenterMarker(): void {
        if (!this.googleMapInstance || !this.googleMapCenterMarker) {
            return;
        }

        this.googleMapCenterMarker.setMap(null);
        this.googleMapCenterMarker = null;
    }
}
