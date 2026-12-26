import { useEffect, useRef, useState } from "react";
import { Map, Marker, Popup, LngLatBounds } from "maplibre-gl";
import { cityStyle } from "./Map";
import { post, type Route } from "./api";
const clock = (s: string) =>
  new Date(s).toLocaleTimeString("ru", {
    timeZone: "Asia/Yekaterinburg",
    hour: "2-digit",
    minute: "2-digit",
  });
function Road({ route: r, auth }: { route: Route; auth: string }) {
  const el = useRef<HTMLDivElement>(null);
  const [error, say] = useState("");
  useEffect(() => {
    let live = true;
    const m = new Map({
      container: el.current!,
      style: structuredClone(cityStyle),
      center: [65.53, 57.15],
      zoom: 11,
    });
    const bounds = new LngLatBounds();
    const points = [r.Depot, ...r.Jobs, r.Depot].map(
      ({ Latitude, Longitude }, i) => {
        if (i <= r.Jobs.length) {
          const xy: [number, number] = [Longitude, Latitude];
          bounds.extend(xy);
          new Marker({ color: i ? "#0369a1" : "#123529" })
            .setLngLat(xy)
            .setPopup(
              new Popup().setText(
                i ? i + ". " + r.Jobs[i - 1].Address : "Отделение",
              ),
            )
            .addTo(m);
        }
        return { latitude: Latitude, longitude: Longitude };
      },
    );
    m.fitBounds(bounds, { padding: 48, maxZoom: 15, duration: 0 });
    m.once("load", async () => {
      if (!r.Jobs.length) return;
      try {
        const result = await post<{
          routes: {
            geometry: { type: "LineString"; coordinates: number[][] };
          }[];
        }>("route", { points });
        if (!live) return;
        m.addSource("plan", {
          type: "geojson",
          data: result.routes[0].geometry,
        });
        m.addLayer({
          id: "plan",
          type: "line",
          source: "plan",
          paint: { "line-color": "#0369a1", "line-width": 4 },
        });
      } catch {
        if (live) say("Маршрут недоступен. Показаны точки визитов.");
      }
    });
    const moving = r.Jobs.find((j) => j.Status === "en_route");
    const marker = new Marker({ color: "#f97316" });
    let expire: number;
    async function gps() {
      if (!moving) return;
      try {
        const pos = await post<{
          position?: { latitude: number; longitude: number };
          ttlMs: number;
        }>("fleet-position", { order: moving.ID }, auth);
        if (!live) return;
        marker.remove();
        if (pos.position && pos.ttlMs > 0) {
          marker
            .setLngLat([pos.position.longitude, pos.position.latitude])
            .addTo(m);
          clearTimeout(expire);
          expire = window.setTimeout(() => marker.remove(), pos.ttlMs);
        }
      } catch {
        marker.remove();
      }
    }
    gps();
    const timer = setInterval(gps, 15000);
    return () => {
      live = false;
      clearInterval(timer);
      clearTimeout(expire);
      marker.remove();
      m.remove();
    };
  }, [r]);
  return (
    <>
      <div ref={el} style={{ height: 350 }} />
      {error}
    </>
  );
}
export default function Board({
  routes,
  auth,
}: {
  routes: Route[];
  auth: string;
}) {
  const [id, select] = useState("");
  const from = Math.min(...routes.map((r) => Date.parse(r.Ready))),
    to = Math.max(...routes.map((r) => Date.parse(r.End)));
  const pct = (ms: number) => (100 * ms) / (to - from) + "%";
  const selected = routes.find((r) => r.ID === id);
  return (
    <details className="board">
      <summary>График визитов и карта смены</summary>
      <p>
        {clock(new Date(from).toISOString())} —{" "}
        {clock(new Date(to).toISOString())} · Красным отмечен риск опоздания,
        зелёным — завершённые визиты.
      </p>
      {routes.map((r) => (
        <div
          key={r.ID}
          style={{
            display: "grid",
            gridTemplateColumns: "28% 1fr",
            marginBottom: 6,
          }}
        >
          <button onClick={() => select(r.ID)}>{r.Name}</button>
          <div style={{ position: "relative", background: "#edf2f7" }}>
            {r.Jobs.map((j) => (
              <button
                key={j.ID}
                title={clock(j.Start) + " " + j.Address}
                onClick={() => select(r.ID)}
                style={{
                  position: "absolute",
                  left: pct(Date.parse(j.Start) - from),
                  width: pct(Date.parse(j.End) - Date.parse(j.Start)),
                  height: "100%",
                  overflow: "hidden",
                  padding: 0,
                  background:
                    j.Status === "completed"
                      ? "#047857"
                      : !j.Arrived &&
                          Math.max(
                            Date.now(),
                            Date.parse(j.Forecast || j.Start),
                          ) > Date.parse(j.Start)
                        ? "#be123c"
                        : "#0369a1",
                }}
              >
                {clock(j.Start)}
              </button>
            ))}
          </div>
        </div>
      ))}
      {selected && (
        <>
          <h3>{selected.Name}</h3>
          <Road auth={auth} key={id} route={selected} />
        </>
      )}
    </details>
  );
}
