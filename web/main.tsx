import { createRoot } from "react-dom/client";
import { useEffect, useState } from "react";
import { Route, ArrowUpRight, MapPin } from "lucide-react";
import { post, Catalog } from "./api";
import Client from "./Client";
import Desk from "./Desk";
import "./style.css";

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
        </nav>
      </header>
      <main>
        {failure ? (
          <p role="alert">
            Не удалось загрузить справочники. <a href="">Повторить</a>
          </p>
        ) : !catalog ? (
          <p>Загрузка…</p>
        ) : !catalog.branches.length || !catalog.services.length ? (
          <p>В справочнике пока нет отделений или услуг.</p>
        ) : desk ? (
          <Desk {...catalog} />
        ) : (
          <Client {...catalog} />
        )}
      </main>
    </>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
