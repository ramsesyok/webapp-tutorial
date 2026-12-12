import { getDistance } from 'ol/sphere.js';
import type { PlaceSummary } from './places';

type Coordinate = [longitude: number, latitude: number];

export function routeGeometry(placeIds: number[], placesById: ReadonlyMap<number, PlaceSummary>) {
  const coordinates: Coordinate[] = [];
  for (const id of placeIds) {
    const place = placesById.get(id);
    // 担当替えで見えない拠点を飛ばすと、実際と異なる区間が表示されてしまう。
    if (!place) return undefined;
    coordinates.push([place.longitude, place.latitude]);
  }
  if (coordinates.length < 2) return undefined;

  // GeoJSONと球面距離の計算には経度・緯度を使う。投影した地図上の長さは使わない。
  const line = { type: 'LineString' as const, coordinates };
  let distanceMeters = 0;
  for (let i = 1; i < coordinates.length; i++) {
    distanceMeters += getDistance(coordinates[i - 1], coordinates[i]);
  }
  return { line, distanceMeters };
}
