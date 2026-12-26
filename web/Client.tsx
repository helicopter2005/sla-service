import { useState, useRef, lazy, Suspense } from "react";
import {
  Activity,
  Wrench,
  Settings2,
  Check,
  ArrowRight,
  ArrowLeft,
  Clock3,
  MapPin,
  CalendarDays,
  CheckCircle2,
} from "lucide-react";
import {
  post,
  Problem,
  clock,
  day,
  date,
  labels,
  plus,
  type Catalog,
} from "./api";
const Diagram = lazy(() => import("./Map"));
import { Details, empty } from "./Order";
type Receipt = { code: string; order: string; status: string; window: string };
import Address from "./Address";
export default function Client({ services, branches, policy }: Catalog) {
  const [step, go] = useState(0),
    [service, pick] = useState(services[0]),
    [branch, choose] = useState(""),
    [city, setCity] = useState(false),
    [address, locate] = useState("");
  const [slots, show] = useState<string[]>([]),
    [selected, select] = useState(""),
    [active, setDay] = useState(""),
    [name, setName] = useState(""),
    [phone, setPhone] = useState("");
  const [copyState, copied] = useState("");
  const [receipt, finish] = useState<Receipt>(),
    [error, warn] = useState(""),
    [busy, wait] = useState(false),
    [point, mark] = useState<[number, number]>();
  const request = useRef({ data: "", key: "" });
  const [extra, details] = useState(empty);
  const query = { service: service.id, address, days: policy.horizon };
  const days = [...new Set(slots.map(day))];
  function move(n: number) {
    warn("");
    go(n);
    window.scrollTo(0, 0);
  }
  function list(w: string[]) {
    show(w);
    select("");
    setDay(w.length ? day(w[0]) : "");
    move(1);
  }
  const validPhone =
    /^(?:(?:\+7|8)[ -]?)?(?:\([0-9]{3}\)|[0-9]{3})[ -]?[0-9]{3}[ -]?[0-9]{2}[ -]?[0-9]{2}$/.test(
      phone.trim(),
    );
  const validName =
    /^[\p{L}][\p{L} .’'-]*$/u.test(name.trim()) && name.trim().length <= 100;
  async function submit() {
    if (step === 2 && (!validPhone || !validName)) return;
    if (!address || busy) return;
    if (step === 1) {
      move(2);
      return;
    }
    wait(true);
    warn("");
    try {
      if (step === 0) {
        const p = await post<{ latitude: number; longitude: number }>(
          "geocode",
          { address },
        );
        mark([p.longitude, p.latitude]);
        const reply = await post<{ windows: string[]; branch: string }>(
          "windows",
          query,
        );
        choose(reply.branch);
        list(reply.windows);
      } else {
        const body = {
          ...query,
          window: selected,
          name: name.trim(),
          contact: phone.trim(),
          details: extra,
        };
        const data = JSON.stringify(body);
        if (request.current.data !== data)
          request.current = { data, key: crypto.randomUUID() };
        finish(
          await post<Receipt>("book", { ...body, key: request.current.key }),
        );
        move(3);
      }
    } catch (e) {
      if (e instanceof Problem && e.windows) {
        list(e.windows);
        warn("Это время уже занято. Выберите другое окно.");
      } else
        warn(
          e instanceof Problem && e.status === 400
            ? "Не удалось подтвердить адрес или данные. Проверьте ввод."
            : (e as Error).message,
        );
    } finally {
      wait(false);
    }
  }
  if (receipt)
    return (
      <section className="card success receipt">
        <CheckCircle2 size={54} />
        <h1>Заявка оформлена</h1>
        <h2>
          {labels[receipt.status]} · {date(receipt.window)},{" "}
          {clock(receipt.window)}
        </h2>
        <p>
          {service.name} · {address}
        </p>
        <p>Номер заявки</p>
        <code>{receipt.order}</code>
        <p>Сохраните личную ссылку. Она даёт доступ к переносу и отмене.</p>
        <a
          className="primary"
          href={"/visit#" + receipt.order + "/" + receipt.code}
        >
          Статус и управление визитом
        </a>
        <button
          type="button"
          onClick={async () => {
            try {
              await navigator.clipboard.writeText(
                location.origin +
                  "/visit#" +
                  receipt.order +
                  "/" +
                  receipt.code,
              );
              copied("Личная ссылка скопирована");
            } catch {
              copied("Откройте статус и скопируйте адрес страницы.");
            }
          }}
        >
          Скопировать личную ссылку
        </button>
        <small role="status">{copyState}</small>
        <a className="freshVisit" href="/">
          Новая запись
        </a>
      </section>
    );
  return (
    <div className="client">
      <div className="eyebrow">Сервисный центр · Тестовый стенд</div>
      <h1>Вызов инженера</h1>
      <div className="steps">
        {["Услуга и адрес", "Дата и время", "Контакты"].map((s, i) => (
          <div
            key={s}
            aria-current={step === i ? "step" : undefined}
            className={i <= step ? "current" : ""}
          >
            <b>{i < step ? <Check /> : i + 1}</b>
            {i < step ? (
              <button
                type="button"
                disabled={busy}
                onClick={() => {
                  if (!i) select("");
                  move(i);
                }}
              >
                {s}
              </button>
            ) : (
              s
            )}
          </div>
        ))}
      </div>
      <div className="columns">
        <form
          className="card form"
          onSubmit={(e) => {
            e.preventDefault();
            submit();
          }}
        >
          <fieldset disabled={busy}>
            {step === 0 ? (
              <>
                <h2>Выберите услугу</h2>
                <p>Затем укажите адрес, чтобы увидеть свободное время.</p>
                {services.map((s) => {
                  const Icon = s.name.includes("Диаг")
                    ? Activity
                    : s.name.includes("Устан")
                      ? Wrench
                      : Settings2;
                  return (
                    <button
                      type="button"
                      className={
                        "option " + (service.id === s.id ? "chosen" : "")
                      }
                      aria-pressed={service.id === s.id}
                      key={s.id}
                      onClick={() => {
                        pick(s);
                        warn("");
                        select("");
                      }}
                    >
                      <i>
                        <Icon />
                      </i>
                      <strong>{s.name}</strong>
                      <small>{s.minutes} мин</small>
                      <span className="radio" />
                    </button>
                  );
                })}
                <Address
                  value={address}
                  choose={(v, fromCity) => {
                    setCity(fromCity);
                    locate(v);
                    mark(undefined);
                    choose("");
                    warn("");
                    select("");
                    show([]);
                  }}
                />
              </>
            ) : step === 1 ? (
              <>
                <h2>Когда вам удобно?</h2>
                <p>
                  Время указано для Тюмени (UTC+5). Доступны даты в пределах{" "}
                  {policy.horizon} дн.
                </p>
                {!days.length ? (
                  <p role="status">
                    На ближайшие дни нет свободных окон. Измените услугу или
                    адрес.
                  </p>
                ) : (
                  <>
                    <h3>Дата визита</h3>
                    <div className="tabs">
                      {days.map((d) => (
                        <button
                          type="button"
                          key={d}
                          aria-pressed={active === d}
                          className={active === d ? "chosen" : ""}
                          onClick={() => {
                            setDay(d);
                            select("");
                          }}
                        >
                          {date(d)}
                        </button>
                      ))}
                    </div>
                    <h3>Время начала</h3>
                    <div className="times">
                      {slots
                        .filter((t) => day(t) === active)
                        .map((t) => (
                          <button
                            type="button"
                            key={t}
                            aria-pressed={selected === t}
                            className={selected === t ? "chosen" : ""}
                            onClick={() => select(t)}
                          >
                            {clock(t)}
                          </button>
                        ))}
                    </div>
                  </>
                )}
              </>
            ) : (
              <>
                <h2>Как с вами связаться?</h2>
                <p>Для испытаний используйте вымышленные данные.</p>
                <div className="visitCheck">
                  <strong>
                    {date(selected)} · {clock(selected)} –{" "}
                    {clock(plus(selected, service.minutes))}
                  </strong>
                  <small>
                    {service.name} · {address}
                  </small>
                </div>
                <label>
                  Имя
                  <input
                    required
                    maxLength={100}
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    autoComplete="off"
                    placeholder="Ваше имя"
                  />
                </label>
                <label>
                  Телефон
                  <input
                    type="tel"
                    required
                    maxLength={32}
                    value={phone}
                    onChange={(e) => setPhone(e.target.value)}
                    onBlur={() => {
                      if (validPhone) {
                        const n = phone.replace(/\D/g, "").slice(-10);
                        setPhone(
                          "+7 (" +
                            n.slice(0, 3) +
                            ") " +
                            n.slice(3, 6) +
                            "-" +
                            n.slice(6, 8) +
                            "-" +
                            n.slice(8),
                        );
                      }
                    }}
                    placeholder="+7 000 000-00-00"
                    autoComplete="off"
                  />
                </label>
                <small>10 цифр без кода страны или 11 цифр с +7 или 8.</small>
                {phone && !validPhone && (
                  <p role="alert">
                    Проверьте телефон. Пример +7 (999) 123-45-67
                  </p>
                )}
                {name && !validName && (
                  <p role="alert">Укажите имя буквами, до 100 символов.</p>
                )}
                <Details value={extra} set={details} />
              </>
            )}
            {error && <p role="alert">{error}</p>}
            {step === 1 && selected && (
              <div className="visitCheck" role="status">
                Визит {date(selected)} · {clock(selected)} –{" "}
                {clock(plus(selected, service.minutes))}
              </div>
            )}
            <div className="actions">
              {step > 0 && (
                <button
                  type="button"
                  onClick={() => {
                    if (step === 1) select("");
                    move(step - 1);
                  }}
                >
                  <ArrowLeft />
                  Назад
                </button>
              )}
              {!(step === 1 && !days.length) && (
                <button
                  className="primary"
                  disabled={
                    busy ||
                    !address ||
                    (step === 1 && !selected) ||
                    (step === 2 && (!validName || !validPhone))
                  }
                >
                  {busy
                    ? "Подождите…"
                    : ["Найти время", "Продолжить", "Подтвердить запись"][step]}
                  <ArrowRight />
                </button>
              )}
            </div>
          </fieldset>
        </form>
        <aside className="card summary">
          <h2>Ваш визит</h2>
          <div>
            <Clock3 />
            <div>
              <small>Услуга</small>
              <strong>{service.name}</strong>
              <small>{service.minutes} мин</small>
            </div>
          </div>
          <div>
            <MapPin />
            <div>
              <small>Адрес</small>
              <strong>
                {address ? "Тюмень, " + address : "Ещё не выбран"}
              </strong>
              <small>
                {step > 0 && branch
                  ? branches.find((b) => b.id === branch)?.name
                  : "Отделение определим по адресу"}
              </small>
            </div>
          </div>
          <div>
            <CalendarDays />
            <div>
              <small>Дата и время</small>
              <strong>
                {selected
                  ? date(selected) +
                    " · " +
                    clock(selected) +
                    " – " +
                    clock(plus(selected, service.minutes))
                  : "Ещё не выбраны"}
              </strong>
            </div>
          </div>
          {point && (
            <Suspense fallback={null}>
              <Diagram point={point} city={city} />
            </Suspense>
          )}
          <p>Время закрепится за вами после подтверждения записи.</p>
        </aside>
      </div>
    </div>
  );
}
