import Alert from '@mui/material/Alert';
import Feature from 'ol/Feature.js';
import type OlMap from 'ol/Map.js';
import { boundingExtent } from 'ol/extent.js';
import GeoJSON from 'ol/format/GeoJSON.js';
import Point from 'ol/geom/Point.js';
import VectorLayer from 'ol/layer/Vector.js';
import { fromLonLat } from 'ol/proj.js';
import VectorSource from 'ol/source/Vector.js';
import { Circle, Fill, Stroke, Style, Text } from 'ol/style.js';
import { useEffect, useRef, useState } from 'react';
import { createBackgroundMap } from './background-map';
import { categoryColors, type PlaceSummary } from './places';
import type { routeGeometry } from './route-geometry';

const geoJSON = new GeoJSON({ dataProjection: 'EPSG:4326', featureProjection: 'EPSG:3857' });
const lineStyle = new Style({ stroke: new Stroke({ color: '#176857', width: 4 }) });

type Props = {
  places: PlaceSummary[];
  placeIds: number[];
  line: NonNullable<ReturnType<typeof routeGeometry>>['line'] | undefined;
  focusPlaceIds: number[];
  onAddPlace?: (id: number) => void;
};

function mapPosition(place: PlaceSummary) {
  return fromLonLat([place.longitude, place.latitude]);
}

export function RoutePlanMap({ places, placeIds, line, focusPlaceIds, onAddPlace }: Props) {
  const target = useRef<HTMLDivElement>(null);
  const lastFocus = useRef('');
  const mapRef = useRef<OlMap>(null);
  const addPlace = useRef(onAddPlace);
  const [pins] = useState(() => new VectorSource<Feature<Point>>({ wrapX: false }));
  const [routeLine] = useState(() => new Feature());
  const [tileError, setTileError] = useState(false);

  useEffect(() => { addPlace.current = onAddPlace; }, [onAddPlace]);
  useEffect(() => {
    const lineLayer = new VectorLayer({
      source: new VectorSource({ features: [routeLine], wrapX: false }), style: lineStyle,
    });
    const pinLayer = new VectorLayer({ source: pins });
    const map = createBackgroundMap(target.current!, [lineLayer, pinLayer], setTileError);
    mapRef.current = map;
    map.on('singleclick', (event) => {
      const id = map.forEachFeatureAtPixel(event.pixel, (feature) => feature.getId(), {
        layerFilter: (layer) => layer === pinLayer,
        hitTolerance: 5,
      });
      if (typeof id === 'number') addPlace.current?.(id);
    });
    return () => {
      mapRef.current = null;
      lastFocus.current = '';
      map.dispose();
    };
  }, [pins, routeLine]);

  useEffect(() => {
    const visitNumbers = new Map(placeIds.map((id, index) => [id, index + 1]));
    pins.clear();
    pins.addFeatures(places.map((place) => {
      const number = visitNumbers.get(place.id);
      const pin = new Feature(new Point(mapPosition(place)));
      pin.setId(place.id);
      pin.setStyle(new Style({
        zIndex: number === undefined ? 0 : 1,
        image: new Circle({
          radius: number === undefined ? 7 : 14,
          fill: new Fill({ color: number === undefined ? categoryColors[place.category] : '#176857' }),
          stroke: new Stroke({ color: '#fff', width: 2 }),
        }),
        text: number === undefined ? undefined : new Text({
          text: String(number), font: 'bold 12px sans-serif', fill: new Fill({ color: '#fff' }),
        }),
      }));
      return pin;
    }));
  }, [pins, places, placeIds]);

  useEffect(() => {
    // 経路は経度・緯度で組み立て、OpenLayersに描画するときだけ投影する。
    routeLine.setGeometry(line ? geoJSON.readGeometry(line) : undefined);
  }, [line, routeLine]);

  useEffect(() => {
    // 保存済みの訪問先か候補に表示範囲を合わせる。下書きの並べ替えでは地図を動かさない。
    const focusIds = new Set(focusPlaceIds);
    const focused = places.filter((place) => focusIds.has(place.id));
    const visible = focused.length > 0 ? focused : places;
    const focus = visible.map(({ id, longitude, latitude }) => `${id}:${longitude}:${latitude}`).sort().join('|');
    if (focus && focus !== lastFocus.current) {
      mapRef.current?.getView().fit(boundingExtent(visible.map(mapPosition)), {
        padding: [40, 40, 40, 40], maxZoom: 9,
      });
    }
    lastFocus.current = focus;
  }, [places, focusPlaceIds]);

  return (
    <div className={onAddPlace ? 'map-shell is-picking' : 'map-shell'}>
      <div ref={target} className="map-target" aria-label="巡回経路の地図" tabIndex={0} />
      {tileError && <Alert severity="warning" className="map-warning">背景地図を取得できませんでした。</Alert>}
    </div>
  );
}
