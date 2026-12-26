import type { Job, Route } from "./api";

export function visitTiming(
  job: Job,
  route: Route,
  index: number,
  now: number,
) {
  const end = Date.parse(job.End);
  if (job.Arrived) {
    return Date.parse(job.Arrived) > end
      ? { tone: "overdue", label: "Прибыл с опозданием" }
      : undefined;
  }
  if (job.Status !== "confirmed" && job.Status !== "en_route") return;
  if (now > end) {
    return { tone: "overdue", label: "Окно истекло · прибытие не отмечено" };
  }
  const previous = route.Jobs[index - 1];
  const departure = previous?.Forecast ?? route.Available;
  const predictedArrival = departure
    ? Date.parse(departure) + job.Travel * 1000
    : 0;
  if (now >= Date.parse(job.Start) || predictedArrival > end) {
    return { tone: "risk", label: "Риск опоздания" };
  }
}
