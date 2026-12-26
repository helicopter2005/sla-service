import { useState, useEffect } from "react";
import { post, clock, date } from "./api";
type Policy = {
  factor: number;
  horizon: number;
  step: number;
  preparation: number;
  target: number;
};
type Entry = {
  id: number;
  actor: string;
  action: string;
  entity: string;
  subject: string;
  at: string;
};
const title = {
  factor: "Коэффициент OSRM",
  horizon: "Горизонт записи, дней",
  step: "Шаг окон, мин",
  preparation: "Подготовка смены, мин",
  target: "Цель SLA, %",
};
export function Settings({
  auth,
  policy,
  refresh,
}: {
  auth: string;
  policy: Policy;
  refresh: () => void;
}) {
  const [log, show] = useState<Entry[]>([]),
    [message, say] = useState("");
  async function save(form: HTMLFormElement) {
    const data = Object.fromEntries(
      Array.from(new FormData(form), ([k, v]) => [k, Number(v)]),
    );
    try {
      await post("policy", data, auth);
      say("Настройки сохранены");
      refresh();
    } catch (e) {
      say((e as Error).message);
    }
  }
  return (
    <details className="report">
      <summary>Настройки системы и журнал действий</summary>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          save(e.currentTarget);
        }}
      >
        <div className="metrics">
          {(Object.keys(title) as (keyof Policy)[]).map((k) => (
            <label key={k}>
              {title[k]}
              {k === "step" ? (
                <select name={k} defaultValue={policy[k]}>
                  {[10, 15, 20, 30, 60].map((n) => (
                    <option key={n}>{n}</option>
                  ))}
                </select>
              ) : (
                <input
                  type="number"
                  step={k === "factor" ? 0.1 : 1}
                  min={k === "preparation" ? 0 : 1}
                  max={
                    { factor: 5, horizon: 14, preparation: 240, target: 100 }[k]
                  }
                  required
                  name={k}
                  defaultValue={policy[k]}
                />
              )}
            </label>
          ))}
        </div>
        <p>
          Параметры применяются к новым расчётам. Ранее согласованные окна
          сохраняются.
        </p>
        <button className="primary">Сохранить настройки</button>
      </form>
      <button
        onClick={() =>
          post<Entry[]>("activity", {}, auth)
            .then(show)
            .catch((e) => say(e.message))
        }
      >
        Последние 100 действий
      </button>
      {message && <p>{message}</p>}
      <div className="roster">
        {log.map((l) => (
          <p key={l.id}>
            {date(l.at)} {clock(l.at)} · {l.actor || "Без сотрудника"} ·{" "}
            {l.entity} · {l.action} · {l.subject}
          </p>
        ))}
      </div>
    </details>
  );
}
type Stock = {
  items: { id: string; name: string; quantity: number | null }[];
  history: { at: string; name: string; reason: string; delta: number }[];
};
export function Warehouse({ auth, branch }: { auth: string; branch: string }) {
  const [data, set] = useState<Stock>(),
    [msg, say] = useState(""),
    [busy, wait] = useState(false);
  async function run(body = {}) {
    wait(true);
    say("");
    try {
      set(await post<Stock>("warehouse", { branch, ...body }, auth));
    } catch {
      say("Проверьте доступность склада и остаток.");
    } finally {
      wait(false);
    }
  }
  useEffect(() => {
    run();
  }, [branch]);
  return (
    <details className="report">
      <summary>Склад отделения</summary>
      <p>
        Первый приход включает контроль остатка позиции. При закрытии смены
        неиспользованный комплект возвращается на склад.
      </p>
      <form
        className="toolbar"
        onSubmit={(e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          run({
            action: "adjust",
            equipment: f.get("item"),
            delta: Number(f.get("n")) * Number(f.get("direction")),
          });
        }}
      >
        <select name="item" aria-label="Позиция" required>
          {data?.items.map((i) => (
            <option key={i.id} value={i.id}>
              {i.name} · {i.quantity ?? "учёт не начат"}
            </option>
          ))}
        </select>
        <select name="direction" aria-label="Операция">
          <option value="1">Приход</option>
          <option value="-1">Списание</option>
        </select>
        <input
          aria-label="Количество"
          required
          type="number"
          name="n"
          min={1}
          max={1000000}
        />
        <button disabled={busy}>Провести</button>
      </form>
      {msg && <p>{msg}</p>}
      <div className="roster">
        {data?.history.map((h, i) => (
          <p key={i}>
            {date(h.at)} {clock(h.at)} · {h.name} · {h.reason} · {h.delta}
          </p>
        ))}
      </div>
    </details>
  );
}
