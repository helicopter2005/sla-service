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
import "./style.css";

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
