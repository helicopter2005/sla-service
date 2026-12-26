import type { FeatureCollection, Polygon } from "geojson";

export type ZoneSite = {
  id: string;
  name: string;
  longitude: number;
  latitude: number;
};
type Pair = [number, number];
type Vector = [number, number, number];

export const zoneBounds: [Pair, Pair] = [
  [65.2, 56.98],
  [65.95, 57.36],
];
export const zoneColors = ["#2563a6", "#b65b12", "#168369"];
const rad = Math.PI / 180;
const direction = (longitude: number, latitude: number): Vector => [
  Math.cos(latitude * rad) * Math.cos(longitude * rad),
  Math.cos(latitude * rad) * Math.sin(longitude * rad),
  Math.sin(latitude * rad),
];
const dot = (a: Vector, b: Vector) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];

// In a gnomonic projection, great-circle boundaries become straight lines.
const center = direction(65.575, 57.17);
const east = direction(65.575 + 90, 0);
const north = direction(65.575, 57.17 + 90);
function project(longitude: number, latitude: number): Pair {
  const point = direction(longitude, latitude);
  return [
    dot(point, east) / dot(point, center),
    dot(point, north) / dot(point, center),
  ];
}
function unproject([x, y]: Pair): Pair {
  const [a, b, c] = center.map((v, i) => v + x * east[i] + y * north[i]);
  return [Math.atan2(b, a) / rad, Math.atan2(c, Math.hypot(a, b)) / rad];
}
function clip(polygon: Pair[], score: (p: Pair) => number) {
  const kept: Pair[] = [];
  for (let i = 0; i < polygon.length; i++) {
    const a = polygon[i],
      b = polygon[(i + 1) % polygon.length];
    const fa = score(a),
      fb = score(b);
    if (fa >= 0) kept.push(a);
    if (fa >= 0 !== fb >= 0) {
      const fraction = fa / (fa - fb);
      kept.push([
        a[0] + (b[0] - a[0]) * fraction,
        a[1] + (b[1] - a[1]) * fraction,
      ]);
    }
  }
  return kept;
}

export function zoneAreas(sites: ZoneSite[]): FeatureCollection<Polygon> {
  const [[west, south], [eastLimit, northLimit]] = zoneBounds;
  const outline = [
    project(west, south),
    project(eastLimit, south),
    project(eastLimit, northLimit),
    project(west, northLimit),
  ];
  const axes = sites.map((site) => direction(site.longitude, site.latitude));
  return {
    type: "FeatureCollection",
    features: sites.map((site, index) => {
      let cell = outline;
      for (let j = 0; j < axes.length; j++) {
        if (j === index) continue;
        // The closer site has the larger dot product with the home's direction.
        const delta: Vector = [
          axes[index][0] - axes[j][0],
          axes[index][1] - axes[j][1],
          axes[index][2] - axes[j][2],
        ];
        const [u, v, w] = [
          dot(delta, east),
          dot(delta, north),
          dot(delta, center),
        ];
        cell = clip(cell, ([a, b]) => u * a + v * b + w);
      }
      const ring: Pair[] = [];
      cell.forEach((start, i) => {
        const end = cell[(i + 1) % cell.length];
        for (let segment = 0; segment < 16; segment++) {
          const t = segment / 16;
          ring.push(
            unproject([
              start[0] + t * (end[0] - start[0]),
              start[1] + t * (end[1] - start[1]),
            ]),
          );
        }
      });
      if (ring.length) ring.push(ring[0]);
      return {
        type: "Feature",
        geometry: { type: "Polygon", coordinates: [ring] },
        properties: { id: site.id, name: site.name, color: zoneColors[index] },
      };
    }),
  };
}
