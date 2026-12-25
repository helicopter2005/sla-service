import { useState } from "react";
import { post } from "./api";

type Engineer = {
  id: string;
  name: string;
  jobs: number;
  planned: number;
  available: number;
  actual: number | null;
  measured: number;
  utilization: number | null;
};
type Report = {
  total: number;
  cancelled: number;
  corrected: number;
  completed: number;
  early: number;
  late: number;
  onTime: number;
  pending: number;
  missing: number;
  sla: number | null;
  deviation: number | null;
  engineers: Engineer[];
};
const fmt = (n: number | null, unit: string) =>
  n === null ? "—" : n.toLocaleString("ru-RU") + unit;
const minutes = (s: number | null) =>
  s === null ? "—" : fmt(Math.round(s / 60), " мин");

export default function Reports({
  branch,
  date,
  auth,
}: {
  branch: string;
  date: string;
  auth: string;
}) {
  const [to, end] = useState(date),
    [data, set] = useState<Report>(),
    [busy, wait] = useState(false),
    [error, warn] = useState("");
  async function refresh() {
    wait(true);
    warn("");
    set(undefined);
    try {
      set(await post<Report>("reports", { branch, from: date, to }, auth));
    } catch (e) {
      warn(e instanceof Error ? e.message : "Не удалось получить отчёт");
    } finally {
      wait(false);
    }
  }
  return (
    <details className="report">
      <summary>Отчёт SLA и загрузка инженеров</summary>
      <div className="toolbar">
        С даты смены по
        <input
          aria-label="Конец отчёта"
          type="date"
          min={date}
          value={to}
          disabled={busy}
          onChange={(e) => {
            end(e.target.value);
            set(undefined);
          }}
        />
        <button disabled={busy || !date || to < date} onClick={refresh}>
          {busy ? "Расчёт…" : "Сформировать"}
        </button>
      </div>
      {error && <p role="alert">{error}</p>}
      {data && (
        <>
          <div className="metrics">
            {[
              ["В окне", fmt(data.sla, "%")],
              ["Среднее отклонение", fmt(data.deviation, " мин")],
              ["Заявки", data.total],
              ["Выполнены", data.completed],
              ["Отменены", data.cancelled],
              ["Ручные коррекции", data.corrected],
            ].map(([label, v]) => (
              <div key={label}>
                {label}
                <strong>{v}</strong>
              </div>
            ))}
          </div>
          <p>
            Раньше окна · {data.early}　Вовремя · {data.onTime}　Позже ·{" "}
            {data.late}　Ожидаются · {data.pending}　Нет отметки после окна ·{" "}
            {data.missing}
          </p>
          <small>
            SLA учитывает только отмеченные прибытия без отмен. Отклонение
            рассчитано по модулю от начала окна.
          </small>
          {data.engineers.length > 0 ? (
            <div className="roster">
              <table>
                <thead>
                  <tr>
                    {[
                      "Инженер",
                      "Визиты",
                      "Доступно",
                      "План с дорогой",
                      "Загрузка",
                      "Факт работ",
                      "Замеры",
                    ].map((h) => (
                      <th key={h}>{h}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {data.engineers.map((e) => (
                    <tr key={e.id}>
                      <td>{e.name}</td>
                      <td>{e.jobs}</td>
                      <td>{minutes(e.available)}</td>
                      <td>{minutes(e.planned)}</td>
                      <td>
                        {e.utilization !== null && (
                          <meter
                            min={0}
                            max={100}
                            value={Math.min(100, e.utilization)}
                          />
                        )}{" "}
                        {fmt(e.utilization, "%")}
                      </td>
                      <td>{minutes(e.actual)}</td>
                      <td>{e.measured}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <p>За период смен нет.</p>
          )}
          <small>
            Показан снимок на момент расчёта. После изменения расписания
            сформируйте отчёт заново.
          </small>
        </>
      )}
    </details>
  );
}
