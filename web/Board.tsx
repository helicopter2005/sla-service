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
    const points = [
      r.Depot,
      ...r.Jobs,
      ...(r.FinishOnSite ? [] : [r.Depot]),
    ].map(({ Latitude, Longitude }, i) => {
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
    });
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
  openOrder,
}: {
  routes: Route[];
  auth: string;
  openOrder: (id: string) => void;
}) {
  const [id, select] = useState("");
  const [visit, focus] = useState("");
  const hour = 3600000;
  const from =
    Math.floor(Math.min(...routes.map((r) => Date.parse(r.Ready))) / hour) *
    hour;
  const to =
    Math.ceil(Math.max(...routes.map((r) => Date.parse(r.End))) / hour) * hour;
  const hours = Math.max(1, (to - from) / hour);
  const pct = (ms: number) => (100 * ms) / (hours * hour) + "%";
  const selected = routes.find((r) => r.ID === id);
  const job = selected?.Jobs.find((j) => j.ID === visit);
  const shortest = Math.min(
    hour,
    ...routes
      .flatMap((r) =>
        r.Jobs.map((j) => Date.parse(j.End) - Date.parse(j.Start)),
      )
      .filter((n) => n > 0),
  );
  const width = hours * Math.max(84, (64 * hour) / shortest);
  return (
    <details className="board">
      <summary>График визитов и карта смены</summary>
      <p>
        Выберите инженера, чтобы увидеть маршрут. Нажмите на время визита, чтобы
        посмотреть адрес и открыть заявку.
      </p>
      <div className="keyline">
        <span>По плану</span>
        <span className="risk">Риск опоздания</span>
        <span className="done">Завершено</span>
      </div>
      <div
        className="chartScroll"
        tabIndex={0}
        aria-label="График по времени Тюмени"
      >
        <div
          className="timeline"
          style={{ minWidth: "calc(var(--name) + " + width + "px)" }}
        >
          <b>Инженер</b>
          <div className="hourAxis">
            {Array.from({ length: hours }, (_, i) => (
              <span key={i}>
                {clock(new Date(from + i * hour).toISOString())}
              </span>
            ))}
          </div>
          {routes.map((r) => (
            <div className="chartRow" key={r.ID}>
              <button
                className="mapPick"
                aria-pressed={id === r.ID}
                onClick={() => {
                  select(r.ID);
                  focus("");
                }}
              >
                {r.Name}
                <small>Маршрут ↘</small>
              </button>
              <div
                className="track"
                style={{ backgroundSize: 100 / hours + "% 100%" }}
              >
                <div
                  className="workday"
                  style={{
                    left: pct(Date.parse(r.Ready) - from),
                    width: pct(Date.parse(r.End) - Date.parse(r.Ready)),
                  }}
                />
                {r.Jobs.map((j) => {
                  const state =
                    j.Status === "completed"
                      ? "done"
                      : !j.Arrived &&
                          Math.max(
                            Date.now(),
                            Date.parse(j.Forecast || j.Start),
                          ) > Date.parse(j.Start)
                        ? "risk"
                        : "";
                  const title =
                    clock(j.Start) +
                    " – " +
                    clock(j.End) +
                    " · " +
                    j.Service +
                    " · " +
                    j.Address;
                  return (
                    <button
                      key={j.ID}
                      title={title}
                      aria-label={title}
                      aria-pressed={visit === j.ID}
                      className={"visit " + state}
                      onClick={() => {
                        select(r.ID);
                        focus(j.ID);
                      }}
                      style={{
                        left: pct(Date.parse(j.Start) - from),
                        width:
                          "calc(" +
                          pct(Date.parse(j.End) - Date.parse(j.Start)) +
                          " - 3px)",
                      }}
                    >
                      {clock(j.Start)}
                    </button>
                  );
                })}
              </div>
            </div>
          ))}
        </div>
      </div>
      {selected && (
        <div className="routePreview">
          <div className="bar">
            <strong>Маршрут · {selected.Name}</strong>
            <button
              onClick={() => {
                select("");
                focus("");
              }}
            >
              Скрыть карту
            </button>
          </div>
          {job && (
            <div className="bar">
              <div>
                {clock(job.Start)} – {clock(job.End)} · {job.Service}
                <small>{job.Address}</small>
              </div>
              <button className="primary" onClick={() => openOrder(job.ID)}>
                Открыть заявку
              </button>
            </div>
          )}
          <Road auth={auth} key={id} route={selected} />
        </div>
      )}
    </details>
  );
}
