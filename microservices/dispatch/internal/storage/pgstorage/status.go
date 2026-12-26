package pgstorage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sla/microservices/dispatch/internal/models"
	"time"
)

func (r Resources) Plan(ctx context.Context, actor string) (json.RawMessage, error) {
	var out json.RawMessage
	e := r.DB.QueryRowContext(ctx, `select json_build_object('shifts',coalesce(json_agg(json_build_object(
 'shift',s.id,'status',s.status,'version',coalesce(p.version,0),'start',s.start_at,'end',s.end_at,
 'branch',b.name,'depot',json_build_array(b.longitude,b.latitude),
 'orders',coalesce((select json_agg(json_build_object('order',o.id,'status',o.status,'service',v.name,
 'details',o.details,'contact',o.client_phone,'name',o.client_name,'address',a.address,'point',json_build_array(a.longitude,a.latitude),'window',o.time_window_start,
 'end',o.time_window_end,'travelSeconds',i.travel_seconds,'sequence',i.sequence) order by i.sequence)
 from plan_items i join orders o on o.id=i.order_id join order_addresses a on a.order_id=o.id
 join services v on v.id=o.service_id where i.plan_id=p.id),'[]')) order by s.start_at),'[]'))
 from couriers c join courier_shifts s on s.courier_id=c.id join branches b on b.id=s.branch_id
 left join courier_plans p on p.shift_id=s.id where c.employee_id=$1 and c.is_active and s.status in ('planned','active') and s.end_at>=now()-interval '1 day'`, actor).Scan(&out)
	return out, e
}
func (r Resources) Transition(ctx context.Context, actor string, v models.Event) (bool, error) {
	tx, e := r.DB.BeginTx(ctx, nil)
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	if e = audit(ctx, tx); e != nil {
		return false, e
	}
	if _, e = tx.ExecContext(ctx, "select pg_advisory_xact_lock(hashtextextended($1,1))", v.EventID); e != nil {
		return false, e
	}
	var same bool
	e = tx.QueryRowContext(ctx, `select changed_by=$2 and order_id=$3 and new_status=$4 and changed_at=$5 and source_shift=$6 and source_version=$7
 from order_status_history where event_id=$1`, v.EventID, actor, v.Order, v.Status, v.RecordedAt, v.Shift, v.Version).Scan(&same)
	if e == nil {
		if same {
			return true, nil
		}
		return false, models.Conflict
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return false, e
	}
	var active bool
	e = tx.QueryRowContext(ctx, `select s.status='active' and $3::timestamptz between s.actual_start_at and least(s.end_at,clock_timestamp())
 from courier_shifts s join couriers c on c.id=s.courier_id where s.id=$1 and c.employee_id=$2 and c.is_active for update of s`, v.Shift, actor, v.RecordedAt).Scan(&active)
	if errors.Is(e, sql.ErrNoRows) {
		return false, models.Forbidden
	}
	if e != nil {
		return false, e
	}
	var previous string
	var version int
	var last time.Time
	var first bool
	e = tx.QueryRowContext(ctx, `select o.status,p.version,(select max(changed_at) from order_status_history where order_id=o.id),
 not exists(select from plan_items j join orders x on j.order_id=x.id where j.plan_id=p.id and j.sequence<i.sequence and x.status!='completed')
 from courier_plans p join plan_items i on p.id=i.plan_id join orders o on o.id=i.order_id
 where p.shift_id=$1 and o.id=$2 for update of o`, v.Shift, v.Order).Scan(&previous, &version, &last, &first)
	if errors.Is(e, sql.ErrNoRows) {
		return false, models.Conflict
	}
	if e != nil {
		return false, e
	}
	if !active || version != v.Version || !first || !v.Follows(previous) || v.RecordedAt.Before(last) {
		return false, models.Conflict
	}
	if _, e = tx.ExecContext(ctx, "update orders set status=$2,updated_at=now() where id=$1", v.Order, v.Status); e != nil {
		return false, e
	}
	_, e = tx.ExecContext(ctx, `insert into order_status_history(order_id,old_status,new_status,changed_by,changed_at,event_id,source_shift,source_version)
 values($1,$2,$3,$4,$5,$6,$7,$8)`, v.Order, previous, v.Status, actor, v.RecordedAt, v.EventID, v.Shift, v.Version)
	if e != nil {
		return false, e
	}
	if v.Status == "completed" {
		_, e = tx.ExecContext(ctx, `update shift_equipment st set
 used_quantity=used_quantity+case when eq.is_consumable then req.quantity else 0 end,
 reserved_quantity=case when eq.is_consumable then reserved_quantity-req.quantity else
 coalesce((select max(k.quantity) from plan_items i join courier_plans p on p.id=i.plan_id join orders o on o.id=i.order_id
 join service_equipment k on k.service_id=o.service_id where p.shift_id=$1 and k.equipment_id=st.equipment_id and o.status!='completed'),0) end
 from equipment eq join service_equipment req on eq.id=req.equipment_id join orders job on job.service_id=req.service_id
 where job.id=$2 and st.shift_id=$1 and st.equipment_id=eq.id`, v.Shift, v.Order)
		if e != nil {
			return false, e
		}
	}
	return false, tx.Commit()
}
