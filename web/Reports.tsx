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
  branches,
  target,
  date,
  auth,
}: {
  branch: string;
  branches: import("./api").Branch[];
  target: number;
  date: string;
  auth: string;
}) {
  const [to, end] = useState(date),
    [data, set] = useState<Report>(),
    [busy, wait] = useState(false),
    [error, warn] = useState("");
  const [rows, compare] = useState<[string, Report][]>([]);
  const [trend, series] = useState<[string, Report][]>([]);
  async function refresh() {
    wait(true);
    warn("");
    set(undefined);
    try {
      const result = await post<Report>(
        "reports",
        { branch, from: date, to },
        auth,
      );
      const all: [string, Report][] = [];
      for (const b of branches)
        all.push([
          b.name,
          b.id === branch
            ? result
            : await post<Report>(
                "reports",
                { branch: b.id, from: date, to },
                auth,
              ),
        ]);
      const daily: [string, Report][] = [];
      for (let offset = 6; offset >= 0; offset--) {
        const day = new Date(Date.parse(to) - offset * 86400000)
          .toISOString()
          .slice(0, 10);
        if (day < date) continue;
        daily.push([
          day,
          date === to
            ? result
            : await post<Report>(
                "reports",
                { branch, from: day, to: day },
                auth,
              ),
        ]);
      }
      series(daily);
      compare(all);
      set(result);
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
          <style>{`@media print{body *{visibility:hidden}.report:has(.metrics),.report:has(.metrics) *{visibility:visible}.report:has(.metrics){position:absolute;inset:0}.report button{display:none}.roster{overflow:visible}}`}</style>
          <h3>
            {branches.find((b) => b.id === branch)?.name} · {date} — {to} · Цель{" "}
            {target}%
          </h3>
          <button onClick={() => window.print()}>Печать / PDF</button>
          <button
            onClick={async () => {
              try {
                const write = (await import("write-excel-file/browser"))
                  .default;
                await write([
                  [date, to, branches.find((b) => b.id === branch)?.name || ""],
                  ["Отделение", "Заявки", "SLA, %", "Цель, %"],
                  ...rows.map(([name, r]) => [name, r.total, r.sla, target]),
                  ["День", "Заявки", "SLA, %"],
                  ...trend.map(([day, r]) => [day, r.total, r.sla]),
                  ["Инженер", "Визиты", "План, с", "Факт, с", "Загрузка, %"],
                  ...data.engineers.map((e) => [
                    e.name,
                    e.jobs,
                    e.planned,
                    e.actual,
                    e.utilization,
                  ]),
                ]).toFile("SLA-" + date + ".xlsx");
              } catch {
                warn("Ошибка выгрузки Excel");
              }
            }}
          >
            Excel
          </button>
          {rows.map(([name, r]) => (
            <p key={name}>
              {name}{" "}
              <meter max={100} low={target} optimum={100} value={r.sla ?? 0} />{" "}
              {fmt(r.sla, "%")} · заявок {r.total}
            </p>
          ))}
          {trend.length > 1 && (
            <section>
              <h4>Динамика SLA за последние {trend.length} дн. периода</h4>
              {trend.map(([day, r]) => (
                <p key={day}>
                  {day} <meter max={100} value={r.sla ?? 0} /> {fmt(r.sla, "%")}
                </p>
              ))}
            </section>
          )}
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
