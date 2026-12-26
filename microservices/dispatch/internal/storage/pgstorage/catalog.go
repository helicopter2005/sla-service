package pgstorage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"sla/microservices/dispatch/internal/models"
)

func (r Resources) Catalog(ctx context.Context, admin bool) (json.RawMessage, error) {
	var out json.RawMessage
	e := r.DB.QueryRowContext(ctx, `select json_build_object(
 'policy',(select row_to_json(policy) from scheduling_policy policy),'branches',(select coalesce(json_agg(json_build_object('id',id,'name',name,'timezone',timezone,'address',address) order by name),'[]') from branches where is_active),
 'services',(select coalesce(json_agg(json_build_object('id',id,'name',name,'minutes',duration_minutes) order by name),'[]') from services where is_active),
 'resources',case when $1::boolean then json_build_object(
 'skills',(select json_agg(k) from skills k),
 'equipment',(select json_agg(e) from equipment e),
 'engineers',(select json_agg(json_build_object('id',id,'branch',branch_id,'employee',employee_id,'name',full_name)) from couriers),
 'shifts',(select json_agg(to_jsonb(s)||jsonb_build_object('pending',counts.pending,'expired',counts.expired))
 from courier_shifts s cross join lateral (
 select count(*) filter(where o.status<>'completed') pending,
 count(*) filter(where o.status='confirmed' and o.time_window_end<=now()) expired
 from courier_plans p join plan_items pi on pi.plan_id=p.id join orders o on o.id=pi.order_id where p.shift_id=s.id
 ) counts),
 'inventory',(select json_agg(jsonb_build_object('branch',i.branch_id,'equipment',i.equipment_id,
 'free',greatest(0,i.quantity-reserved_stock(i.branch_id,i.equipment_id)))) from inventory i),
 'stock',(select json_agg(to_jsonb(k)||jsonb_build_object('available_to_issue',case when s.status='planned' then kit_limit(s.branch_id,k.equipment_id,k.shift_id,k.planned_quantity) else null end)) from shift_equipment k join courier_shifts s on s.id=k.shift_id),
 'engineerSkills',(select json_agg(s) from courier_skills s),
 'serviceSkills',(select json_agg(s) from service_required_skills s),
 'requirements',(select json_agg(s) from service_equipment s)) end)`, admin).Scan(&out)
	return out, e
}
func (r Resources) Create(ctx context.Context, c models.Catalog) (string, error) {
	id, e := r.create(ctx, c)
	var pg *pgconn.PgError
	if errors.As(e, &pg) && (pg.Code[:2] == "23" || pg.Code[:2] == "22") {
		return "", models.Invalid
	}
	return id, e
}
func (r Resources) create(ctx context.Context, c models.Catalog) (string, error) {
	tx, e := r.DB.BeginTx(ctx, nil)
	if e != nil {
		return "", e
	}
	defer tx.Rollback()
	if e = audit(ctx, tx); e != nil {
		return "", e
	}
	var id string
	insert := func(q string, args ...any) error {
		return tx.QueryRowContext(ctx, q+" returning id", args...).Scan(&id)
	}
	switch c.Kind {
	case "branch":
		e = insert("insert into branches values(gen_random_uuid(),$1,$2,$3,$4,'Asia/Yekaterinburg',true)", c.Name, c.Address, c.Latitude, c.Longitude)
	case "skill":
		e = insert("insert into skills(id,name) values(gen_random_uuid(),$1)", c.Name)
	case "equipment":
		e = insert("insert into equipment values(gen_random_uuid(),$1,null,$2)", c.Name, c.Consumable)
	case "service":
		e = insert("insert into services values(gen_random_uuid(),$1,null,$2,true)", c.Name, c.Minutes)
	case "engineer":
		e = insert(`insert into couriers(id,branch_id,full_name,phone,is_active,created_at,employee_id)
  select gen_random_uuid(),id,$2,'',true,now(),nullif($3,'')::uuid from branches where id=$1 and is_active`, c.Branch, c.Name, c.Employee)
		if errors.Is(e, sql.ErrNoRows) {
			return "", models.Invalid
		}
	case "shift":
		// Match the lock order used when changing an engineer's department.
		if _, e = tx.ExecContext(ctx, "lock table courier_shifts in row share mode"); e != nil {
			return "", e
		}
		var branch string
		if e = tx.QueryRowContext(ctx, "select branch_id from couriers where id=$1 for update", c.Engineer).Scan(&branch); e != nil || branch != c.Branch {
			return "", models.Invalid
		}
		var overlaps bool
		if e = tx.QueryRowContext(ctx, "select exists(select from courier_shifts where courier_id=$1 and status in ('planned','active') and start_at<$3 and end_at>$2)", c.Engineer, c.Start, c.End).Scan(&overlaps); e != nil {
			return "", e
		}
		if overlaps {
			return "", models.Conflict
		}
		e = insert("insert into courier_shifts values(gen_random_uuid(),$1,$2,$3,$4,$5,null,null,'planned')", c.Engineer, c.Branch, c.Start, c.End, c.Minutes)
		if e == nil && c.FinishOnSite {
			_, e = tx.ExecContext(ctx, "update courier_shifts set finish_on_site=true where id=$1", id)
		}
	default:
		return "", models.Invalid
	}
	if e != nil {
		return "", e
	}
	for _, k := range c.Skills {
		q := "insert into courier_skills values($1,$2)"
		if c.Kind == "service" {
			q = "insert into service_required_skills values($1,$2)"
		} else if c.Kind != "engineer" {
			return "", models.Invalid
		}
		if _, e = tx.ExecContext(ctx, q, id, k); e != nil {
			return "", e
		}
	}
	for k, n := range c.Equipment {
		q := "insert into service_equipment values($1,$2,$3)"
		if c.Kind == "shift" {
			q = "insert into shift_equipment values($1,$2,0,0,0,0,$3)"
		} else if c.Kind != "service" {
			return "", models.Invalid
		}
		if _, e = tx.ExecContext(ctx, q, id, k, n); e != nil {
			return "", e
		}
	}
	return id, tx.Commit()
}
