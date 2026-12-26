package pgstorage

import (
	"context"
	"database/sql"
	"errors"
	"sla/microservices/dispatch/internal/models"
)

type Resources struct{ DB *sql.DB }

func (r Resources) Issue(ctx context.Context, in models.Issue) error {
	tx, e := r.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = audit(ctx, tx); e != nil {
		return e
	}
	var id string
	e = tx.QueryRowContext(ctx, `select s.id from courier_shifts s
 join couriers c on c.id=s.courier_id and c.branch_id=s.branch_id
 join branches b on b.id=s.branch_id
 where s.id=$1 and s.status='planned' and s.actual_start_at is null
 and c.is_active and b.is_active and now()>=s.start_at and now()<s.end_at
 for update of s`, in.Shift).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		return models.Conflict
	}
	if e != nil {
		return e
	}
	rows, e := tx.QueryContext(ctx, `select equipment_id,planned_quantity,issued_quantity,used_quantity,returned_quantity,reserved_quantity
 from shift_equipment where shift_id=$1 order by equipment_id for update`, id)
	if e != nil {
		return e
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var item models.Stock
		if e = rows.Scan(&item.ID, &item.Planned, &item.Issued, &item.Used, &item.Returned, &item.Reserved); e != nil {
			return e
		}
		quantity, ok := in.Quantities[item.ID]
		if !ok || !item.CanIssue(quantity) {
			return models.Conflict
		}
		count++
	}
	if e = rows.Err(); e != nil {
		return e
	}
	if count != len(in.Quantities) {
		return models.Conflict
	}
	for key, quantity := range in.Quantities {
		var branch string
		e = tx.QueryRowContext(ctx, "select s.branch_id from courier_shifts s join inventory i on i.branch_id=s.branch_id and i.equipment_id=$2 where s.id=$1", id, key).Scan(&branch)
		if e == nil {
			if e = moveStock(ctx, tx, branch, key, id, -quantity, "Выдача"); e != nil {
				return e
			}
		} else if !errors.Is(e, sql.ErrNoRows) {
			return e
		}
		if _, e = tx.ExecContext(ctx, "update shift_equipment set issued_quantity=$3 where shift_id=$1 and equipment_id=$2", id, key, quantity); e != nil {
			return e
		}
	}
	if _, e = tx.ExecContext(ctx, "update courier_shifts set status='active',actual_start_at=now() where id=$1", id); e != nil {
		return e
	}
	return tx.Commit()
}

// Candidates only prefilters. Travel and insertion are checked by the planner.
func (r Resources) Candidates(ctx context.Context, in models.Search) ([]models.Candidate, error) {
	rows, e := r.DB.QueryContext(ctx, `
 select s.id,c.id,coalesce(p.version,0),v.duration_minutes,s.status='active',
 req.quantity,eq.is_consumable,st.planned_quantity,st.issued_quantity,st.used_quantity,st.returned_quantity,st.reserved_quantity
 from courier_shifts s
 join branches b on b.id=s.branch_id and b.is_active
 join couriers c on c.id=s.courier_id and c.branch_id=b.id and c.is_active
 join services v on v.id=$2 and v.is_active
 left join courier_plans p on p.shift_id=s.id
 left join service_equipment req on req.service_id=v.id
 left join equipment eq on eq.id=req.equipment_id
 left join shift_equipment st on st.equipment_id=eq.id and st.shift_id=s.id
 where b.id=$1 and s.status in ('planned','active') and $3::timestamptz>=now()
 and (s.available_after is null or s.available_after<=$3) and $3>=coalesce(s.actual_start_at,s.start_at)+s.preparation_minutes*interval '1 minute'
 and $3+v.duration_minutes*interval '1 minute'<=s.end_at
 and not exists(select 1 from service_required_skills k where k.service_id=v.id and not exists(
 select 1 from courier_skills cs where cs.courier_id=c.id and cs.skill_id=k.skill_id))
 and not exists(select 1 from plan_items i where i.plan_id=p.id and coalesce(i.forecast_end,i.planned_end_at)>$3
 and i.planned_start_at<$3+v.duration_minutes*interval '1 minute')
 order by s.id`, in.Branch, in.Service, in.At)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	result := []models.Candidate{}
	var current models.Candidate
	valid := false
	for rows.Next() {
		var c models.Candidate
		var active bool
		var need, issued, used, returned, reserved *int
		var consumable *bool
		var stock models.Stock
		if e = rows.Scan(&c.Shift, &c.Engineer, &c.Version, &c.Minutes, &active, &need, &consumable, &stock.Planned, &issued, &used, &returned, &reserved); e != nil {
			return nil, e
		}
		if current.Shift != c.Shift {
			if valid {
				result = append(result, current)
			}
			current = c
			valid = true
		}
		if need == nil {
			continue
		}
		if issued == nil {
			valid = false
			continue
		}
		stock.Consumable = *consumable
		stock.Issued = *issued
		stock.Used = *used
		stock.Returned = *returned
		stock.Reserved = *reserved
		if stock.Available(active) < *need {
			valid = false
		}
	}
	if valid {
		result = append(result, current)
	}
	return result, rows.Err()
}
