import { authorization } from "./access";
export type Branch = { id: string; name: string; timezone: string };
export type Service = { id: string; name: string; minutes: number };
export type Catalog = {
  policy: {
    factor: number;
    horizon: number;
    preparation: number;
    target: number;
    step: number;
  };
  branches: Branch[];
  services: Service[];
};
export type Point = { Latitude: number; Longitude: number };
export type Job = Point & {
  Manual: boolean;
  ID: string;
  Service: string;
  Address: string;
  Start: string;
  End: string;
  Forecast: string | null;
  Arrived: string | null;
  Travel: number;
  Status: string;
};
export type Route = {
  FinishOnSite: boolean;
  Depot: Point;
  ID: string;
  Name: string;
  State: string;
  Ready: string;
  End: string;
  Available: string | null;
  Version: number;
  Jobs: Job[];
  ReturnSeconds: number | null;
};
export class Problem extends Error {
  constructor(
    public status: number,
    public windows?: string[],
    message?: string,
  ) {
    super(
      message ||
        (
          {
            400: "Проверьте параметры запроса.",
            401: "Проверьте логин и пароль.",
            403: "Нет доступа к этой операции.",
            409: "План изменился. Обновите расписание.",
          } as Record<number, string>
        )[status] ||
        "Сервис временно недоступен. Повторите попытку.",
    );
  }
}
export async function post<T>(
  path: string,
  body: unknown = {},
  auth = "",
): Promise<T> {
  let res: Response;
  try {
    res = await fetch("/v1/" + path, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        ...(auth ? { Authorization: await authorization(auth) } : {}),
      },
      body: JSON.stringify(body),
      signal: AbortSignal.timeout(9000),
    });
  } catch {
    throw new Problem(503);
  }
  const data = await res.json().catch(() => null);
  if (!res.ok || !data)
    throw new Problem(res.status, data?.windows, data?.conflict);
  return data;
}
const tz = "Asia/Yekaterinburg";
export const clock = (t: string) =>
  new Date(t).toLocaleTimeString("ru", {
    hour: "2-digit",
    minute: "2-digit",
    timeZone: tz,
  });
export const day = (t: string) =>
  new Date(t).toLocaleDateString("sv-SE", { timeZone: tz });
export const date = (t: string) =>
  new Date(t).toLocaleDateString("ru", {
    day: "numeric",
    month: "long",
    weekday: "short",
    timeZone: tz,
  });
export const plus = (t: string, minutes: number) =>
  new Date(Date.parse(t) + minutes * 60000).toISOString();
export const labels: Record<string, string> = {
  confirmed: "Подтверждена",
  en_route: "В пути",
  arrived: "На месте",
  in_progress: "В работе",
  completed: "Завершена",
  cancelled: "Отменена",
};
