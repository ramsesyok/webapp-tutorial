import Alert from '@mui/material/Alert';
import Collection from 'ol/Collection.js';
import Feature from 'ol/Feature.js';
import type OLMap from 'ol/Map.js';
import type { Coordinate } from 'ol/coordinate.js';
import { containsCoordinate, getWidth } from 'ol/extent.js';
import Point from 'ol/geom/Point.js';
import Translate from 'ol/interaction/Translate.js';
import VectorLayer from 'ol/layer/Vector.js';
import { fromLonLat, toLonLat } from 'ol/proj.js';
import Cluster from 'ol/source/Cluster.js';
import VectorSource from 'ol/source/Vector.js';
import { Circle, Fill, Stroke, Style, Text } from 'ol/style.js';
import { useEffect, useRef, useState } from 'react';
import { useFormState, useWatch } from 'react-hook-form';
import { createBackgroundMap } from './background-map';
import { mapBounds } from './map-bounds';
import { useMapStore } from './map-store';
import {
  categoryColors, coordinateInput, coordinatesSchema, latitudeLimit,
  type Coordinates, type PlaceForm, type PlaceSummary,
} from './places';

const draftStyle = new Style({
  image: new Circle({
    radius: 11,
    fill: new Fill({ color: '#ffe19b' }),
    stroke: new Stroke({ color: '#503b14', width: 3 }),
  }),
});

function mapCoordinates(position: Coordinate): Coordinates {
  const [longitude, latitude] = toLonLat(position);
  return {
    longitude: Math.max(-180, Math.min(180, Number(longitude.toFixed(6)))),
    latitude: Math.max(-latitudeLimit, Math.min(latitudeLimit, Number(latitude.toFixed(6)))),
  };
}

function nearbyWorldPosition(map: OLMap, longitude: number, latitude: number) {
  const position = fromLonLat([longitude, latitude]);
  const view = map.getView();
  const worldWidth = getWidth(view.getProjection().getExtent());
  const center = view.getCenter();
  if (center) position[0] += worldWidth * Math.round((center[0] - position[0]) / worldWidth);
  return position;
}

type Props = {
  places: PlaceSummary[];
  selectedId: number | undefined;
  selectedPlace: PlaceSummary | undefined;
  control: PlaceForm['control'];
  editing: boolean;
  editingPlaceId?: number;
  onSelect: (id: number) => void;
  onPick: (coordinates: Coordinates) => void;
  onDrag: (coordinates: Coordinates) => void;
  onBoundsChange: (bbox: string) => void;
};

export function PlaceMap(props: Props) {
  const target = useRef<HTMLDivElement>(null);
  const { control, editing, editingPlaceId, onSelect, onPick, onDrag, onBoundsChange } = props;
  const actions = useRef({ onSelect, onPick, onDrag, onBoundsChange });
  const mapRef = useRef<OLMap | null>(null);
  const translateRef = useRef<Translate | null>(null);
  const [pins] = useState(() => new VectorSource<Feature<Point>>({ wrapX: true }));
  const [draftPin] = useState(() => new Feature<Point>());
  const [tileError, setTileError] = useState(false);
  const picking = useMapStore((state) => state.picking);
  const { isSubmitting } = useFormState({ control });
  // 地図はフォームの経度と緯度だけを購読する。
  const [longitudeField, latitudeField] = useWatch({ control, name: ['longitude', 'latitude'] });

  useEffect(() => {
    actions.current = { onSelect, onPick, onDrag, onBoundsChange };
  }, [onSelect, onPick, onDrag, onBoundsChange]);

  useEffect(() => {
    const clusters = new Cluster({ source: pins, distance: 36 });
    const clusterStyles = new Map<number, Style>();
    const clusterLayer = new VectorLayer({
      source: clusters,
      style: (cluster) => {
        const members = cluster.get('features') as Feature<Point>[];
        if (members.length === 1) return members[0].getStyle() as Style;
        const count = members.length;
        let style = clusterStyles.get(count);
        if (!style) {
          style = new Style({
            image: new Circle({ radius: 16, fill: new Fill({ color: '#176857' }), stroke: new Stroke({ color: '#fff', width: 2 }) }),
            text: new Text({ text: String(count), fill: new Fill({ color: '#fff' }), font: 'bold 12px system-ui' }),
          });
          clusterStyles.set(count, style);
        }
        return style;
      },
    });
    const pinLayer = new VectorLayer({ source: pins });
    const draftLayer = new VectorLayer({
      source: new VectorSource({ features: [draftPin], wrapX: true }),
      style: draftStyle,
    });
    const map = createBackgroundMap(target.current!, [clusterLayer, pinLayer, draftLayer], setTileError, true);
    mapRef.current = map;
    const view = map.getView();
    function updateLayers() {
      const grouped = (view.getZoom() ?? 0) < 8;
      clusterLayer.setVisible(grouped);
      pinLayer.setVisible(!grouped);
    }
    function reportBounds() {
      const bbox = mapBounds(map);
      if (bbox) actions.current.onBoundsChange(bbox);
    }
    updateLayers();
    reportBounds();
    view.on('change:resolution', updateLayers);
    map.on('moveend', reportBounds);
    map.on('change:size', reportBounds);
    // 保存済みのピンは動かさず、下書き用のピンだけドラッグできるようにする。
    const translate = new Translate({ features: new Collection([draftPin]), hitTolerance: 6 });
    translate.setActive(false);
    map.addInteraction(translate);
    translateRef.current = translate;
    translate.on('translateend', (event) => {
      if (event.coordinate[0] === event.startCoordinate[0] && event.coordinate[1] === event.startCoordinate[1]) return;
      const position = draftPin.getGeometry()?.getCoordinates();
      if (position) actions.current.onDrag(mapCoordinates(position));
    });
    map.on('singleclick', (event) => {
      if (useMapStore.getState().picking) {
        actions.current.onPick(mapCoordinates(event.coordinate));
        return;
      }
      const members = map.forEachFeatureAtPixel(event.pixel, (feature) =>
        (feature.get('features') as Feature<Point>[] | undefined) ?? [feature], {
        layerFilter: (layer) => layer === clusterLayer || layer === pinLayer,
        hitTolerance: 5,
      });
      if (!members) return;
      if (members.length > 1) {
        view.animate({ center: event.coordinate, zoom: (view.getZoom() ?? 0) + 2, duration: 250 });
        return;
      }
      const id = members[0].getId();
      if (typeof id === 'number') actions.current.onSelect(id);
    });
    return () => {
      mapRef.current = null;
      translateRef.current = null;
      view.un('change:resolution', updateLayers);
      clusters.setSource(null);
      draftLayer.getSource()?.clear();
      map.dispose();
    };
  }, [draftPin, pins]);

  useEffect(() => {
    pins.clear();
    pins.addFeatures(props.places.filter((place) => place.id !== editingPlaceId).map((place) => {
      const pin = new Feature(new Point(fromLonLat([place.longitude, place.latitude])));
      pin.setId(place.id);
      const selected = place.id === props.selectedId;
      pin.setStyle(new Style({
        zIndex: selected ? 1 : 0,
        image: new Circle({
          radius: selected ? 10 : 7,
          fill: new Fill({ color: categoryColors[place.category] }),
          stroke: new Stroke({ color: selected ? '#17372c' : '#ffffff', width: selected ? 3 : 2 }),
        }),
      }));
      return pin;
    }));
  }, [editingPlaceId, pins, props.places, props.selectedId]);

  const canDrag = editing && !isSubmitting;
  useEffect(() => {
    translateRef.current?.setActive(canDrag);
  }, [canDrag]);

  const draft = editing && coordinatesSchema.safeParse(coordinateInput({
    longitude: longitudeField, latitude: latitudeField,
  }));
  const draftLongitude = draft ? draft.data?.longitude : undefined;
  const draftLatitude = draft ? draft.data?.latitude : undefined;
  useEffect(() => {
    if (!editing) {
      draftPin.setGeometry(undefined);
      return;
    }
    // 入力の途中で無効になっても、直前の位置からドラッグを続けられる。
    if (draftLongitude === undefined || draftLatitude === undefined) return;
    const map = mapRef.current;
    if (!map) return;
    const position = nearbyWorldPosition(map, draftLongitude, draftLatitude);
    draftPin.setGeometry(new Point(position));
    const size = map?.getSize();
    if (map && size && !containsCoordinate(map.getView().calculateExtent(size), position)) {
      map.getView().setCenter(position);
    }
  }, [draftPin, draftLongitude, draftLatitude, editing]);

  const longitude = props.selectedPlace?.longitude;
  const latitude = props.selectedPlace?.latitude;
  useEffect(() => {
    if (editing || longitude === undefined || latitude === undefined) return;
    const map = mapRef.current;
    if (!map) return;
    map.getView().animate({
      center: nearbyWorldPosition(map, longitude, latitude),
      duration: 250,
    });
  }, [editing, longitude, latitude]);

  return (
    <div className={picking ? 'map-shell is-picking' : 'map-shell'}>
      <div ref={target} className="map-target" aria-label="世界地図" tabIndex={0} />
      {tileError && <Alert severity="warning" className="map-warning">背景地図を取得できませんでした。</Alert>}
    </div>
  );
}
