import { createRoot } from "react-dom/client";
import { useEffect, useState } from "react";
import { Route, ArrowUpRight, MapPin } from "lucide-react";
import { post, Catalog } from "./api";
import Client from "./Client";
import { lazy, Suspense } from "react";
const Tracking = lazy(() => import("./Tracking"));
import { connect, signOut, sso } from "./access";
import { Manage } from "./Order";
import Admin from "./Admin";
import Desk from "./Desk";
import appStyle from "./style.css?inline";
const Swagger = lazy(() => import("./Swagger"));
const swaggerLoginKey = "sla.swagger.login";
const swaggerPage =
  location.pathname === "/swagger" || location.pathname === "/swagger/";

const admin = location.pathname === "/admin";
const desk = location.pathname === "/dispatcher";
function App() {
  const [catalog, set] = useState<Catalog>(),
    [failure, fail] = useState(false);
  useEffect(() => {
    post<Catalog>("catalog")
      .then(set)
      .catch(() => fail(true));
  }, []);
  return (
    <>
      <header>
        <nav>
          <a href="/" className="brand">
            <i>
              <Route size={23} />
            </i>
            SLA Service
          </a>
          <span className="city">
            <MapPin />
            Тюмень
          </span>
          <a className="swap" href={desk ? "/" : "/dispatcher"}>
            {desk ? "Запись на выезд" : "Диспетчер"} <ArrowUpRight />
          </a>
          <a className="staff" href={admin ? "/" : "/admin"}>
            {admin ? "Запись" : "Администратор"}
          </a>
        </nav>
      </header>
      <main>
        {admin ? (
          <Admin />
        ) : failure ? (
          <p role="alert">
            Не удалось загрузить справочники. <a href="">Повторить</a>
          </p>
        ) : !catalog ? (
          <p>Загрузка…</p>
        ) : desk && catalog.branches.length ? (
          <Desk {...catalog} />
        ) : !catalog.branches.length || !catalog.services.length ? (
          <p>В справочнике пока нет отделений или услуг.</p>
        ) : (
          <Client {...catalog} />
        )}
      </main>
    </>
  );
}
const root = createRoot(document.getElementById("root")!);
async function start() {
  const swaggerLogin = desk && sessionStorage.getItem(swaggerLoginKey) === "1";
  if (swaggerPage || swaggerLogin) {
    document.title = "SLA Service · Swagger UI";
    let error = "";
    if (swaggerLogin) {
      try {
        await connect();
        if (!sso) error = "На этом стенде вход через Keycloak отключён.";
      } catch {
        error = "Не удалось войти через Keycloak. Повторите вход.";
      }
      sessionStorage.removeItem(swaggerLoginKey);
      history.replaceState(null, "", "/swagger/");
    }
    root.render(
      <Suspense fallback={<p>Загрузка Swagger UI…</p>}>
        <Swagger
          error={error}
          login={() => {
            sessionStorage.setItem(swaggerLoginKey, "1");
            location.assign("/dispatcher");
          }}
        />
      </Suspense>,
    );
    return;
  }
  const styles = document.createElement("style");
  styles.textContent = appStyle;
  document.head.append(styles);
  if (admin || desk) {
    try {
      await connect();
      if (sso) {
        const { Role } = await post<{ Role: string }>("login", {}, "sso");
        if (Role !== (admin ? "admin" : "dispatcher")) {
          root.render(
            <main>
              <p>Для этой панели нужна другая роль.</p>
              <button onClick={signOut}>Сменить пользователя</button>
            </main>,
          );
          return;
        }
      }
    } catch {
      root.render(
        <main>
          <p>Вход недоступен. Проверьте подключение и роль.</p>
          <button onClick={signOut}>Повторить вход</button>
        </main>,
      );
      return;
    }
  }
  root.render(
    location.pathname === "/visit" ? (
      <main>
        <Manage />
      </main>
    ) : location.pathname === "/track" ? (
      <Suspense fallback={null}>
        <Tracking />
      </Suspense>
    ) : (
      <App />
    ),
  );
}
start();
