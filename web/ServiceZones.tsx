import { useEffect, useRef, useState } from "react";
import { Map, Marker, NavigationControl, Popup } from "maplibre-gl";
import Address from "./Address";
import { post } from "./api";
import { cityStyle } from "./Map";
import {
  zoneAreas,
  zoneBounds,
  zoneColors,
  type ZoneSite,
} from "./zoneGeometry";

type ZoneMatch = { branch: string; longitude: number; latitude: number };
type ZoneResponse = { sites: ZoneSite[]; match?: ZoneMatch };

export default function ServiceZones({ auth }: { auth: string }) {
  const [sites, setSites] = useState<ZoneSite[]>();
  const [address, choose] = useState("");
  const [match, locate] = useState<ZoneMatch>();
  const [message, report] = useState("");
  const [mapError, reportMap] = useState(false);
  const el = useRef<HTMLDivElement>(null);
  const mapRef = useRef<Map | undefined>(undefined);
  const marker = useRef<Marker | undefined>(undefined);

  useEffect(() => {
    let current = true;
    post<ZoneResponse>("service-zones", {}, auth)
      .then((data) => {
        if (current) setSites(data.sites);
      })
      .catch(() => {
        if (current) report("Не удалось загрузить зоны.");
      });
    return () => {
      current = false;
    };
  }, [auth]);

  useEffect(() => {
    if (!sites?.length || !el.current) return;
    let map: Map;
    try {
      map = new Map({
        container: el.current,
        style: structuredClone(cityStyle),
        bounds: zoneBounds,
        fitBoundsOptions: { padding: 16 },
      });
    } catch {
      reportMap(true);
      return;
    }
    mapRef.current = map;
    map.addControl(new NavigationControl(), "top-right");
    map.on("error", () => reportMap(true));
    map.once("load", () => {
      map.addSource("service-zones", {
        type: "geojson",
        data: zoneAreas(sites),
      });
      map.addLayer(
        {
          id: "zone-fills",
          type: "fill",
          source: "service-zones",
          paint: {
            "fill-color": ["get", "color"],
            "fill-opacity": 0.29,
          },
        },
        "edge",
      );
      map.addLayer(
        {
          id: "zone-borders",
          type: "line",
          source: "service-zones",
          paint: {
            "line-color": ["get", "color"],
            "line-width": 2,
          },
        },
        "edge",
      );
      map.on("click", "zone-fills", (event) => {
        const name = event.features?.[0]?.properties?.name;
        if (typeof name === "string")
          new Popup().setLngLat(event.lngLat).setText(name).addTo(map);
      });
      map.on("mouseenter", "zone-fills", () => {
        map.getCanvas().style.cursor = "pointer";
      });
      map.on("mouseleave", "zone-fills", () => {
        map.getCanvas().style.cursor = "";
      });
    });
    return () => {
      marker.current?.remove();
      marker.current = undefined;
      map.remove();
      mapRef.current = undefined;
    };
  }, [sites]);

  useEffect(() => {
    report("");
    locate(undefined);
    if (!address) return;
    let current = true;
    post<ZoneResponse>("service-zones", { address }, auth)
      .then((data) => {
        if (current) locate(data.match);
      })
      .catch(() => {
        if (current) report("Не удалось определить отделение для дома.");
      });
    return () => {
      current = false;
    };
  }, [address, auth]);

  const selected = sites?.findIndex((site) => site.id === match?.branch) ?? -1;
  useEffect(() => {
    const map = mapRef.current;
    marker.current?.remove();
    marker.current = undefined;
    if (!map || !match) return;
    const point: [number, number] = [match.longitude, match.latitude];
    marker.current = new Marker({ color: zoneColors[selected] ?? "#19384d" })
      .setLngLat(point)
      .setPopup(new Popup().setText(address))
      .addTo(map);
    map.easeTo({ center: point, zoom: 15, duration: 450 });
  }, [match, address, selected]);

  return (
    <section className="serviceZones">
      {message && <p role="alert">{message}</p>}
      {!sites && !message && <p role="status">Загрузка зон…</p>}
      {sites?.length === 0 && (
        <p>Карта зон доступна в городском профиле Тюмени.</p>
      )}
      {!!sites?.length && (
        <>
          <div className="zoneLegend" aria-label="Обозначения зон">
            {sites.map((site, i) => (
              <span key={site.id}>
                <i aria-hidden="true" style={{ background: zoneColors[i] }} />
                {site.name}
              </span>
            ))}
          </div>
          <Address
            label="Проверить адрес в зоне"
            value={address}
            choose={choose}
          />
          <div className="bar zoneActions">
            {match && selected >= 0 && (
              <p role="status">
                <strong>{sites[selected].name}</strong> · {address}
              </p>
            )}
            <button
              type="button"
              onClick={() =>
                mapRef.current?.fitBounds(zoneBounds, { padding: 16 })
              }
            >
              Показать весь город
            </button>
          </div>
          {mapError && (
            <p>
              Не удалось отобразить карту. Поиск определяет отделение по
              выбранному дому.
            </p>
          )}
          <div
            ref={el}
            className="zoneCanvas"
            aria-label="Карта зон обслуживания Тюмени"
          />
          <small>
            <a href="https://www.openstreetmap.org/copyright">
              © OpenStreetMap
            </a>
          </small>
        </>
      )}
    </section>
  );
}
