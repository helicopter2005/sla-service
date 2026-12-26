import Address from "./Address";
import { Settings, Warehouse } from "./Controls";
import { signOut, sso } from "./access";
import { lazy, Suspense, useEffect, useState } from "react";
import { LogOut, RefreshCw, Plus, Lock } from "lucide-react";
import {
  clock,
  day,
  labels,
  post,
  Problem,
  type Route,
  type Catalog,
} from "./api";
const ServiceZones = lazy(() => import("./ServiceZones"));
type Row = {
  id: string;
  name: string;
  employee?: string;
  address?: string;
  finish_on_site?: boolean;
  pending?: number;
  expired?: number;
  kit_revision?: number;
  branch?: string;
  minutes?: number;
  is_consumable?: boolean;
  courier_id?: string;
  branch_id?: string;
  start_at?: string;
  end_at?: string;
  preparation_minutes?: number;
  status?: string;
};
type Stock = {
  shift_id: string;
  equipment_id: string;
  planned_quantity: number;
  reserved_quantity: number;
  issued_quantity: number;
  used_quantity: number;
  returned_quantity: number;
  available_to_issue: number | null;
};
type Data = Catalog & {
  resources: {
    skills: Row[];
    equipment: Row[];
    engineers: Row[];
    shifts: Row[];
    stock: Stock[];
    inventory?: { branch: string; equipment: string; free: number }[];
    engineerSkills: { courier_id: string; skill_id: string }[] | null;
    serviceSkills: { service_id: string; skill_id: string }[] | null;
    requirements:
      | { service_id: string; equipment_id: string; quantity: number }[]
      | null;
  };
};
const kinds = {
  branch: "Отделения",
  service: "Услуги",
  engineer: "Инженеры",
  skill: "Навыки",
  equipment: "Оборудование",
  shift: "Смены",
};
type Kind = keyof typeof kinds;
const local = (t: string) => day(t) + "T" + clock(t);
const fullDate = (iso: string) => iso.split("-").reverse().join(".");
const dayMilliseconds = 24 * 60 * 60 * 1000;
const dateOffset = (iso: string, days: number) =>
  new Date(Date.parse(iso) + days * dayMilliseconds).toISOString().slice(0, 10);
const fullShiftTime = (time: string) => fullDate(day(time)) + " " + clock(time);

function ShiftDates({ start, end }: { start: string; end: string }) {
  const [startDay, setStartDay] = useState(start.slice(0, 10));
  const [endDay, setEndDay] = useState(end.slice(0, 10));
  const [startTime, setStartTime] = useState(start.slice(11));
  const [endTime, setEndTime] = useState(end.slice(11));
  return (
    <div className="shiftDates">
      <strong>Дата и время смены · Тюмень</strong>
      <div className="shiftDateRow">
        <label>
          Дата начала
          <input
            required
            type="date"
            value={startDay}
            onChange={(e) => {
              const next = e.target.value;
              if (next) {
                const offset =
                  startDay && endDay
                    ? (Date.parse(endDay) - Date.parse(startDay)) /
                      dayMilliseconds
                    : 0;
                setEndDay(dateOffset(next, Math.max(0, offset)));
              }
              setStartDay(next);
            }}
          />
        </label>
        <label>
          Начало
          <input
            required
            type="time"
            value={startTime}
            onChange={(e) => setStartTime(e.target.value)}
          />
        </label>
      </div>
      <div className="shiftDateRow">
        <label>
          Дата окончания
          <input
            required
            type="date"
            min={startDay}
            value={endDay}
            onChange={(e) => setEndDay(e.target.value)}
          />
        </label>
        <label>
          Конец
          <input
            required
            type="time"
            value={endTime}
            onChange={(e) => setEndTime(e.target.value)}
          />
        </label>
      </div>
      {startDay && endDay && (
        <p className="notice">
          Интервал · {fullDate(startDay)} {startTime} — {fullDate(endDay)}{" "}
          {endTime}
        </p>
      )}
      <input type="hidden" name="start" value={startDay + "T" + startTime} />
      <input type="hidden" name="end" value={endDay + "T" + endTime} />
    </div>
  );
}
function EquipmentChoice({ item, initial }: { item: Row; initial: number }) {
  const [enabled, toggle] = useState(initial > 0);
  return (
    <div className="kit-choice">
      <label>
        <input
          type="checkbox"
          checked={enabled}
          onChange={(e) => toggle(e.target.checked)}
        />
        {item.name}
      </label>
      {enabled && (
        <label>
          Количество, шт.
          <input
            aria-label={"Количество " + item.name}
            name={"qty-" + item.id}
            required
            type="number"
            min={1}
            max={2147483647}
            defaultValue={initial || 1}
          />
        </label>
      )}
    </div>
  );
}
type Operations = {
  auth: string;
  branch: string;
  date: string;
  tab: "plan" | "shift" | "warehouse";
  back: (branch: string, date: string) => void;
};
export default function Admin({ operations: op }: { operations?: Operations }) {
  const [pwd, password] = useState(""),
    [auth, signin] = useState(op?.auth || (sso ? "sso" : "")),
    [data, set] = useState<Data>(),
    [branch, choose] = useState(op?.branch || ""),
    [date, setDate] = useState(op?.date || day(new Date().toISOString()));
  const [address, locate] = useState<string>();
  const [routes, plan] = useState<Route[]>([]),
    [tab, show] = useState<Kind | "plan" | "warehouse">(op?.tab || "branch"),
    [draft, edit] = useState<Partial<Row>>(),
    [issue, give] = useState(false);
  const [busy, wait] = useState(false),
    [error, warn] = useState(""),
    [note, say] = useState("");
  const [zoneMapOpen, showZoneMap] = useState(false);
  const [newAccount, chooseAccount] = useState(true);
  const [query, search] = useState("");
  const [people, users] = useState<{ ID: string; Username: string }[]>([]);
  useEffect(() => {
    if (sso && !op)
      post<typeof people>("employees", {}, auth)
        .then(users)
        .catch(() => warn("Недоступен список учётных записей"));
  }, [tab]);
  const q = { branch, day: date };
  async function run(fn: () => Promise<void>) {
    wait(true);
    warn("");
    say("");
    try {
      await fn();
    } catch (e) {
      if (e instanceof Problem && e.status === 401) signin("");
      warn(
        e instanceof Problem &&
          e.status === 409 &&
          e.message.startsWith("План изменился")
          ? "Конфликт данных. Обновите список и проверьте смену, резерв и назначения."
          : (e as Error).message,
      );
    } finally {
      wait(false);
    }
  }
  async function load(key = auth) {
    const d = await post<Data>("resources", {}, key);
    set(d);
    const id =
      branch ||
      d.branches.find((b) => b.name === "Центральное отделение")?.id ||
      d.branches[0]?.id ||
      "";
    choose(id);
    if (op && tab === "plan" && id && date)
      plan(
        (
          await post<{ routes: Route[] }>(
            "schedule",
            { branch: id, day: date },
            key,
          )
        ).routes,
      );
    else plan([]);
  }
  useEffect(() => {
    if (auth) {
      plan([]);
      run(() => load());
    }
  }, [branch, date, op ? tab : null]);
  async function change(
    path: string,
    body: unknown,
    savedDay?: string,
    savedBranch?: string,
  ) {
    await run(async () => {
      await post(path, body, auth);
      edit(undefined);
      await load();
      if (savedDay) setDate(savedDay);
      if (savedBranch) choose(savedBranch);
      say("Изменения сохранены");
    });
  }
  if (!op && sso && (!auth || !data))
    return (
      <div className="card">
        {error || "Загрузка…"} <button onClick={signOut}>Выйти</button>
      </div>
    );
  if (op && (!auth || !data))
    return (
      <div className="card">
        <button onClick={() => op.back(branch, date)}>План смен</button>
        <p>{error || "Загрузка…"}</p>
      </div>
    );
  if (!auth || !data)
    return (
      <form
        className="card login"
        onSubmit={(e) => {
          e.preventDefault();
          run(async () => {
            const key = btoa("admin:" + pwd);
            await load(key);
            signin(key);
            password("");
          });
        }}
      >
        <div className="eyebrow">Управление ресурсами</div>
        <h1>Администратор</h1>
        <label>
          Логин
          <input readOnly value="admin" autoComplete="username" />
        </label>
        <label>
          Пароль
          <input
            required
            type="password"
            autoComplete="current-password"
            value={pwd}
            onChange={(e) => password(e.target.value)}
          />
        </label>
        {error && <p role="alert">{error}</p>}
        <button disabled={busy} className="primary">
          Войти
        </button>
      </form>
    );
  const r = data.resources;
  const lists: Record<Kind, Row[]> = {
    branch: data.branches,
    service: data.services,
    engineer: r.engineers || [],
    equipment: r.equipment || [],
    skill: r.skills || [],
    shift: r.shifts || [],
  };
  const descriptions = {
    branch:
      "Адрес отделения используется как точка выезда. Зоны обслуживания закреплены за тремя исходными отделениями.",
    engineer:
      "Выберите отделение. В карточке инженера укажите учётную запись и навыки.",
    service:
      "Укажите длительность визита, необходимые навыки и комплект на одну заявку.",
    equipment:
      "Расходные материалы списываются после работы. Инструменты возвращаются на склад.",
    skill:
      "Назначьте навык инженеру и укажите его в услугах, для которых он нужен.",
    shift: "",
  };
  function info(kind: Kind, x: Row) {
    if (kind === "equipment")
      return x.is_consumable ? "Расходный материал" : "Многоразовый инструмент";
    if (kind === "branch")
      return [
        x.address,
        x.id === branch ? "Выбрано для работы с инженерами" : "",
      ]
        .filter(Boolean)
        .join(" · ");
    if (kind !== "engineer" && kind !== "service") return "";
    const ids =
      kind === "engineer"
        ? (r.engineerSkills || []).filter((s) => s.courier_id === x.id)
        : (r.serviceSkills || []).filter((s) => s.service_id === x.id);
    const skills = lists.skill
      .filter((s) => ids.some((k) => k.skill_id === s.id))
      .map((s) => s.name);
    const kit = (r.requirements || [])
      .filter((k) => k.service_id === x.id)
      .map(
        (k) =>
          (lists.equipment.find((e) => e.id === k.equipment_id)?.name ||
            "Позиция") +
          " × " +
          k.quantity,
      );
    return [
      skills.join(", ") ||
        (kind === "engineer"
          ? "Навыки не указаны"
          : "Без требований к навыкам"),
      kind === "engineer"
        ? x.employee
          ? "Аккаунт привязан"
          : "Нет привязки к аккаунту"
        : kit.join(", "),
    ]
      .filter(Boolean)
      .join(" · ");
  }
  const visible =
    tab === "plan" || tab === "warehouse"
      ? []
      : lists[tab].filter((x) =>
          tab === "shift"
            ? x.branch_id === branch && x.start_at && day(x.start_at) === date
            : (tab !== "engineer" || x.branch === branch) &&
              x.name.toLowerCase().includes(query.trim().toLowerCase()),
        );
  const who = (id?: string) =>
    lists.engineer.find((x) => x.id === id)?.name || "Инженер";
  const available = (id: string) =>
    r.inventory?.find((x) => x.branch === branch && x.equipment === id)?.free ??
    0;
  const exchange = tab === "shift" && draft?.status === "active";
  const stock = (r.stock || []).filter((x) => x.shift_id === draft?.id);
  const issueShort = stock.some(
    (x) => (x.available_to_issue ?? 0) < x.reserved_quantity,
  );
  const linked =
    tab === "engineer"
      ? (r.engineerSkills || []).filter((s) => s.courier_id === draft?.id)
      : (r.serviceSkills || []).filter((s) => s.service_id === draft?.id);
  const skillIds = linked.map((s) => s.skill_id);
  const quantities: Record<string, number> = {};
  if (tab === "shift")
    for (const x of stock) quantities[x.equipment_id] = x.planned_quantity;
  if (tab === "service")
    for (const x of r.requirements || [])
      if (x.service_id === draft?.id) quantities[x.equipment_id] = x.quantity;
  function save(f: HTMLFormElement) {
    const form = new FormData(f),
      values: Record<string, unknown> = {},
      equipment: Record<string, number> = {};
    if (exchange) {
      const deltas = Object.fromEntries(
        [...form.entries()]
          .filter(([k, v]) => k.startsWith("delta-") && Number(v) !== 0)
          .map(([k, v]) => [k.slice(6), Number(v)]),
      );
      if (!Object.keys(deltas).length) {
        warn("Укажите хотя бы одну выдачу или сдачу.");
        return;
      }
      return change("warehouse", {
        action: "exchange",
        branch,
        shift: draft?.id,
        kitRevision: draft?.kit_revision,
        deltas,
      });
    }
    for (const [k, v] of form.entries()) {
      if (!v || k === "skills" || k.startsWith("account-")) continue;
      if (k.startsWith("qty-")) {
        if (issue || Number(v) > 0) equipment[k.slice(4)] = Number(v);
        continue;
      }
      values[k] = ["latitude", "longitude", "minutes"].includes(k)
        ? Number(v)
        : ["start", "end"].includes(k)
          ? v + ":00+05:00"
          : v;
    }
    if (tab === "engineer" && sso && !draft?.id && newAccount) {
      values.account = {
        username: form.get("account-username"),
        email: form.get("account-email"),
        password: form.get("account-password"),
      };
    }
    if (tab === "branch" && (!draft?.id || address !== undefined)) {
      if (!address) {
        warn("Выберите дом из подсказок.");
        return;
      }
      values.address = address;
    }
    if (tab === "shift" && !issue)
      values.finishOnSite = form.has("finishOnSite");
    if (issue)
      return change("issue", { shift: draft?.id, quantities: equipment });
    if (tab === "equipment") values.consumable = form.has("consumable");
    const savedBranch = tab === "engineer" ? String(values.branch) : undefined;
    const savedDay =
      tab === "shift" ? String(values.start).slice(0, 10) : undefined;
    if (tab === "shift") {
      const a = Date.parse(String(values.start)),
        b = Date.parse(String(values.end));
      if (
        !Number.isFinite(a) ||
        !Number.isFinite(b) ||
        b <= a + Number(values.minutes) * 60000
      ) {
        warn("Конец смены должен быть позже окончания подготовки.");
        return;
      }
      const count = draft?.id ? 1 : Number(values.days || 1);
      if (count > 1 && b - a > dayMilliseconds) {
        warn("При повторении по дням смены длиннее суток пересекаются.");
        return;
      }
      for (let offset = 0; offset < count; offset++) {
        const conflict = lists.shift.find(
          (x) =>
            x.id !== draft?.id &&
            (x.status === "planned" || x.status === "active") &&
            x.courier_id === (draft?.courier_id || values.engineer) &&
            Date.parse(x.start_at!) < b + offset * dayMilliseconds &&
            Date.parse(x.end_at!) > a + offset * dayMilliseconds,
        );
        if (conflict) {
          warn(
            who(conflict.courier_id) +
              " уже занят с " +
              fullShiftTime(conflict.start_at!) +
              " до " +
              fullShiftTime(conflict.end_at!) +
              (conflict.status === "planned"
                ? " · запланированная смена. Измените её в списке или выберите другое время."
                : " · активная смена."),
          );
          return;
        }
      }
    }
    if (draft?.id) {
      if (tab === "shift") {
        if (Date.parse(String(values.start)) === Date.parse(draft.start_at!))
          delete values.start;
        if (Date.parse(String(values.end)) === Date.parse(draft.end_at!))
          delete values.end;
        if (values.minutes === draft.preparation_minutes) delete values.minutes;
        if (values.finishOnSite === Boolean(draft.finish_on_site))
          delete values.finishOnSite;
      }
      if (values.employee === draft.employee) delete values.employee;
      if (tab === "engineer" && values.branch === draft.branch)
        delete values.branch;
      const ids = form.getAll("skills").map(String);
      if (
        (tab === "engineer" || tab === "service") &&
        (ids.length !== skillIds.length ||
          ids.some((id) => !skillIds.includes(id)))
      )
        values.skills = ids;
      if (
        (tab === "service" || tab === "shift") &&
        (Object.keys(equipment).length !== Object.keys(quantities).length ||
          Object.keys(equipment).some((k) => equipment[k] !== quantities[k]))
      )
        values.equipment = equipment;
      if (tab === "service" && values.minutes === draft.minutes)
        delete values.minutes;
      return change(
        "edit",
        { kind: tab, id: draft.id, changes: values },
        savedDay,
        savedBranch,
      );
    }
    if (tab === "shift" && Number(values.days) > 1) {
      const days = Number(values.days);
      delete values.days;
      return run(async () => {
        let created = 0;
        try {
          for (let i = 0; i < days; i++) {
            const offset = (v: unknown) =>
              new Date(Date.parse(String(v)) + i * 86400000).toISOString();
            await post(
              "create",
              {
                ...values,
                kind: tab,
                branch,
                equipment,
                start: offset(values.start),
                end: offset(values.end),
              },
              auth,
            );
            created++;
          }
        } finally {
          edit(undefined);
          await load();
          if (created && savedDay) setDate(savedDay);
          say("Создано смен: " + created + " из " + days);
        }
      });
    }
    delete values.days;
    return change(
      "create",
      {
        ...values,
        kind: tab,
        skills: form.getAll("skills"),
        equipment,
        ...(tab === "shift" ? { branch } : {}),
      },
      savedDay,
      savedBranch,
    );
  }
  return (
    <div className={op ? "desk operations" : "desk management"}>
      <div className="bar">
        <div>
          <div className="eyebrow">{op ? "Диспетчер" : "Администратор"}</div>
          <h1>
            {op
              ? tab === "warehouse"
                ? "Склад"
                : tab === "shift"
                  ? "Смены"
                  : "Назначения"
              : "Справочники и сотрудники"}
          </h1>
        </div>
        {!op && sso && (
          <a
            target="_blank"
            rel="noreferrer"
            href={sso.authServerUrl + "/admin/sla/console/#/sla/users"}
          >
            Пользователи Keycloak ↗
          </a>
        )}
        <button onClick={signOut}>
          <LogOut />
          Выйти
        </button>
      </div>
      {!op && (
        <Settings
          auth={auth}
          policy={data.policy}
          refresh={() => run(() => load())}
        />
      )}
      <fieldset disabled={busy}>
        <div className="tabs">
          {op && (
            <button onClick={() => op.back(branch, date)}>План смен</button>
          )}
          {(
            (op
              ? ["shift", "plan", "warehouse"]
              : Object.keys(kinds).filter((k) => k !== "shift")) as (
              | Kind
              | "warehouse"
              | "plan"
            )[]
          ).map((t) => (
            <button
              key={t}
              aria-current={tab === t ? "page" : undefined}
              className={tab === t ? "chosen" : ""}
              onClick={() => {
                search("");
                show(t);
                warn("");
                say("");
              }}
            >
              {t === "warehouse"
                ? "Склад"
                : t === "plan"
                  ? "Назначения"
                  : kinds[t]}
            </button>
          ))}
        </div>
        <div className="toolbar filters">
          {!op && (
            <input
              type="search"
              aria-label="Поиск по названию или имени"
              placeholder={
                tab === "engineer" ? "Поиск по имени" : "Поиск по названию"
              }
              value={query}
              onChange={(e) => search(e.target.value)}
            />
          )}
          <select
            value={branch}
            aria-label="Отделение"
            onChange={(e) => {
              search("");
              choose(e.target.value);
            }}
          >
            {data.branches.map((b) => (
              <option key={b.id} value={b.id}>
                {b.name}
              </option>
            ))}
          </select>
          {op && tab !== "warehouse" && (
            <input
              type="date"
              aria-label="Дата смены"
              value={date}
              onChange={(e) => setDate(e.target.value)}
            />
          )}
          <button onClick={() => run(() => load())}>
            <RefreshCw />
            Обновить
          </button>
        </div>
        {op && tab === "warehouse" && (
          <Warehouse
            key={branch + note + String(busy)}
            auth={auth}
            branch={branch}
          />
        )}
        {error && !draft && <p role="alert">{error}</p>}
        {note && (
          <p role="status" className="notice">
            {note}
          </p>
        )}
        {tab === "warehouse" ? null : tab === "plan" ? (
          <>
            <p>
              Выберите инженера и нажмите «Назначить». Оптимизация сохранит
              закреплённый визит.
            </p>
            {!routes.length && <p>На эту дату нет смен.</p>}
            {routes.map((s) => (
              <section className="card shift" key={s.ID}>
                <div className="bar">
                  <h2>{s.Name}</h2>
                  <small>
                    {clock(s.Ready)} – {clock(s.End)} · Версия {s.Version}
                  </small>
                </div>
                {!s.Jobs.length && <small>Свободная смена</small>}
                {s.Jobs.map((j) => (
                  <form
                    key={j.ID}
                    className="job assignment"
                    onSubmit={(e) => {
                      e.preventDefault();
                      change("assign", {
                        ...q,
                        order: j.ID,
                        from: s.ID,
                        version: s.Version,
                        shift: new FormData(e.currentTarget).get("shift"),
                      });
                    }}
                  >
                    <strong>
                      {clock(j.Start)} · {j.Service}
                      <small>
                        {j.Address} · № {j.ID.slice(0, 8)}
                      </small>
                    </strong>
                    <span>
                      <span className="badge">{labels[j.Status]}</span>
                      {j.Manual && (
                        <small>
                          <Lock /> Закреплено
                        </small>
                      )}
                    </span>
                    {j.Status === "confirmed" &&
                    Date.parse(j.Start) > Date.now() ? (
                      <div className="assignControls">
                        <select
                          name="shift"
                          aria-label="Назначить смену"
                          defaultValue={s.ID}
                        >
                          {routes.map((x) => (
                            <option key={x.ID} value={x.ID}>
                              {x.Name} · {clock(x.Ready)} – {clock(x.End)}
                            </option>
                          ))}
                        </select>
                        <button className="primary">Назначить</button>
                        {j.Manual && (
                          <button
                            type="button"
                            onClick={() =>
                              change("release", {
                                ...q,
                                order: j.ID,
                                from: s.ID,
                                version: s.Version,
                              })
                            }
                          >
                            Снять закрепление
                          </button>
                        )}
                      </div>
                    ) : (
                      <small className="lockedReason">
                        {j.Status === "confirmed"
                          ? "Время начала уже прошло"
                          : "Переназначение недоступно для этого статуса"}
                      </small>
                    )}
                  </form>
                ))}
              </section>
            ))}
          </>
        ) : (
          <section className="card shift">
            <div className="bar">
              <div>
                <h2>
                  {kinds[tab]}{" "}
                  {!op && <span className="badge">{visible.length}</span>}
                </h2>
                {!op && <small>{descriptions[tab]}</small>}
                {tab === "shift" && date && (
                  <small>{fullDate(date)} · время Тюмени</small>
                )}
              </div>
              <button
                className="primary"
                onClick={() => {
                  warn("");
                  give(false);
                  search("");
                  locate(undefined);
                  chooseAccount(true);
                  edit({});
                }}
              >
                <Plus />
                Добавить
              </button>
            </div>
            {tab === "branch" && !op && (
              <details
                className="report"
                open={zoneMapOpen}
                onToggle={(e) => showZoneMap(e.currentTarget.open)}
              >
                <summary>Карта зон обслуживания</summary>
                {zoneMapOpen && (
                  <Suspense fallback={<p>Загрузка карты…</p>}>
                    <ServiceZones auth={auth} />
                  </Suspense>
                )}
              </details>
            )}
            {tab === "shift" && !visible.length && (
              <p>На выбранную дату смен нет.</p>
            )}
            {!op && !visible.length && (
              <p className="emptyList">
                {query ? (
                  <>
                    Ничего не найдено.{" "}
                    <button onClick={() => search("")}>Сбросить поиск</button>
                  </>
                ) : (
                  "Пока нет записей. Нажмите «Добавить», чтобы создать первую."
                )}
              </p>
            )}
            {visible.map((x) => (
              <div className="bar resource" key={x.id}>
                <strong>
                  {tab === "shift"
                    ? who(x.courier_id) +
                      " · " +
                      clock(x.start_at!) +
                      " – " +
                      clock(x.end_at!)
                    : x.name}
                  {x.minutes ? " · " + x.minutes + " мин" : ""}
                  {!op && <small>{info(tab, x)}</small>}
                </strong>
                {tab === "shift" && (
                  <div className="kitSummary">
                    <small>
                      {x.finish_on_site
                        ? "Без возврата в отделение"
                        : "С возвратом в отделение"}
                    </small>
                    {!(r.stock || []).some((k) => k.shift_id === x.id) ? (
                      <small>Комплект не назначен</small>
                    ) : (
                      <div className="roster">
                        <table>
                          <thead>
                            <tr>
                              {[
                                "Комплект",
                                "План",
                                "Резерв",
                                "Выдано",
                                "Расход",
                                "Сдано",
                                "На руках",
                              ].map((t) => (
                                <th key={t}>{t}</th>
                              ))}
                            </tr>
                          </thead>
                          <tbody>
                            {(r.stock || [])
                              .filter((k) => k.shift_id === x.id)
                              .map((k) => (
                                <tr key={k.equipment_id}>
                                  <td>
                                    {
                                      lists.equipment.find(
                                        (e) => e.id === k.equipment_id,
                                      )?.name
                                    }
                                  </td>
                                  <td>{k.planned_quantity}</td>
                                  <td>{k.reserved_quantity}</td>
                                  <td>{k.issued_quantity}</td>
                                  <td>{k.used_quantity}</td>
                                  <td>{k.returned_quantity}</td>
                                  <td>
                                    {k.issued_quantity -
                                      k.used_quantity -
                                      k.returned_quantity}
                                  </td>
                                </tr>
                              ))}
                          </tbody>
                        </table>
                      </div>
                    )}
                  </div>
                )}
                {tab === "shift" &&
                  x.status === "closed" &&
                  x.finish_on_site &&
                  (r.stock || []).some(
                    (k) =>
                      k.shift_id === x.id &&
                      k.issued_quantity > k.used_quantity + k.returned_quantity,
                  ) && (
                    <button
                      onClick={() => {
                        if (
                          confirm("Принять весь оставшийся комплект на склад?")
                        )
                          change("warehouse", {
                            branch,
                            shift: x.id,
                            action: "return",
                          });
                      }}
                    >
                      Принять остаток
                    </button>
                  )}
                {tab === "shift" &&
                  x.status === "active" &&
                  (() => {
                    const pending = x.pending ?? 0,
                      expired = x.expired ?? 0;
                    const held = (r.stock || []).some(
                      (k) =>
                        k.shift_id === x.id &&
                        k.issued_quantity >
                          k.returned_quantity + k.used_quantity,
                    );
                    const blocked = pending > expired;
                    return (
                      <>
                        <button
                          onClick={() => {
                            warn("");
                            give(false);
                            edit(x);
                          }}
                        >
                          Довыдать или принять оборудование
                        </button>
                        <button
                          disabled={blocked}
                          onClick={() => {
                            const question = expired
                              ? "Отменить просроченные визиты без выезда и закрыть смену?" +
                                (held && !x.finish_on_site
                                  ? " Подтвердите, что остаток уже сдан."
                                  : "")
                              : held && !x.finish_on_site
                                ? "Подтвердите фактическую сдачу остатка и закройте смену."
                                : "Закрыть смену?";
                            if (confirm(question))
                              change("warehouse", {
                                action: "close",
                                branch,
                                shift: x.id,
                                cancelExpired: expired > 0,
                              });
                          }}
                        >
                          {expired && !blocked
                            ? "Отменить просроченные и закрыть"
                            : !held
                              ? "Закрыть смену"
                              : x.finish_on_site
                                ? "Закрыть без возврата"
                                : "Принять остаток и закрыть"}
                        </button>
                        {blocked && (
                          <small className="kitSummary">
                            Незавершённых визитов: {pending}. Завершите начатые
                            работы или перенесите либо отмените будущие записи в
                            плане смен.
                          </small>
                        )}
                        {!blocked && expired > 0 && (
                          <small className="kitSummary">
                            Просрочено без отметки о выезде: {expired}. Закрытие
                            отменит эти записи после подтверждения.
                          </small>
                        )}
                      </>
                    );
                  })()}
                {tab === "shift" && x.status === "planned" && (
                  <button
                    onClick={() => {
                      warn("");
                      give(true);
                      locate(undefined);
                      edit(x);
                    }}
                  >
                    {(r.stock || []).some((item) => item.shift_id === x.id)
                      ? "Выдать комплект"
                      : "Запустить без комплекта"}
                  </button>
                )}
                {(tab !== "shift" || x.status === "planned") && (
                  <button
                    onClick={() => {
                      warn("");
                      give(false);
                      locate(undefined);
                      edit(x);
                    }}
                  >
                    Изменить
                  </button>
                )}
                {tab === "shift" && x.status !== "planned" && (
                  <small>
                    {x.status === "active" ? "На смене" : "Смена завершена"}
                  </small>
                )}
              </div>
            ))}
          </section>
        )}
      </fieldset>
      {draft && tab !== "warehouse" && tab !== "plan" && (
        <div className="overlay">
          <form
            className={"card editor" + (tab === "shift" ? " shiftEditor" : "")}
            role="dialog"
            onSubmit={(e) => {
              e.preventDefault();
              save(e.currentTarget);
            }}
          >
            {!op && (
              <div className="eyebrow">
                {draft.id ? "Редактирование" : "Новая запись"}
              </div>
            )}
            <h2>
              {exchange
                ? "Обмен комплекта на складе"
                : issue
                  ? stock.length
                    ? "Выдача комплекта"
                    : "Запуск без комплекта"
                  : kinds[tab]}
            </h2>

            {exchange ? (
              <>
                <p>
                  Проводите операцию, когда инженер в отделении. Введите
                  положительное число для довыдачи и отрицательное для сдачи.
                  Зарезервированное под визиты остаётся у инженера.
                </p>
                {lists.equipment.map((item) => {
                  const k = stock.find((x) => x.equipment_id === item.id);
                  const held = k
                    ? k.issued_quantity - k.used_quantity - k.returned_quantity
                    : 0;
                  const free = Math.max(0, held - (k?.reserved_quantity ?? 0));
                  return (
                    <label key={item.id}>
                      {item.name} · склад свободно {available(item.id)} · на
                      руках {held} · можно сдать {free}
                      <input
                        type="number"
                        step={1}
                        min={-free}
                        max={Math.min(1000000, available(item.id))}
                        defaultValue={0}
                        name={"delta-" + item.id}
                        aria-label={"Изменение " + item.name}
                      />
                    </label>
                  );
                })}
              </>
            ) : issue ? (
              <>
                {stock.length > 0 ? (
                  <p>
                    Выдача запускает смену. Доступное количество учитывает склад
                    и резервы других смен.
                  </p>
                ) : (
                  <p className="notice">
                    Комплект смены пуст. Если нужно выдать оборудование,
                    вернитесь в список смен, нажмите «Изменить» и укажите
                    позиции и количество. При запуске без комплекта остатки
                    склада сохранятся.
                  </p>
                )}
                {issueShort && (
                  <p role="alert">
                    Складского остатка не хватает для резерва смены. Пополните
                    склад перед выдачей.
                  </p>
                )}
                {stock.map((x) => (
                  <label key={x.equipment_id}>
                    {lists.equipment.find((e) => e.id === x.equipment_id)?.name}{" "}
                    · план {x.planned_quantity} · резерв {x.reserved_quantity} ·
                    доступно к выдаче {x.available_to_issue ?? 0}
                    <input
                      type="number"
                      min={x.reserved_quantity}
                      max={x.available_to_issue ?? 0}
                      required
                      name={"qty-" + x.equipment_id}
                      defaultValue={x.available_to_issue ?? 0}
                    />
                  </label>
                ))}
              </>
            ) : (
              <>
                {tab !== "shift" && (
                  <label>
                    Название или имя
                    <input
                      name="name"
                      required
                      maxLength={150}
                      defaultValue={draft.name}
                    />
                  </label>
                )}
                {tab === "branch" && (
                  <>
                    <Address
                      label="Адрес отделения в Тюмени"
                      value={address ?? draft.address ?? ""}
                      choose={(v) => locate(v)}
                    />
                    <small>
                      Выберите дом из локального справочника. Новое отделение не
                      меняет три зоны выезда.
                    </small>
                  </>
                )}
                {tab === "shift" && (
                  <label className="finishMode">
                    <input
                      type="checkbox"
                      name="finishOnSite"
                      defaultChecked={draft.finish_on_site}
                    />
                    Завершить смену у последнего клиента
                    <small>
                      Без обратного пути. Остаток остаётся у инженера до
                      отдельной сдачи.
                    </small>
                  </label>
                )}
                {tab === "equipment" && (
                  <label>
                    <input
                      type="checkbox"
                      name="consumable"
                      defaultChecked={draft.is_consumable}
                    />{" "}
                    Расходный материал
                  </label>
                )}
                {tab === "engineer" && (
                  <label>
                    Отделение инженера
                    <select
                      name="branch"
                      aria-label="Отделение инженера"
                      required
                      defaultValue={draft.branch || branch}
                    >
                      {data.branches.map((b) => (
                        <option key={b.id} value={b.id}>
                          {b.name}
                        </option>
                      ))}
                    </select>
                  </label>
                )}
                {tab === "engineer" && sso && !draft.id && (
                  <label>
                    Как создать учётную запись
                    <select
                      value={newAccount ? "new" : "existing"}
                      onChange={(e) => chooseAccount(e.target.value === "new")}
                    >
                      <option value="new">Создать аккаунт Keycloak</option>
                      <option value="existing">
                        Привязать существующий аккаунт
                      </option>
                    </select>
                  </label>
                )}
                {tab === "engineer" && sso && !draft.id && newAccount && (
                  <>
                    <p className="notice">
                      Укажите фамилию и имя в поле выше. Роль инженера
                      назначится автоматически. При первом входе инженер сменит
                      временный пароль.
                    </p>
                    <label>
                      Логин Keycloak
                      <input
                        name="account-username"
                        required
                        autoComplete="off"
                        minLength={3}
                        maxLength={64}
                        pattern="[a-zA-Z0-9][a-zA-Z0-9._\-]{2,63}"
                      />
                    </label>
                    <label>
                      Email
                      <input
                        name="account-email"
                        required
                        type="email"
                        autoComplete="off"
                        maxLength={254}
                      />
                    </label>
                    <label>
                      Временный пароль
                      <input
                        name="account-password"
                        required
                        type="password"
                        autoComplete="new-password"
                        minLength={12}
                        maxLength={128}
                      />
                    </label>
                  </>
                )}
                {tab === "engineer" && sso && (draft.id || !newAccount) && (
                  <label>
                    Учётная запись инженера
                    <select
                      name="employee"
                      required={!draft.id}
                      defaultValue={draft.employee || ""}
                    >
                      <option value="">Не выбрана</option>
                      {people.map((p) => (
                        <option key={p.ID} value={p.ID}>
                          {p.Username}
                        </option>
                      ))}
                    </select>
                  </label>
                )}
                {tab === "engineer" && !sso && !draft.id && (
                  <label>
                    UUID сотрудника Auth (необязательно)
                    <input name="employee" />
                  </label>
                )}
                {tab === "shift" && (
                  <>
                    {!draft.id && (
                      <label>
                        Инженер
                        <select required name="engineer">
                          {lists.engineer
                            .filter((x) => x.branch === branch)
                            .map((x) => (
                              <option value={x.id} key={x.id}>
                                {x.name}
                              </option>
                            ))}
                        </select>
                      </label>
                    )}
                    {!draft.id && (
                      <label>
                        Дней подряд
                        <input
                          type="number"
                          name="days"
                          defaultValue={1}
                          min={1}
                          max={31}
                          required
                        />
                      </label>
                    )}
                    <ShiftDates
                      start={
                        draft.start_at
                          ? local(draft.start_at)
                          : (date || day(new Date().toISOString())) + "T09:00"
                      }
                      end={
                        draft.end_at
                          ? local(draft.end_at)
                          : (date || day(new Date().toISOString())) + "T18:00"
                      }
                    />
                  </>
                )}
                {(tab === "shift" || tab === "service") && (
                  <label>
                    {tab === "shift" ? "Подготовка" : "Длительность"}, мин
                    <input
                      required
                      type="number"
                      name="minutes"
                      min={tab === "shift" ? 0 : 1}
                      defaultValue={
                        draft.minutes ??
                        draft.preparation_minutes ??
                        (tab === "shift" ? data.policy.preparation : 30)
                      }
                    />
                  </label>
                )}
                {(tab === "service" || tab === "engineer") && (
                  <h3>
                    {tab === "engineer"
                      ? "Навыки инженера"
                      : "Необходимые навыки"}
                  </h3>
                )}
                {(tab === "service" || tab === "engineer") &&
                  lists.skill.map((x) => (
                    <label className="skillChoice" key={x.id}>
                      <input
                        type="checkbox"
                        name="skills"
                        value={x.id}
                        defaultChecked={skillIds.includes(x.id)}
                      />
                      {x.name}
                    </label>
                  ))}
                {(tab === "service" || tab === "shift") && (
                  <>
                    <h3>Оборудование</h3>
                    <small>
                      Отметьте нужные позиции и укажите количество каждой.
                    </small>
                  </>
                )}
                {(tab === "service" || tab === "shift") &&
                  lists.equipment.map((x) => (
                    <EquipmentChoice
                      key={x.id}
                      item={x}
                      initial={quantities[x.id] || 0}
                    />
                  ))}
              </>
            )}
            {error && <p role="alert">{error}</p>}
            <div className="actions">
              <button
                type="button"
                disabled={busy}
                onClick={() => {
                  edit(undefined);
                  warn("");
                }}
              >
                Назад
              </button>
              <button
                className="primary"
                disabled={busy || (issue && issueShort)}
              >
                {exchange
                  ? "Провести обмен"
                  : issue
                    ? stock.length
                      ? "Выдать"
                      : "Запустить смену"
                    : "Сохранить"}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
