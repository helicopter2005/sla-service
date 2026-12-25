import { useState } from "react";
import { post } from "./api";
export default function Links({
  order,
  auth,
}: {
  order: string;
  auth: string;
}) {
  const [url, set] = useState(""),
    [msg, say] = useState(""),
    [busy, wait] = useState(false);
  async function change(revoke: boolean) {
    wait(true);
    say("");
    try {
      const data = await post<{ token?: string }>(
        revoke ? "revoke" : "tracking-link",
        { order },
        auth,
      );
      set(data.token ? location.origin + "/track#" + data.token : "");
      say(
        revoke
          ? "Доступ отозван"
          : "Передайте ссылку только клиенту этой заявки.",
      );
    } catch {
      say("Не удалось изменить доступ к поездке. Обновите план.");
    } finally {
      wait(false);
    }
  }
  return (
    <div className="links">
      <button type="button" disabled={busy} onClick={() => change(false)}>
        Новая ссылка
      </button>
      <button type="button" disabled={busy} onClick={() => change(true)}>
        Отозвать доступ
      </button>
      {url && (
        <>
          <input
            aria-label="Ссылка на поездку"
            value={url}
            readOnly
            onFocus={(e) => e.target.select()}
          />
          <button
            type="button"
            onClick={async () => {
              try {
                await navigator.clipboard.writeText(url);
                say("Скопировано");
              } catch {
                say("Выделите ссылку и скопируйте вручную");
              }
            }}
          >
            Копировать
          </button>
        </>
      )}
      {msg && <small>{msg}</small>}
    </div>
  );
}
