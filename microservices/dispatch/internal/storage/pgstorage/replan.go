package pgstorage

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"sla/microservices/dispatch/internal/models"
	"time"
)

func (r Resources) Schedule(ctx context.Context, c models.Change) ([]models.Route, error) {
	return schedule(ctx, r.DB, c)
}
func schedule(ctx context.Context, db reader, c models.Change) ([]models.Route, error) {
	rows, e := db.QueryContext(ctx, `
 with routes as (
 select s0.id from courier_shifts s0 join branches b0 on b0.id=s0.branch_id
 join couriers eng0 on eng0.id=s0.courier_id and eng0.is_active and eng0.branch_id=b0.id
 where s0.branch_id=$1 and (s0.start_at at time zone b0.timezone)::date in ($2::date,nullif($3,'')::date) and s0.status in ('planned','active')
 ), warehouse as (
 select coalesce(json_object_agg(i.equipment_id,greatest(0,i.quantity-reserved_stock($1,i.equipment_id)+
 coalesce((select sum(k.reserved_quantity) from shift_equipment k join routes r on r.id=k.shift_id join courier_shifts other on other.id=r.id
 where other.status='planned' and other.end_at>now() and k.equipment_id=i.equipment_id),0))),'{}') stock
 from inventory i where i.branch_id=$1
 )
 select (select stock from warehouse),s.finish_on_site,eng.full_name,s.status,s.id,s.courier_id,coalesce(p.version,0),b.latitude,b.longitude,
 coalesce(s.actual_start_at,s.start_at)+s.preparation_minutes*interval '1 minute',s.end_at,s.available_after,
 (select coalesce(json_agg(k.skill_id order by k.skill_id),'[]') from courier_skills k where k.courier_id=s.courier_id),
 (select coalesce(json_object_agg(st.equipment_id,case when s.status='active' then st.issued_quantity-st.used_quantity-st.returned_quantity else st.planned_quantity end),'{}') from shift_equipment st where st.shift_id=s.id),
 (select coalesce(json_agg(json_build_object(
 'Address',a.address,'Service',(select name from services where id=o.service_id),
 'Arrived',(select max(changed_at) from order_status_history where order_id=o.id and new_status='arrived'),
 'Manual',i.manual,'ID',o.id,'Status',o.status,'Start',i.planned_start_at,'End',i.planned_end_at,'Forecast',i.forecast_end,
 'Latitude',a.latitude,'Longitude',a.longitude,'previous',s.id,'Travel',i.travel_seconds,
 'Skills',(select json_agg(k.skill_id order by k.skill_id) from service_required_skills k where k.service_id=o.service_id),
 'Consume',(select json_object_agg(k.equipment_id,k.quantity) from service_equipment k join equipment e on e.id=k.equipment_id where e.is_consumable and k.service_id=o.service_id),
 'Tools',(select json_object_agg(k.equipment_id,k.quantity) from service_equipment k join equipment e on e.id=k.equipment_id where not e.is_consumable and k.service_id=o.service_id)
 ) order by i.sequence),'[]') from plan_items i join orders o on o.id=i.order_id join order_addresses a on a.order_id=o.id where i.plan_id=p.id)
 from courier_shifts s join branches b on b.id=s.branch_id and b.is_active
 join couriers eng on eng.id=s.courier_id and eng.is_active and eng.branch_id=b.id
 left join courier_plans p on p.shift_id=s.id
 where s.branch_id=$1 and (s.start_at at time zone b.timezone)::date in ($2::date,nullif($3,'')::date) and s.status in ('planned','active') order by s.id`, c.Branch, c.Day, c.NewDay)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	list := []models.Route{}
	for rows.Next() {
		var s models.Route
		var skills, cap, jobs, warehouse []byte
		if e = rows.Scan(&warehouse, &s.FinishOnSite, &s.Name, &s.State, &s.ID, &s.Engineer, &s.Version, &s.Depot.Latitude, &s.Depot.Longitude, &s.Ready, &s.End, &s.Available, &skills, &cap, &jobs); e != nil {
			return nil, e
		}
		for _, v := range []struct {
			data   []byte
			target any
		}{{warehouse, &s.Warehouse}, {skills, &s.Skills}, {cap, &s.Capacity}, {jobs, &s.Jobs}} {
			if e = json.Unmarshal(v.data, v.target); e != nil {
				return nil, e
			}
		}
		list = append(list, s)
	}
	return list, rows.Err()
}
func (r Resources) Apply(ctx context.Context, c models.Change, old, next []models.Route, asof time.Time) error {
	tx, e := r.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = audit(ctx, tx); e != nil {
		return e
	}
	// No network calls or solver execution inside the critical section.
	if _, e = tx.ExecContext(ctx, "lock table courier_shifts in exclusive mode"); e != nil {
		return e
	}
	if e = lockStock(ctx, tx, c.Branch); e != nil {
		return e
	}
	current, e := schedule(ctx, tx, c)
	if e != nil {
		return e
	}
	if !reflect.DeepEqual(old, current) {
		return models.Conflict
	}
	for _, s := range current {
		for _, j := range s.Jobs {
			if j.Start.After(asof) && !j.Start.After(time.Now()) {
				return models.Conflict
			}
		}
	}
	exec := func(q string, args ...any) {
		if e == nil {
			_, e = tx.ExecContext(ctx, q, args...)
		}
	}
	if c.Action == "cancel" {
		exec("delete from plan_items where order_id=$1", c.Order)
		exec("insert into order_status_history(order_id,old_status,new_status,changed_by,changed_at) select id,status,'cancelled',nullif($2,'')::uuid,now() from orders where id=$1", c.Order, c.Actor)
		exec("update orders set status='cancelled',updated_at=now() where id=$1", c.Order)
	}
	for i := range next {
		s := &next[i]
		if reflect.DeepEqual(s.Jobs, old[i].Jobs) && reflect.DeepEqual(s.Available, old[i].Available) {
			continue
		}
		exec("update courier_shifts set available_after=$2 where id=$1", s.ID, s.Available)
		exec("insert into courier_plans values(gen_random_uuid(),$1,1,now(),now()) on conflict(shift_id) do update set version=courier_plans.version+1,updated_at=now()", s.ID)
		s.Version++
		stock := map[string]int{}
		for pos, j := range s.Jobs {
			if os.Getenv("GRAPH") == "tyumen" && (j.Previous != s.ID || j.ID == c.Order && (c.Action == "assign" || c.Action == "move")) {
				var valid bool
				if err := tx.QueryRowContext(ctx, "select tyumen_zone(latitude,longitude)=$2::uuid from order_addresses where order_id=$1", j.ID, c.Branch).Scan(&valid); err != nil {
					return err
				}
				if !valid {
					return models.Conflict
				}
			}
			if c.Action == "move" && j.ID == c.Order {
				if !j.Start.After(time.Now()) {
					return models.Conflict
				}
				exec("update orders set time_window_start=$2,time_window_end=$3,updated_at=now() where id=$1", j.ID, j.Start, j.End)
				exec("update plan_items set planned_start_at=$2,planned_end_at=$3,assignment_id=gen_random_uuid() where order_id=$1", j.ID, j.Start, j.End)
			}
			if j.Manual {
				exec("update orders set corrected=true where id=$1", j.ID)
			}
			exec("update plan_items set plan_id=(select id from courier_plans where shift_id=$1),sequence=$2,travel_seconds=$3,forecast_end=$4,manual=$6,assignment_id=case when $7 then gen_random_uuid() else assignment_id end where order_id=$5", s.ID, pos+1, j.Travel, j.Forecast, j.ID, j.Manual, j.Previous != s.ID)
			if j.Status == "completed" {
				continue
			}
			for k, n := range j.Consume {
				stock[k] += n
			}
			for k, n := range j.Tools {
				stock[k] = max(stock[k], n)
			}
		}
		for k := range s.Capacity {
			exec("update shift_equipment set reserved_quantity=$3 where shift_id=$1 and equipment_id=$2", s.ID, k, stock[k])
		}
	}
	if e != nil {
		return e
	}
	var short bool
	if e = tx.QueryRowContext(ctx, `select exists(select from equipment k left join inventory i on i.equipment_id=k.id and i.branch_id=$1 where reserved_stock($1,k.id)>coalesce(i.quantity,0))`, c.Branch).Scan(&short); e != nil {
		return e
	}
	if short {
		return models.Conflict
	}
	return tx.Commit()
}
