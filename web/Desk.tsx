import { signOut, sso } from "./access";
import Admin from "./Admin";
import { Order } from "./Order";
import Board from "./Board";
import Reports from "./Reports";
import { visitTiming } from "./visitTiming";
import { useEffect, useState } from "react";
import {
  Clock3,
  ArrowRight,
  RefreshCw,
  LogOut,
  Route as Path,
  CalendarDays,
  Users,
  TriangleAlert,
} from "lucide-react";
import {
  clock,
  day,
  labels,
  plus,
  post,
  Problem,
  type Job,
  type Route,
  type Catalog,
} from "./api";
type Result = {
  routes: Route[];
  seconds: number;
  moved: number;
  status: string;
};
import Links from "./Links";
type Action = { kind: "delay" | "cancel"; job?: Job; shift: Route };
const now = () => new Date().toISOString();
export default function Desk({ branches, policy }: Catalog) {
  const [auth, sign] = useState(sso ? "sso" : ""),
    [password, type] = useState(""),
    [branch, choose] = useState(
      branches.find((b) => b.name === "Центральное отделение")?.id ||
        branches[0].id,
    ),
    [date, setDate] = useState(day(now()));
  const [routes, set] = useState<Route[]>([]),
    [busy, wait] = useState(false),
    [error, warn] = useState(""),
    [note, say] = useState(""),
    [action, ask] = useState<Action>(),
    [until, delay] = useState(""),
    [filter, find] = useState(""),
    [updated, stamp] = useState("");
  const [section, openSection] = useState<"shift" | "plan" | "warehouse">();
  const [selected, card] = useState("");
  const [auto, watch] = useState(false);
  const [currentTime, tick] = useState(Date.now);
  useEffect(() => {
    const timer = window.setInterval(() => tick(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, []);
  const q = { branch, day: date };
  async function login() {
    wait(true);
    warn("");
    try {
      const key = btoa("dispatcher:" + password);
      const user = await post<{ Role: string }>("login", {}, key);
      if (user.Role !== "dispatcher") throw new Problem(403);
      sign(key);
      type("");
    } catch {
      warn("Не удалось войти. Проверьте пароль и доступность сервиса.");
    } finally {
      wait(false);
    }
  }
  async function load(path = "schedule", args = {}) {
    wait(true);
    warn("");
    say("");
    try {
      if (path !== "schedule") {
        const result = await post<Result>(path, { ...q, ...args }, auth);
        ask(undefined);
        say(
          (path === "cancel"
            ? "Заявка отменена. "
            : path === "delay"
              ? "Задержка учтена. "
              : "План рассчитан. ") +
            "Переназначено: " +
            result.moved +
            " · Осталось в пути: " +
            Math.ceil(result.seconds / 60) +
            " мин",
        );
      }
      set((await post<Result>("schedule", q, auth)).routes);
      stamp(clock(now()));
    } catch (e) {
      ask(undefined);
      warn((e as Error).message);
      if (e instanceof Problem && e.status === 401) sign("");
    } finally {
      wait(false);
    }
  }
  useEffect(() => {
    set([]);
    stamp("");
    if (auth && date && !section) load();
  }, [auth, branch, date, section]);
  useEffect(() => {
    if (!auto || busy || selected || action || section || !auth) return;
    const id = setInterval(() => load(), 30000);
    return () => clearInterval(id);
  }, [auto, busy, selected, action, auth, section, date, branch]);
  function prompt(a: Action) {
    const t =
      a.job?.Forecast || a.job?.End || a.shift.Available || a.shift.Ready;
    const proposed = plus(Date.parse(t) > Date.now() ? t : now(), 30);
    delay(day(proposed) + "T" + clock(proposed));
    ask(a);
  }
  if (!auth)
    return (
      <form
        className="card login"
        onSubmit={(e) => {
          e.preventDefault();
          login();
        }}
      >
        <div className="eyebrow">Рабочее место</div>
        <h1>Диспетчер</h1>
        <label>
          Логин
          <input autoComplete="username" value="dispatcher" readOnly />
        </label>
        <label>
          Пароль
          <input
            required
            autoComplete="current-password"
            type="password"
            value={password}
            onChange={(e) => type(e.target.value)}
          />
        </label>
        {error && <p role="alert">{error}</p>}
        <button className="primary" disabled={busy}>
          Войти <ArrowRight />
        </button>
      </form>
    );
  if (section)
    return (
      <Admin
        operations={{
          auth,
          branch,
          date,
          tab: section,
          back: (id, d) => {
            choose(id);
            setDate(d);
            openSection(undefined);
          },
        }}
      />
    );
  const jobs = routes.flatMap((s) => s.Jobs);
  const timing = new Map(
    routes.flatMap((route) =>
      route.Jobs.map(
        (job, index) =>
          [job.ID, visitTiming(job, route, index, currentTime)] as const,
      ),
    ),
  );
  const deviations = jobs.filter(
    (job) => timing.get(job.ID) || job.Forecast,
  ).length;
  return (
    <div className="desk operations">
      <div className="bar">
        <div>
          <div className="eyebrow">Диспетчерская · Тюмень</div>
          <h1>План смен</h1>
        </div>
        <button onClick={signOut}>
          <LogOut /> Выйти
        </button>
      </div>
      <fieldset disabled={busy}>
        <div className="tabs">
          <button className="chosen" aria-current="page">
            План смен
          </button>
          <button onClick={() => openSection("shift")}>Смены</button>
          <button onClick={() => openSection("plan")}>Назначения</button>
          <button onClick={() => openSection("warehouse")}>Склад</button>
        </div>
        <div className="toolbar filters">
          <select
            aria-label="Отделение"
            value={branch}
            onChange={(e) => choose(e.target.value)}
          >
            {branches.map((b) => (
              <option key={b.id} value={b.id}>
                {b.name}
              </option>
            ))}
          </select>
          <input
            aria-label="Дата смены"
            type="date"
            value={date}
            onChange={(e) => setDate(e.target.value)}
          />
          <button onClick={() => load()} disabled={!date}>
            <RefreshCw />
            Обновить
          </button>
          <button
            className="primary"
            disabled={!routes.length}
            onClick={() => load("optimize")}
          >
            <Path />
            Оптимизировать
          </button>
        </div>
        {error && <p role="alert">{error}</p>}
        {note && (
          <p className="notice" role="status">
            {note}
          </p>
        )}
        <div className="stats">
          {[
            { icon: Users, title: "Смены", n: routes.length },
            { icon: CalendarDays, title: "Заявки", n: jobs.length },
            {
              icon: Clock3,
              title: "Завершено",
              n: jobs.filter((j) => j.Status === "completed").length,
            },
            {
              icon: TriangleAlert,
              title: "Отклонения",
              n:
                deviations +
                routes.filter(
                  (r) => r.Available && Date.parse(r.Available) > Date.now(),
                ).length,
            },
          ].map(({ icon: Icon, title, n }) => (
            <div className="card" key={title}>
              <Icon />
              <span>{title}</span>
              <b>{n}</b>
            </div>
          ))}
        </div>
        <div className="bar">
          <h2>Обзор смен</h2>
          <small>
            {busy
              ? "Обновление…"
              : updated && "Обновлено в " + updated + " · UTC+5"}
          </small>
        </div>
        <label className="autoRefresh">
          <input
            type="checkbox"
            checked={auto}
            onChange={(e) => watch(e.target.checked)}
          />{" "}
          Обновлять каждые 30 секунд
        </label>
        {routes.length > 0 && (
          <Board
            openOrder={card}
            auth={auth}
            routes={routes}
            now={currentTime}
          />
        )}
        <Reports
          target={policy.target}
          branches={branches}
          key={branch + date}
          branch={branch}
          date={date}
          auth={auth}
        />
        <h2>Маршруты инженеров</h2>
        <input
          type="search"
          className="search"
          placeholder="Поиск по инженеру, адресу или номеру заявки"
          aria-label="Поиск"
          value={filter}
          onChange={(e) => find(e.target.value)}
        />
        {!busy && !routes.length && (
          <div className="bar">
            <p>На эту дату нет смен.</p>
            <button onClick={() => openSection("shift")}>
              Перейти к созданию смены
            </button>
          </div>
        )}
        {filter &&
          !routes.some((s) =>
            [s.Name, ...s.Jobs.flatMap((j) => [j.Address, j.ID])]
              .join(" ")
              .toLowerCase()
              .includes(filter.toLowerCase()),
          ) && <p>По вашему запросу ничего не найдено.</p>}
        {routes
          .filter((s) =>
            [s.Name, ...s.Jobs.flatMap((j) => [j.Address, j.ID])]
              .join(" ")
              .toLowerCase()
              .includes(filter.toLowerCase()),
          )
          .map((s) => {
            const last = s.Jobs.at(-1),
              back = s.ReturnSeconds;
            return (
              <section className="card shift" key={s.ID}>
                <div className="bar">
                  <div>
                    <h2>{s.Name}</h2>
                    <small>
                      {s.State === "active" ? "На смене" : "Запланирована"} ·
                      Готов с {clock(s.Ready)} до {clock(s.End)} · Версия{" "}
                      {s.Version}
                    </small>
                  </div>
                  {Date.parse(s.End) > currentTime && (
                    <button onClick={() => prompt({ kind: "delay", shift: s })}>
                      <Clock3 />
                      Задержка смены
                    </button>
                  )}
                </div>
                {s.Available && (
                  <p className="notice">Доступен с {clock(s.Available)}</p>
                )}
                {!last && <small>Свободная смена</small>}
                {s.Jobs.map((j, i) => (
                  <div className="job" key={j.ID}>
                    <strong>
                      {i + 1}. {clock(j.Start)} – {clock(j.End)}
                      <small>В пути {Math.ceil(j.Travel / 60)} мин</small>
                    </strong>
                    <div>
                      <strong>{j.Service}</strong>
                      <small>
                        {j.Address} · № {j.ID.slice(0, 8)}
                      </small>
                    </div>
                    <div>
                      <span
                        className={"badge " + (timing.get(j.ID) ? "late" : "")}
                      >
                        {labels[j.Status] || j.Status}
                      </span>
                      {timing.get(j.ID) && (
                        <small
                          className={"visitTiming " + timing.get(j.ID)?.tone}
                        >
                          {timing.get(j.ID)?.label}
                        </small>
                      )}
                      {j.Arrived && <small>Прибыл в {clock(j.Arrived)}</small>}
                      {j.Forecast && (
                        <small>Прогноз до {clock(j.Forecast)}</small>
                      )}
                    </div>
                    <div className="jobActions">
                      <button className="primary" onClick={() => card(j.ID)}>
                        Карточка
                      </button>
                      {j.Status === "confirmed" &&
                        Date.parse(j.Start) > Date.now() && (
                          <button
                            onClick={() =>
                              prompt({ kind: "cancel", shift: s, job: j })
                            }
                          >
                            Отменить
                          </button>
                        )}
                      {j.Status === "in_progress" && (
                        <button
                          onClick={() =>
                            prompt({ kind: "delay", shift: s, job: j })
                          }
                        >
                          Задержка
                        </button>
                      )}
                    </div>
                    <details>
                      <summary>
                        {["confirmed", "en_route"].includes(j.Status)
                          ? "Ссылка для клиента и номер заявки"
                          : "Полный номер заявки"}
                      </summary>
                      {j.ID}
                      {["confirmed", "en_route"].includes(j.Status) && (
                        <Links order={j.ID} auth={auth} />
                      )}
                    </details>
                  </div>
                ))}
                {last && s.FinishOnSite && (
                  <small className="returnLine">
                    Завершение на последнем адресе · без возврата в отделение
                  </small>
                )}
                {last && !s.FinishOnSite && (
                  <small className="returnLine">
                    Возврат в отделение ·{" "}
                    {back == null
                      ? "маршрут недоступен"
                      : clock(
                          plus(last.Forecast || last.End, Math.ceil(back / 60)),
                        ) +
                        " · " +
                        Math.ceil(back / 60) +
                        " мин"}
                  </small>
                )}
              </section>
            );
          })}
      </fieldset>
      {selected && (
        <div className="overlay">
          <div className="card editor" role="dialog">
            <button onClick={() => card("")}>Закрыть</button>
            <Order order={selected} auth={auth} refresh={() => load()} />
          </div>
        </div>
      )}
      {action && (
        <div className="overlay">
          <form
            role="dialog"
            aria-modal="true"
            className="card"
            onSubmit={(e) => {
              e.preventDefault();
              load(action.kind, {
                ...(action.job
                  ? { order: action.job.ID }
                  : { shift: action.shift.ID }),
                ...(action.kind === "delay"
                  ? { until: until + ":00+05:00" }
                  : {}),
              });
            }}
          >
            <h2>
              {action.kind === "cancel"
                ? "Отменить заявку?"
                : "Учесть задержку"}
            </h2>
            <p>
              {action.shift.Name} ·{" "}
              {action.job
                ? clock(action.job.Start) + " · " + action.job.Address
                : date}
            </p>
            {action.kind === "delay" ? (
              <>
                <p>
                  {action.job
                    ? "Укажите, когда закончится текущая работа. Система пересчитает следующие визиты."
                    : "Укажите, с какого времени инженер сможет выезжать. Система попробует сохранить согласованные окна и при необходимости переназначить будущие визиты."}
                </p>
                <label>
                  {action.job
                    ? "Прогноз окончания работ (Тюмень)"
                    : "Инженер доступен с (Тюмень)"}
                  <input
                    required
                    type="datetime-local"
                    value={until}
                    onChange={(e) => delay(e.target.value)}
                  />
                </label>
              </>
            ) : (
              <p>
                Заявка будет снята с маршрута, оставшиеся визиты
                перераспределены.
              </p>
            )}
            <div className="actions">
              <button
                type="button"
                disabled={busy}
                onClick={() => ask(undefined)}
              >
                Назад
              </button>
              <button className="primary" disabled={busy}>
                Подтвердить
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
