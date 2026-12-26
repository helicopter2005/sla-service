package pgstorage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"sla/microservices/dispatch/internal/models"
	"time"
)

type reader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (r Resources) Shifts(ctx context.Context, q models.Query) ([]models.Shift, error) {
	return shifts(ctx, r.DB, q, "")
}
func shifts(ctx context.Context, db reader, q models.Query, id string) ([]models.Shift, error) {
	rows, e := db.QueryContext(ctx, `
 select s.finish_on_site,s.id,b.timezone,coalesce(s.actual_start_at,s.start_at)+s.preparation_minutes*interval '1 minute',
 s.end_at,v.duration_minutes,coalesce(p.version,0),b.latitude,b.longitude,
 coalesce((select json_agg(json_build_object('Start',i.planned_start_at,'End',coalesce(i.forecast_end,i.planned_end_at),
 'Latitude',a.latitude,'Longitude',a.longitude) order by i.sequence)
 from plan_items i join order_addresses a on a.order_id=i.order_id where i.plan_id=p.id),'[]')
 from courier_shifts s join branches b on b.id=s.branch_id and b.is_active
 join couriers c on c.id=s.courier_id and c.branch_id=b.id and c.is_active
 join services v on v.id=$2 and v.is_active
 left join courier_plans p on p.shift_id=s.id
 where b.id=$1 and ($4='' or s.id::text=$4) and s.status in ('planned','active')
 and (s.available_after is null or s.available_after<=now()) and s.end_at>now() and s.start_at<(((now() at time zone b.timezone)::date+$3::int)::timestamp at time zone b.timezone)
 and not exists(select from service_required_skills k where k.service_id=v.id and not exists(
 select from courier_skills cs where cs.courier_id=c.id and cs.skill_id=k.skill_id))
 and not exists(select from service_equipment req join equipment eq on eq.id=req.equipment_id
 left join shift_equipment st on st.equipment_id=req.equipment_id and st.shift_id=s.id
 where req.service_id=v.id and coalesce(case when s.status='active' then st.issued_quantity-st.used_quantity-st.returned_quantity
 else kit_limit(b.id,req.equipment_id,s.id,coalesce(st.planned_quantity,0)) end,0)<case when eq.is_consumable then req.quantity::bigint+coalesce(st.reserved_quantity,0)
 else greatest(req.quantity,st.reserved_quantity) end)
 order by s.id`, q.Branch, q.Service, q.Days, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var result []models.Shift
	for rows.Next() {
		var s models.Shift
		var data []byte
		if e = rows.Scan(&s.FinishOnSite, &s.ID, &s.Zone, &s.Ready, &s.End, &s.Minutes, &s.Version, &s.Depot.Latitude, &s.Depot.Longitude, &data); e != nil {
			return nil, e
		}
		if e = json.Unmarshal(data, &s.Visits); e != nil {
			return nil, e
		}
		result = append(result, s)
	}
	return result, rows.Err()
}
func receipt(ctx context.Context, db reader, key, hash string) (*models.Receipt, error) {
	var out models.Receipt
	var saved string
	e := db.QueryRowContext(ctx, "select id,time_window_start,request_hash,status,access_code from orders where booking_key=$1", key).Scan(&out.Order, &out.Window, &saved, &out.Status, &out.Code)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if saved != hash {
		return nil, models.Reused
	}

	out.Window = out.Window.UTC()
	return &out, nil
}
func (r Resources) Receipt(ctx context.Context, key, hash string) (*models.Receipt, error) {
	return receipt(ctx, r.DB, key, hash)
}
func (r Resources) Commit(ctx context.Context, b models.Booking, hash string, c models.Choice) (*models.Receipt, error) {
	tx, e := r.DB.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "select pg_advisory_xact_lock(hashtextextended($1,0))", b.Key); e != nil {
		return nil, e
	}
	if saved, e := receipt(ctx, tx, b.Key, hash); saved != nil || e != nil {
		return saved, e
	}
	s := c.Shift
	if _, e = tx.ExecContext(ctx, "select id from courier_shifts where id=$1 for update", s.ID); e != nil {
		return nil, e
	}
	if e = lockStock(ctx, tx, b.Branch); e != nil {
		return nil, e
	}
	fresh, e := shifts(ctx, tx, b.Query, s.ID)
	if e != nil {
		return nil, e
	}
	if len(fresh) != 1 || !reflect.DeepEqual(fresh[0], s) || !c.Start.After(time.Now()) {
		return nil, models.Conflict
	}
	end := c.Start.Add(time.Duration(s.Minutes) * time.Minute)
	var order, plan, code string
	details, _ := json.Marshal(b.Details)
	e = tx.QueryRowContext(ctx, `insert into orders(id,service_id,client_name,client_phone,time_window_start,time_window_end,duration_minutes,status,created_at,updated_at,booking_key,request_hash,details)
 values(gen_random_uuid(),$1,$2,$3,$4,$5,$6,'confirmed',now(),now(),$7,$8,$9) returning id,access_code`, b.Service, b.Name, b.Contact, c.Start, end, s.Minutes, b.Key, hash, details).Scan(&order, &code)
	if e != nil {
		return nil, e
	}
	e = tx.QueryRowContext(ctx, `insert into courier_plans values(gen_random_uuid(),$1,1,now(),now())
 on conflict(shift_id) do update set version=courier_plans.version+1,updated_at=now() returning id`, s.ID).Scan(&plan)
	if e != nil {
		return nil, e
	}
	exec := func(q string, args ...any) {
		if e == nil {
			_, e = tx.ExecContext(ctx, q, args...)
		}
	}
	exec("update orders set original_shift_id=$1 where id=$2", s.ID, order)
	exec("insert into order_addresses values($1,$2,null,null,null,$3,$4)", order, b.Address, c.Destination.Latitude, c.Destination.Longitude)
	exec("insert into order_status_history(order_id,new_status,changed_at) values($1,'confirmed',now())", order)
	exec("update plan_items set sequence=sequence+1,travel_seconds=case when sequence=$2 then $3 else travel_seconds end where plan_id=$1 and sequence>=$2", plan, c.Index+1, c.Next)
	exec("insert into plan_items values(gen_random_uuid(),$1,$2,$3,$4,$5,$6)", plan, order, c.Index+1, c.Start, end, c.Travel)
	exec(`update shift_equipment st set reserved_quantity=case when eq.is_consumable then st.reserved_quantity+req.quantity else greatest(st.reserved_quantity,req.quantity) end
 from service_equipment req join equipment eq on eq.id=req.equipment_id
 where st.shift_id=$1 and st.equipment_id=req.equipment_id and req.service_id=$2`, s.ID, b.Service)
	if e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return &models.Receipt{Code: code, Order: order, Window: c.Start.UTC(), Status: "confirmed"}, nil
}
