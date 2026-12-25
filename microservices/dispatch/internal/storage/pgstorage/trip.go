package pgstorage

import (
	"context"
	"database/sql"
	"errors"
	"sla/internal/trip"
	"sla/microservices/dispatch/internal/models"
)

func (r Resources) Trip(ctx context.Context, q trip.Query) (trip.State, error) {
	var s trip.State
	var e error
	if q.Order != "" {
		e = r.DB.QueryRowContext(ctx, `select i.assignment_id,s.id,c.id,o.status,
 (select max(changed_at) from order_status_history where order_id=o.id and new_status='en_route' and source_shift=s.id and changed_by=c.employee_id),
 s.end_at from orders o join plan_items i on i.order_id=o.id join courier_plans p on p.id=i.plan_id
 join courier_shifts s on s.id=p.shift_id join couriers c on c.id=s.courier_id
 where o.id=$1 and c.is_active and s.end_at>now() and s.actual_end_at is null
 and ((o.status='confirmed' and s.status in ('planned','active')) or
 (o.status='en_route' and s.status='active' and s.actual_start_at<=now()))`, q.Order).Scan(&s.Assignment, &s.Shift, &s.Engineer, &s.Status, &s.Start, &s.End)
	} else {
		e = r.DB.QueryRowContext(ctx, `select s.id,c.id,s.end_at from courier_shifts s join couriers c on c.id=s.courier_id
 where s.id=$1 and c.employee_id=$2 and c.is_active and s.status in ('active','closed')
 and $3::timestamptz>=s.actual_start_at and $3<=least(s.end_at,coalesce(s.actual_end_at,s.end_at),clock_timestamp())`, q.Shift, q.Employee, q.RecordedAt).Scan(&s.Shift, &s.Engineer, &s.End)
	}
	if errors.Is(e, sql.ErrNoRows) {
		return s, models.Forbidden
	}
	return s, e
}
