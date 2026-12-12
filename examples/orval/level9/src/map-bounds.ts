import type Map from 'ol/Map.js';
import { transform } from 'ol/proj.js';
import { latitudeLimit } from './places';

export function mapBounds(map: Map) {
  const size = map.getSize();
  if (!size?.[0] || !size[1]) return;
  const [left, bottom, right, top] = map.getView().calculateExtent(size);
  // 経度幅を求めるまでは、日付変更線で値を折り返さない。
  const [rawWest, rawSouth] = transform([left, bottom], 'EPSG:3857', 'EPSG:4326');
  const [rawEast, rawNorth] = transform([right, top], 'EPSG:3857', 'EPSG:4326');
  const west = Math.floor(rawWest * 1e6) / 1e6;
  const east = Math.ceil(rawEast * 1e6) / 1e6;
  const south = Math.max(-latitudeLimit, Math.min(latitudeLimit, Math.floor(rawSouth * 1e6) / 1e6));
  const north = Math.max(-latitudeLimit, Math.min(latitudeLimit, Math.ceil(rawNorth * 1e6) / 1e6));
  if (east - west >= 360) return [-180, south, 180, north].join(',');
  return [normalizedLongitude(west), south, normalizedLongitude(east), north].join(',');
}

function normalizedLongitude(longitude: number) {
  return Number((((longitude + 180) % 360 + 360) % 360 - 180).toFixed(6));
}
