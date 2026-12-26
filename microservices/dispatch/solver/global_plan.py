"""Fixed service starts imply an acyclic network per shift."""
import json
import sys
from ortools.sat.python import cp_model


def optimize(data):
    model = cp_model.CpModel()
    jobs = data["jobs"]
    selected = [[] for _ in jobs]
    objective = []
    warehouse_usage = {}
    scale = len(jobs) + 1
    for vehicle in data["vehicles"]:
        # -1 is the depot. Each visited node has one incoming and one outgoing leg.
        incoming, outgoing = {}, {}
        for source, target, seconds in vehicle["arcs"]:
            arc = model.new_bool_var("")
            incoming.setdefault(target, []).append(arc)
            outgoing.setdefault(source, []).append(arc)
            objective.append(arc * seconds * scale)
        model.add(sum(outgoing.get(-1, [])) == 1)
        model.add(sum(incoming.get(-1, [])) == 1)
        usage = {}
        tools = {}
        for i in vehicle["eligible"]:
            use = model.new_bool_var("")
            model.add(sum(incoming.get(i, [])) == use)
            model.add(sum(outgoing.get(i, [])) == use)
            selected[i].append((vehicle["id"], use))
            if jobs[i]["previous"] != vehicle["id"]:
                objective.append(use)
            for item, count in (jobs[i]["Consume"] or {}).items():
                usage.setdefault(item, []).append(use * count)
            for item, count in (jobs[i]["Tools"] or {}).items():
                tools.setdefault(item, []).append(use * count)
        if vehicle["planned"]:
            for item in set(vehicle["fixed"]) | set(usage) | set(tools):
                fixed = vehicle["fixed"].get(item, 0)
                bucket = warehouse_usage.setdefault(item, [])
                if item in tools:
                    peak = model.new_int_var(0, max(fixed, vehicle["capacity"].get(item, 0)), "")
                    model.add_max_equality(peak, [fixed, *tools[item]])
                    bucket.append(peak)
                else:
                    bucket.extend([fixed, *usage.get(item, [])])
        for item, terms in usage.items():
            model.add(sum(terms) <= vehicle["capacity"].get(item, 0))
    for item, terms in warehouse_usage.items():
        model.add(sum(terms) <= data["warehouse"].get(item, 0))
    for options in selected:
        model.add_exactly_one([v for _, v in options])
    model.minimize(sum(objective))
    solver = cp_model.CpSolver()
    solver.parameters.max_time_in_seconds = 2
    solver.parameters.num_search_workers = 1
    status = solver.solve(model)
    result = {"status": solver.status_name(status)}
    if status in (cp_model.OPTIMAL, cp_model.FEASIBLE):
        result["assignments"] = [next(k for k, v in opts if solver.value(v)) for opts in selected]
    return result


if __name__ == "__main__":
    json.dump(optimize(json.load(sys.stdin)), sys.stdout)

