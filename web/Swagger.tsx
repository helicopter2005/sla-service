import { useEffect, useRef, useState } from "react";
import SwaggerUI from "swagger-ui-dist/swagger-ui-bundle.js";
import "swagger-ui-dist/swagger-ui.css";
import "./swagger.css";
import { post } from "./api";
import { signOut, sso } from "./access";

export default function Swagger({
  login,
  error,
}: {
  login: () => void;
  error: string;
}) {
  const node = useRef<HTMLDivElement>(null);
  const [profile, show] = useState<{ Role: string }>();
  const [message, report] = useState(error);
  const [issuer, offerLogin] = useState("");
  useEffect(() => {
    if (!node.current) return;
    if (sso) {
      post<{ Role: string }>("login", {}, "sso")
        .then(show)
        .catch(() => report("Не удалось проверить роль сотрудника."));
    } else {
      post<{ issuer: string }>("access", {})
        .then((x) => offerLogin(x.issuer))
        .catch(() => report("Не удалось проверить доступность Keycloak."));
    }
    let initialToken = "";
    const ui = SwaggerUI({
      domNode: node.current,
      url: "/swagger/openapi.json",
      validatorUrl: null,
      persistAuthorization: false,
      docExpansion: "list",
      filter: true,
      displayRequestDuration: true,
      async requestInterceptor(request) {
        const url = new URL(request.url, location.href);
        if (url.origin !== location.origin)
          throw new Error(
            "Swagger отправляет запросы только на текущий стенд.",
          );
        if (url.pathname.startsWith("/v1/") && initialToken && sso) {
          const key = Object.keys(request.headers).find(
            (k) => k.toLowerCase() === "authorization",
          );
          if (key && request.headers[key] === "Bearer " + initialToken) {
            try {
              await sso.updateToken(30);
              request.headers[key] = "Bearer " + sso.token;
            } catch {
              report("Сессия истекла. Войдите через Keycloak повторно.");
              throw new Error("Сессия Keycloak истекла");
            }
          }
        }
        return request;
      },
      onComplete() {
        if (sso?.token) {
          initialToken = sso.token;
          ui.preauthorizeApiKey("employee", initialToken);
        }
      },
    });
  }, []);

  return (
    <>
      <header className="swaggerHeader">
        <div>
          <a href="/">SLA Service</a>
          <h1>Тестирование API</h1>
          <p>
            Откройте операцию, нажмите Try it out, заполните поля и нажмите
            Execute.
          </p>
          <p>
            Начните с <code>catalog</code> и <code>suggest</code>. Для проверки
            бронирования используйте UUID услуги из каталога и адрес из
            подсказок. Операции записи меняют данные текущего стенда.
          </p>
          <div className="swaggerActions">
            {(issuer || sso) && (
              <button type="button" onClick={login}>
                {sso ? "Обновить вход" : "Войти через Keycloak"}
              </button>
            )}
            {sso && (
              <button type="button" onClick={signOut}>
                Выйти
              </button>
            )}
            {profile && <strong>Роль · {profile.Role}</strong>}
            <a href="/swagger/openapi.json">OpenAPI JSON</a>
          </div>
          {message && <p role="alert">{message}</p>}
        </div>
      </header>
      <div ref={node} />
    </>
  );
}
