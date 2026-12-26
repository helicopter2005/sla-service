package pgstorage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sla/internal/platform"
	"sla/microservices/dispatch/internal/models"
)

func audit(ctx context.Context, tx *sql.Tx) error {
	_, e := tx.ExecContext(ctx, "select set_config('sla.actor',$1,true)", platform.Employee(ctx).ID)
	return e
}
func (r Resources) Policy(ctx context.Context, p *models.Policy) (models.Policy, error) {
	var current models.Policy
	if p != nil {
		tx, e := r.DB.BeginTx(ctx, nil)
		if e != nil {
			return current, e
		}
		defer tx.Rollback()
		if e = audit(ctx, tx); e != nil {
			return current, e
		}
		if _, e = tx.ExecContext(ctx, "update scheduling_policy set factor=$1,horizon=$2,step=$3,preparation=$4,target=$5", p.Factor, p.Horizon, p.Step, p.Preparation, p.Target); e != nil {
			return current, models.Invalid
		}
		return *p, tx.Commit()
	}
	e := r.DB.QueryRowContext(ctx, "select factor,horizon,step,preparation,target from scheduling_policy").Scan(&current.Factor, &current.Horizon, &current.Step, &current.Preparation, &current.Target)
	return current, e
}
func (r Resources) Activity(ctx context.Context) (json.RawMessage, error) {
	var data []byte
	e := r.DB.QueryRowContext(ctx, "select coalesce(json_agg(t),'[]') from (select * from activity order by id desc limit 100) t").Scan(&data)
	return data, e
}
func (r Resources) Card(ctx context.Context, x models.Operation) (models.Card, error) {
	var c models.Card
	var details []byte
	e := r.DB.QueryRowContext(ctx, `select s.branch_id,to_char(s.start_at at time zone b.timezone,'YYYY-MM-DD'),s.id,coalesce(p.version,0),o.status,o.client_name,o.client_phone,a.address,v.name,eng.full_name,o.time_window_start,o.time_window_end,o.details,
 coalesce((select json_agg(json_build_object('status',new_status,'at',changed_at) order by changed_at) from order_status_history where order_id=o.id),'[]'),
 coalesce((select json_agg(json_build_object('name',k.name,'quantity',req.quantity)) from service_equipment req join equipment k on k.id=req.equipment_id where req.service_id=o.service_id),'[]'),
 coalesce((select json_agg(json_build_object('action',action,'at',at) order by id) from activity where subject=o.id::text and entity='plan_items'),'[]')
 from orders o join order_addresses a on a.order_id=o.id join services v on v.id=o.service_id
 left join plan_items i on i.order_id=o.id left join courier_plans p on p.id=i.plan_id
 join courier_shifts s on s.id=coalesce(p.shift_id,o.original_shift_id) join couriers eng on eng.id=s.courier_id join branches b on b.id=s.branch_id
 where o.id=$1 and ($2::boolean or o.access_code::text=$3)`, x.Order, x.Actor != "", x.Code).Scan(&c.Branch, &c.Day, &c.Shift, &c.Version, &c.Status, &c.Name, &c.Contact, &c.Address, &c.Service, &c.Engineer, &c.Window, &c.End, &details, &c.Events, &c.Items, &c.Assignments)
	if errors.Is(e, sql.ErrNoRows) {
		return c, models.Forbidden
	}
	if e != nil {
		return c, e
	}
	return c, json.Unmarshal(details, &c.Details)
}
func (r Resources) SaveCard(ctx context.Context, x models.Operation) error {
	tx, e := r.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = audit(ctx, tx); e != nil {
		return e
	}
	raw, _ := json.Marshal(x.Details)
	res, e := tx.ExecContext(ctx, "update orders set client_name=$2,client_phone=$3,details=$4,updated_at=now() where id=$1 and status='confirmed' and time_window_start>now()", x.Order, x.Name, x.Contact, raw)
	if e != nil {
		return e
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return models.Conflict
	}
	return tx.Commit()
}
func lockStock(ctx context.Context, tx *sql.Tx, branch string) error {
	_, e := tx.ExecContext(ctx, "select pg_advisory_xact_lock(hashtextextended($1,19))", branch)
	return e
}
func moveStock(ctx context.Context, tx *sql.Tx, branch, item, shift string, n int, reason string) error {
	if n == 0 {
		return nil
	}
	if reason == "Приход" {
		if _, e := tx.ExecContext(ctx, "insert into inventory values($1,$2,0) on conflict do nothing", branch, item); e != nil {
			return models.Invalid
		}
	}
	res, e := tx.ExecContext(ctx, "update inventory set quantity=quantity+$3 where branch_id=$1 and equipment_id=$2 and quantity+$3>=case when $3<0 then reserved_stock($1,$2,nullif($4,'')::uuid) else 0 end", branch, item, n, shift)
	if e != nil {
		return e
	}
	count, _ := res.RowsAffected()
	if count != 1 {
		return models.Conflict
	}
	_, e = tx.ExecContext(ctx, "insert into movements(branch_id,equipment_id,shift_id,delta,reason,actor) values($1,$2,nullif($3,'')::uuid,$4,$5,$6)", branch, item, shift, n, reason, platform.Employee(ctx).ID)
	return e
}
func (r Resources) Warehouse(ctx context.Context, x models.Operation) (json.RawMessage, error) {
	if x.Action != "" {
		tx, e := r.DB.BeginTx(ctx, nil)
		if e != nil {
			return nil, e
		}
		defer tx.Rollback()
		if e = audit(ctx, tx); e != nil {
			return nil, e
		}
		switch x.Action {
		case "adjust":
			if e = lockStock(ctx, tx, x.Branch); e != nil {
				return nil, e
			}
			reason := "Приход"
			if x.Delta < 0 {
				reason = "Списание"
			}
			if e = moveStock(ctx, tx, x.Branch, x.Equipment, "", x.Delta, reason); e != nil {
				return nil, e
			}
		case "close", "return":
			var id string
			var field bool
			status := "active"
			if x.Action == "return" {
				status = "closed"
			}
			if e = tx.QueryRowContext(ctx, "select id,finish_on_site from courier_shifts where id=$1 and branch_id=$2 and status=$3 for update", x.Shift, x.Branch, status).Scan(&id, &field); e != nil {
				return nil, models.Conflict
			}
			var pending bool
			if e = tx.QueryRowContext(ctx, "select exists(select from plan_items i join courier_plans p on p.id=i.plan_id join orders o on o.id=i.order_id where p.shift_id=$1 and o.status<>'completed')", id).Scan(&pending); e != nil {
				return nil, e
			}
			if pending {
				return nil, models.Conflict
			}
			if e = lockStock(ctx, tx, x.Branch); e != nil {
				return nil, e
			}
			if x.Action == "close" {
				if _, e = tx.ExecContext(ctx, "update courier_shifts set status='closed',actual_end_at=now() where id=$1", id); e != nil {
					return nil, e
				}
				if field {
					break
				}
			} else if !field {
				return nil, models.Conflict
			}
			rows, e := tx.QueryContext(ctx, "update shift_equipment set returned_quantity=issued_quantity-used_quantity,reserved_quantity=0 where shift_id=$1 and issued_quantity>used_quantity+returned_quantity returning equipment_id,returned_quantity", id)
			if e != nil {
				return nil, e
			}
			returns := map[string]int{}
			for rows.Next() {
				var item string
				var n int
				if e = rows.Scan(&item, &n); e != nil {
					rows.Close()
					return nil, e
				}
				returns[item] = n
			}
			if e = rows.Err(); e != nil {
				return nil, e
			}
			for item, n := range returns {
				var tracked bool
				if e = tx.QueryRowContext(ctx, "select exists(select from movements where shift_id=$1 and equipment_id=$2 and reason='Выдача')", id, item).Scan(&tracked); e != nil {
					return nil, e
				}
				if tracked {
					if e = moveStock(ctx, tx, x.Branch, item, id, n, "Возврат"); e != nil {
						return nil, e
					}
				}
			}
			if x.Action == "return" && len(returns) == 0 {
				return nil, models.Conflict
			}
		default:
			return nil, models.Invalid
		}
		if e = tx.Commit(); e != nil {
			return nil, e
		}
	}
	var data []byte
	e := r.DB.QueryRowContext(ctx, `select json_build_object('items',coalesce((select json_agg(json_build_object('id',e.id,'name',e.name,'quantity',coalesce(i.quantity,0),'reserved',reserved_stock($1,e.id),'held',coalesce((select sum(k.issued_quantity-k.used_quantity-k.returned_quantity) from shift_equipment k join courier_shifts sh on sh.id=k.shift_id where sh.branch_id=$1 and sh.status in ('active','closed') and k.equipment_id=e.id),0)) order by e.name) from equipment e left join inventory i on i.branch_id=$1 and i.equipment_id=e.id),'[]'),'history',coalesce((select json_agg(t) from (select e.name,m.delta,m.reason,m.at from movements m join equipment e on e.id=m.equipment_id where branch_id=$1 order by m.id desc limit 100)t),'[]'))`, x.Branch).Scan(&data)
	return data, e
}
