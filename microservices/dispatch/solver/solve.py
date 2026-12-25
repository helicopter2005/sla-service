import json
import sys
from ortools.graph.python import min_cost_flow

def assign(groups):
    # One alternative per slot. Each parallel arc represents a feasible insertion.
    flow = min_cost_flow.SimpleMinCostFlow()
    choices = []
    for i, costs in enumerate(groups, 1):
        flow.set_node_supply(i, 1)
        for rank, cost in enumerate(costs):
            arc = flow.add_arc_with_capacity_and_unit_cost(i, 0, 1, cost * len(costs) + rank)
            choices.append((arc, rank))
    flow.set_node_supply(0, -len(groups))
    if flow.solve() != flow.OPTIMAL:
        raise RuntimeError("assignment failed")
    return [rank for arc, rank in choices if flow.flow(arc)]

if __name__ == "__main__":
    json.dump(assign(json.load(sys.stdin)), sys.stdout)
