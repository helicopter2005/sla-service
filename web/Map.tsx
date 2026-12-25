import { useEffect, useRef, useState } from "react";
import "maplibre-gl/dist/maplibre-gl.css";
import { Map, Marker, type StyleSpecification } from "maplibre-gl";

// Local diagram follows the four nodes of tests/roads.py, with no external requests.
const style: StyleSpecification = {
  version: 8,
  sources: {
    ring: {
      type: "geojson",
      data: {
        type: "Feature",
        properties: {},
        geometry: {
          type: "LineString",
          coordinates: [
            [65.5272, 57.1522],
            [65.53, 57.16],
            [65.54, 57.16],
            [65.54, 57.1522],
            [65.5272, 57.1522],
          ],
        },
      },
    },
  },
  layers: [
    {
      id: "base",
      type: "background",
      paint: { "background-color": "#e6f0ec" },
    },
    {
      id: "road",
      type: "line",
      source: "ring",
      paint: { "line-color": "#fff", "line-width": 14 },
    },
    {
      id: "route",
      type: "line",
      source: "ring",
      paint: {
        "line-color": "#17876d",
        "line-width": 3,
        "line-dasharray": [2, 2],
      },
    },
  ],
};
export default function Diagram({ point }: { point: [number, number] }) {
  const ref = useRef<HTMLDivElement>(null),
    [failed, fail] = useState(false);
  useEffect(() => {
    let map: Map | undefined;
    try {
      map = new Map({
        container: ref.current!,
        style,
        bounds: [
          [65.5272, 57.1522],
          [65.54, 57.16],
        ],
        fitBoundsOptions: { padding: 42 },
        interactive: false,
        attributionControl: false,
      });
      map.on("error", () => fail(true));
      new Marker({ color: "#142f40" }).setLngLat(point).addTo(map);
    } catch {
      fail(true);
    }
    return () => map?.remove();
  }, [point]);
  return (
    <div className="diagram">
      <div ref={ref} />
      <span>{failed ? "Карта недоступна" : "Схема тестового маршрута"}</span>
    </div>
  );
}
