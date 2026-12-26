import { useEffect, useId, useState } from "react";
import { post } from "./api";

type Reply = { addresses: string[]; source: string };
export default function Address({
  label = "Адрес выезда в Тюмени",
  value,
  choose,
}: {
  label?: string;
  value: string;
  choose: (v: string, city: boolean) => void;
}) {
  const optionsId = useId();
  const [text, set] = useState(value),
    [items, show] = useState<string[]>([]),
    [hint, say] = useState(""),
    [city, setCity] = useState(false),
    [cursor, focus] = useState(-1);
  useEffect(() => {
    let active = true;
    if (value || text.trim().length < 2) return;
    const timer = setTimeout(async () => {
      try {
        const reply = await post<Reply>("suggest", { query: text.trim() });
        if (!active) return;
        setCity(reply.source === "osm");
        show(reply.addresses);
        say(
          reply.addresses.length
            ? reply.source === "fixture"
              ? "Тестовый справочник"
              : "Выберите дом из списка"
            : "Дом не найден. Уточните улицу и номер.",
        );
      } catch {
        if (active) say("Поиск недоступен. Повторите ввод позже.");
      }
    }, 220);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [text, value]);
  function pick(label: string) {
    set(label);
    choose(label, city);
    show([]);
    focus(-1);
    say("");
  }
  return (
    <div className="address">
      <label>
        {label}
        <input
          role="combobox"
          aria-expanded={items.length > 0}
          aria-autocomplete="list"
          aria-controls={optionsId}
          aria-activedescendant={
            cursor >= 0 ? optionsId + "-" + cursor : undefined
          }
          autoComplete="off"
          placeholder="Например, Республики 12"
          maxLength={110}
          value={text}
          onChange={(e) => {
            pick("");
            set(e.target.value);
            if (e.target.value.trim().length >= 2) say("Ищем адрес…");
          }}
          onKeyDown={(e) => {
            if (e.key === "Escape") {
              show([]);
              focus(-1);
              say("");
              return;
            }
            if (!items.length) return;
            if (e.key === "Enter") {
              e.preventDefault();
              if (cursor >= 0) pick(items[cursor]);
            }
            if (e.key === "ArrowDown" || e.key === "ArrowUp") {
              e.preventDefault();
              focus(
                (cursor +
                  (e.key === "ArrowDown" ? 1 : cursor < 0 ? 0 : -1) +
                  items.length) %
                  items.length,
              );
            }
          }}
        />
      </label>
      <small role="status">
        {value
          ? "Адрес выбран"
          : hint || "Введите минимум две буквы и выберите дом"}
      </small>
      <div
        role="listbox"
        id={optionsId}
        aria-label="Подходящие адреса"
        hidden={!items.length}
      >
        {items.map((a, i) => (
          <button
            type="button"
            role="option"
            aria-selected={cursor === i}
            id={optionsId + "-" + i}
            key={a}
            onClick={() => pick(a)}
          >
            {a}
          </button>
        ))}
      </div>
      <small>
        Адреса ©{" "}
        <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>
      </small>
    </div>
  );
}
