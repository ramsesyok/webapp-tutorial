import Feature from 'ol/Feature.js';
import type Map from 'ol/Map.js';
import { boundingExtent } from 'ol/extent.js';
import Point from 'ol/geom/Point.js';
import VectorLayer from 'ol/layer/Vector.js';
import { fromLonLat } from 'ol/proj.js';
import VectorSource from 'ol/source/Vector.js';
import { Circle, Fill, Stroke, Style } from 'ol/style.js';
import { useEffect, useRef, useState } from 'react';
import type { PlaceImportRow } from './api/generated/places';
import { createBackgroundMap } from './background-map';

export function PlaceCSVMap({ rows }: { rows: PlaceImportRow[] }) {
  const target = useRef<HTMLDivElement>(null);
  const map = useRef<Map | null>(null);
  const [pins] = useState(() => new VectorSource<Feature<Point>>({ wrapX: false }));
  const [tileError, setTileError] = useState(false);

  useEffect(() => {
    const layer = new VectorLayer({ source: pins, style: new Style({
      image: new Circle({ radius: 6, fill: new Fill({ color: '#176857' }), stroke: new Stroke({ color: 'white', width: 2 }) }),
    }) });
    const instance = createBackgroundMap(target.current!, [layer], setTileError);
    map.current = instance;
    return () => {
      map.current = null;
      instance.dispose();
    };
  }, [pins]);

  useEffect(() => {
    const positions = rows.map(({ longitude, latitude }) => fromLonLat([longitude, latitude]));
    pins.clear();
    pins.addFeatures(positions.map((position) => new Feature(new Point(position))));
    if (positions.length > 0) {
      map.current?.getView().fit(boundingExtent(positions), { maxZoom: 9, padding: [40, 40, 40, 40] });
    }
  }, [pins, rows]);

  return (
    <div className="map-shell">
      <div ref={target} className="map-target" aria-label="CSVプレビュー地図" tabIndex={0} />
      {tileError && <span className="map-warning">背景地図を取得できませんでした。</span>}
    </div>
  );
}
