package pgstorage

import (
	"context"
	"encoding/json"
	"fmt"
	"sla/microservices/dispatch/internal/models"
)

// Only identifiers from this map enter SQL. Client values are bound separately.
var editable = map[string]map[string]string{
	"branch":    {"name": "name", "address": "address", "latitude": "latitude", "longitude": "longitude", "active": "is_active"},
	"service":   {"name": "name", "minutes": "duration_minutes", "active": "is_active", "description": "description"},
	"engineer":  {"name": "full_name", "phone": "phone", "branch": "branch_id", "employee": "employee_id", "active": "is_active"},
	"skill":     {"name": "name", "description": "description"},
	"equipment": {"name": "name", "description": "description", "consumable": "is_consumable"},
	"shift":     {"finishOnSite": "finish_on_site", "minutes": "preparation_minutes", "start": "start_at", "end": "end_at"},
}

func (r Resources) Edit(ctx context.Context, in models.Edit) error {
	table := map[string]string{"branch": "branches", "service": "services", "engineer": "couriers", "skill": "skills", "equipment": "equipment", "shift": "courier_shifts"}[in.Kind]
	if table == "" || len(in.Changes) == 0 {
		return models.Invalid
	}
	tx, e := r.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = audit(ctx, tx); e != nil {
		return e
	}
	// Serialize structural edits with booking, shift starts and reallocation.
	if _, e = tx.ExecContext(ctx, "lock table courier_shifts in exclusive mode"); e != nil {
		return e
	}
	var structural bool
	var skills []string
	var stock map[string]int
	if v, ok := in.Changes["skills"]; ok {
		if (in.Kind != "service" && in.Kind != "engineer") || json.Unmarshal(v, &skills) != nil || skills == nil {
			return models.Invalid
		}
		structural = true
	}
	if v, ok := in.Changes["equipment"]; ok {
		if (in.Kind != "service" && in.Kind != "shift") || json.Unmarshal(v, &stock) != nil || stock == nil {
			return models.Invalid
		}
		structural = in.Kind != "shift"
	}
	for field, value := range in.Changes {
		if field == "skills" || field == "equipment" {
			continue
		}
		_, ok := editable[in.Kind][field]
		if !ok {
			return models.Invalid
		}
		var v any
		if json.Unmarshal(value, &v) != nil {
			return models.Invalid
		}
		switch field {
		case "active", "consumable", "finishOnSite":
			if _, ok := v.(bool); !ok {
				return models.Invalid
			}
		case "latitude", "longitude", "minutes":
			n, ok := v.(float64)
			if !ok || field == "latitude" && (n < -90 || n > 90) || field == "longitude" && (n < -180 || n > 180) || field == "minutes" && (n < 0 || n > 1440 || float64(int(n)) != n) {
				return models.Invalid
			}
		default:
			if _, ok := v.(string); !ok {
				return models.Invalid
			}
		}
		if field != "name" && field != "phone" && field != "description" {
			structural = true
		}
	}
	if in.Kind == "engineer" && in.Changes["employee"] != nil {
		var busy bool
		if err := tx.QueryRowContext(ctx, "select exists(select from courier_shifts where courier_id=$1 and status='active')", in.ID).Scan(&busy); err != nil {
			return err
		}
		if busy {
			return models.Conflict
		}
	}
	if in.Kind == "engineer" && in.Changes["branch"] != nil {
		var branch string
		if json.Unmarshal(in.Changes["branch"], &branch) != nil {
			return models.Invalid
		}
		var allowed, busy bool
		if err := tx.QueryRowContext(ctx, `
      select exists(select from branches where id=$2 and is_active),
       exists(select from courier_shifts s join couriers c on c.id=s.courier_id
              where c.id=$1 and c.branch_id<>$2 and
               (s.status='active' or (s.status='planned' and s.end_at>now())))
    `, in.ID, branch).Scan(&allowed, &busy); err != nil {
			return err
		}
		if !allowed {
			return models.Invalid
		}
		if busy {
			return models.Conflict
		}
	}
	if structural {
		var blocked bool
		e = tx.QueryRowContext(ctx, `select exists(select from plan_items i join courier_plans p on p.id=i.plan_id join courier_shifts s on s.id=p.shift_id join orders o on o.id=i.order_id
 where s.status in ('planned','active') and case $1::text
 when 'branch' then s.branch_id=$2 when 'service' then o.service_id=$2 when 'engineer' then s.courier_id=$2 when 'shift' then s.id=$2
 when 'equipment' then exists(select from service_equipment se where se.service_id=o.service_id and se.equipment_id=$2) else false end)`, in.Kind, in.ID).Scan(&blocked)
		if e != nil {
			return e
		}
		if blocked {
			return models.Conflict
		}
	}
	args := []any{in.ID}
	q := "update " + table + " set "
	for field, value := range in.Changes {
		if field == "skills" || field == "equipment" {
			continue
		}
		if len(args) > 1 {
			q += ","
		}
		args = append(args, string(value))
		col := editable[in.Kind][field]
		q += fmt.Sprintf("%s=(json_populate_record(null::%s,json_build_object('%s',$%d::json))).%s", col, table, col, len(args), col)
	}
	if len(args) == 1 {
		q += "id=id"
	}
	q += " where id=$1"
	if in.Kind == "shift" {
		q += " and status='planned'"
	}
	result, e := tx.ExecContext(ctx, q, args...)
	if e != nil {
		return models.Invalid
	}
	n, e := result.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return models.Conflict
	}
	if in.Kind == "shift" {
		var overlap bool
		e = tx.QueryRowContext(ctx, "select exists(select from courier_shifts a join courier_shifts b on a.courier_id=b.courier_id and a.id<>b.id and b.status in ('planned','active') and a.start_at<b.end_at and a.end_at>b.start_at where a.id=$1)", in.ID).Scan(&overlap)
		if e != nil {
			return e
		}
		if overlap {
			return models.Conflict
		}
	}
	if skills != nil {
		del, add := "delete from courier_skills where courier_id=$1", "insert into courier_skills values($1,$2)"
		if in.Kind == "service" {
			del, add = "delete from service_required_skills where service_id=$1", "insert into service_required_skills values($1,$2)"
		}
		if _, e = tx.ExecContext(ctx, del, in.ID); e != nil {
			return e
		}
		for _, id := range skills {
			if _, e = tx.ExecContext(ctx, add, in.ID, id); e != nil {
				return models.Invalid
			}
		}
	}
	if stock != nil {
		del, add := "delete from service_equipment where service_id=$1", "insert into service_equipment values($1,$2,$3)"
		if in.Kind == "shift" {
			var mismatch bool
			if e = tx.QueryRowContext(ctx, `select exists(select from shift_equipment where shift_id=$1
            and reserved_quantity>coalesce(($2::jsonb->>equipment_id::text)::int,0))`, in.ID, string(in.Changes["equipment"])).Scan(&mismatch); e != nil {
				return e
			}
			if mismatch {
				return models.Conflict
			}
			if _, e = tx.ExecContext(ctx, `delete from shift_equipment where shift_id=$1 and not ($2::jsonb ? equipment_id::text)`, in.ID, string(in.Changes["equipment"])); e != nil {
				return e
			}
			del = ""
			add = "insert into shift_equipment values($1,$2,0,0,0,0,$3) on conflict(shift_id,equipment_id) do update set planned_quantity=excluded.planned_quantity"
		}
		if del != "" {
			if _, e = tx.ExecContext(ctx, del, in.ID); e != nil {
				return e
			}
		}
		for id, n := range stock {
			if n < 1 || n > 2147483647 {
				return models.Invalid
			}
			if _, e = tx.ExecContext(ctx, add, in.ID, id, n); e != nil {
				return models.Invalid
			}
		}
	}
	return tx.Commit()
}
