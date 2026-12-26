import { useEffect, useState } from "react";
import { post, clock, date, labels, Problem } from "./api";
export type Extra = {
  Entrance: string;
  Floor: string;
  Apartment: string;
  Intercom: string;
  Note: string;
};
export const empty: Extra = {
  Entrance: "",
  Floor: "",
  Apartment: "",
  Intercom: "",
  Note: "",
};
const names = {
  Entrance: "Подъезд",
  Floor: "Этаж",
  Apartment: "Квартира",
  Intercom: "Домофон",
  Note: "Комментарий",
};
export function Details({
  value,
  set,
}: {
  value: Extra;
  set: (v: Extra) => void;
}) {
  return (
    <details className="extra">
      <summary>Подъезд, квартира и комментарий</summary>
      <div className="detailFields">
        {(Object.keys(names) as (keyof Extra)[]).map((k) => (
          <label key={k}>
            {names[k]}
            <input
              maxLength={k === "Note" ? 500 : 32}
              value={value[k] || ""}
              onChange={(e) => set({ ...value, [k]: e.target.value })}
            />
          </label>
        ))}
      </div>
    </details>
  );
}
type Info = {
  Name: string;
  Contact: string;
  Address: string;
  Service: string;
  Engineer: string;
  Details: Extra;
  Window: string;
  End: string;
  Status: string;
  Items: { name: string; quantity: number }[];
  Events: { at: string; status: string }[];
  Assignments: { at: string; action: string }[];
};
export function Manage() {
  const [order, code] = location.hash.slice(1).split("/");
  return (
    <section className="card visitManage">
      <Order order={order} code={code} />
      <a href="/">Новая запись</a>
    </section>
  );
}
export function Order({
  order,
  auth = "",
  code,
  refresh,
}: {
  order: string;
  auth?: string;
  code?: string;
  refresh?: () => void;
}) {
  const [c, set] = useState<Info>(),
    [busy, wait] = useState(false),
    [msg, say] = useState(""),
    [until, move] = useState("");
  async function run(action = "") {
    if (
      (action === "cancel" || action === "move") &&
      !confirm(
        action === "move"
          ? "Перенести визит на указанное время?"
          : "Отменить визит?",
      )
    )
      return;
    wait(true);
    say("");
    try {
      const next = await post<Info>(
        auth ? "card" : "manage",
        {
          order,
          code,
          action,
          ...(action === "edit"
            ? { name: c?.Name, contact: c?.Contact, details: c?.Details }
            : {}),
          ...(action === "move" ? { until: until + ":00+05:00" } : {}),
        },
        auth,
      );
      set(next);
      if (action) {
        say("Изменения сохранены");
        refresh?.();
      }
    } catch (e) {
      say(
        e instanceof Problem && e.status === 409
          ? "Изменение невозможно. Проверьте закрепление, время и доступность инженера."
          : (e as Error).message,
      );
    } finally {
      wait(false);
    }
  }
  useEffect(() => {
    run();
  }, [order]);
  return (
    <fieldset className="orderInfo" disabled={busy}>
      <h2>Заявка № {order?.slice(0, 8)}</h2>
      {msg && <p role="status">{msg}</p>}
      {c && (
        <>
          <p>
            {c.Service} · {labels[c.Status] || c.Status}
          </p>
          <strong>
            {date(c.Window)} · {clock(c.Window)}–{clock(c.End)}
          </strong>
          <p>
            {c.Address} {c.Engineer && " · " + c.Engineer}
          </p>
          {auth ? (
            <>
              <label>
                Имя
                <input
                  value={c.Name}
                  onChange={(e) => set({ ...c, Name: e.target.value })}
                />
              </label>
              <label>
                Телефон
                <input
                  value={c.Contact}
                  onChange={(e) => set({ ...c, Contact: e.target.value })}
                />
              </label>
              <Details
                value={c.Details}
                set={(Details) => set({ ...c, Details })}
              />
              {c.Status === "confirmed" && (
                <button onClick={() => run("edit")}>
                  Сохранить контакты и детали
                </button>
              )}
              <p>
                {c.Items.map((i) => i.name + " × " + i.quantity).join(", ")}
              </p>
            </>
          ) : null}
          <h3>История</h3>
          {[
            ...c.Events.map((e) => ({
              at: e.at,
              action: labels[e.status] || e.status,
            })),
            ...c.Assignments,
          ]
            .sort((a, b) => a.at.localeCompare(b.at))
            .map((e, i) => (
              <p key={i}>
                {date(e.at)} {clock(e.at)} · {e.action}
              </p>
            ))}
          {c.Status === "confirmed" && Date.parse(c.Window) > Date.now() && (
            <>
              <label>
                Новое время в Тюмени
                <input
                  type="datetime-local"
                  value={until}
                  onChange={(e) => move(e.target.value)}
                />
              </label>
              <button
                className="primary"
                disabled={!until}
                onClick={() => run("move")}
              >
                Перенести
              </button>
              <button className="cancelVisit" onClick={() => run("cancel")}>
                Отменить визит
              </button>
            </>
          )}
        </>
      )}
      <button onClick={() => run()}>Обновить статус</button>
    </fieldset>
  );
}
