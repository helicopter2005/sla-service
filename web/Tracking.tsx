import { useEffect, useState, useRef } from "react";
import { Map, Marker, NavigationControl } from "maplibre-gl";
import { cityStyle } from "./Map";
import { zoneBounds } from "./zoneGeometry";
import "maplibre-gl/dist/maplibre-gl.css";
import { clock, post, Problem } from "./api";
import { Navigation, RefreshCw } from "lucide-react";
type Fix = { longitude: number; latitude: number; recordedAt: string };
type Reading = {
  state: "pending" | "stale" | "live";
  position?: Fix;
  ttlMs?: number;
};
const messages = {
  pending: "Инженер ещё не выехал",
  stale: "Свежей позиции пока нет",
  live: "Инженер в пути",
  closed: "Доступ к поездке закрыт",
  offline: "Нет связи с сервисом",
  loading: "Проверяем поездку…",
};
const token = location.hash.slice(1);
export default function Tracking() {
  const [state, set] = useState<keyof typeof messages>("loading"),
    [fix, point] = useState<Fix>(),
    [base, setBase] = useState<"osm" | "city" | "failed">("osm"),
    [tick, refresh] = useState(0);
  const box = useRef<HTMLDivElement>(null),
    map = useRef<Map | null>(null),
    pin = useRef<Marker | null>(null);
  const inCity = !!fix && fix.longitude >= zoneBounds[0][0] &&
    fix.longitude <= zoneBounds[1][0] && fix.latitude >= zoneBounds[0][1] &&
    fix.latitude <= zoneBounds[1][1];
  useEffect(() => {
    let disposed = false,
      next: number,
      expiry: number;
    async function poll() {
      const sent = performance.now();
      try {
        if (!token) throw new Problem(410);
        const result = await post<Reading>("position", { token });
        if (disposed) return;
        clearTimeout(expiry);
        const ttl = (result.ttlMs || 0) - (performance.now() - sent);
        if (result.state === "live" && result.position && ttl > 0) {
          point(result.position);
          set("live");
          expiry = window.setTimeout(() => {
            point(undefined);
            set("stale");
          }, ttl);
        } else {
          point(undefined);
          set(result.state === "pending" ? "pending" : "stale");
        }
      } catch (e) {
        if (disposed) return;
        clearTimeout(expiry);
        point(undefined);
        if (e instanceof Problem && e.status === 410) {
          set("closed");
          return;
        }
        set("offline");
      }
      next = window.setTimeout(poll, 60000);
    }
    poll();
    const clear = () => {
      clearTimeout(next);
      clearTimeout(expiry);
      disposed = true;
      point(undefined);
      pin.current?.remove();
    };
    const visible = () => {
      if (document.hidden) {
        clear();
      } else {
        refresh((v) => v + 1);
      }
    };
    document.addEventListener("visibilitychange", visible);
    return () => {
      clear();
      document.removeEventListener("visibilitychange", visible);
    };
  }, [tick]);
  useEffect(() => {
    if (!fix || base === "failed" || (base === "city" && !inCity)) {
      pin.current?.remove();
      pin.current = null;
      map.current?.remove();
      map.current = null;
      if (!fix) setBase("osm");
      else if (base === "city") setBase("failed");
      return;
    }
    const center: [number, number] = [fix.longitude, fix.latitude];
    try {
      if (!map.current) {
        const view = new Map({
          container: box.current!,
          center,
          zoom: 15,
          attributionControl: false,
          style: base === "city" ? cityStyle : {
            version: 8,
            sources: {
              osm: {
                type: "raster",
                tiles: ["https://tile.openstreetmap.org/{z}/{x}/{y}.png"],
                tileSize: 256,
                maxzoom: 19,
              },
            },
            layers: [{ id: "streets", type: "raster", source: "osm" }],
          },
        });
        map.current = view;
        view.addControl(new NavigationControl({ showCompass: false }), "top-right");
        view.on("error", () => {
          if (map.current !== view) return;
          map.current = null;
          pin.current?.remove();
          pin.current = null;
          view.remove();
          setBase(base === "osm" ? "city" : "failed");
        });
      }
      map.current.jumpTo({ center });
      if (!pin.current)
        pin.current = new Marker({ color: "#006954" })
          .setLngLat(center)
          .addTo(map.current);
      else pin.current.setLngLat(center);
    } catch {
      map.current?.remove();
      map.current = null;
      setBase("failed");
    }
  }, [fix, base, inCity]);
  useEffect(() => () => {
    map.current?.remove();
    map.current = null;
    pin.current = null;
  }, []);
  return (
    <main>
      <section className="card success">
        <Navigation />
        <div className="eyebrow">SLA Service · Ваш визит</div>
        <h1 aria-live="polite">{messages[state]}</h1>
        <div ref={box} hidden={!fix || base === "failed"} className="live-map" />
        {fix && (
          <>
            {base === "failed" ? (
              <p>Карта недоступна. Последние координаты инженера указаны ниже.</p>
            ) : (
              <small>
                {base === "city" && "Локальная схема дорог · "}
                <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noreferrer">© OpenStreetMap contributors</a>
              </small>
            )}
            <strong>
              {fix.latitude.toFixed(5)}, {fix.longitude.toFixed(5)}
            </strong>
            <small>Позиция в {clock(fix.recordedAt)} (UTC+5)</small>
          </>
        )}
        {state !== "closed" && (
          <>
            <p>Обновляем раз в минуту. После прибытия доступ закрывается.</p>
            <button className="refresh" onClick={() => refresh(tick + 1)}>
              <RefreshCw />
              Обновить
            </button>
          </>
        )}
      </section>
    </main>
  );
}
