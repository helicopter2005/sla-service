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
	"engineer":  {"name": "full_name", "phone": "phone", "active": "is_active"},
	"skill":     {"name": "name", "description": "description"},
	"equipment": {"name": "name", "description": "description", "consumable": "is_consumable"},
	"shift":     {"minutes": "preparation_minutes", "start": "start_at", "end": "end_at"},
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
	// Serialize structural edits with booking, shift starts and reallocation.
	if _, e = tx.ExecContext(ctx, "lock table courier_shifts in exclusive mode"); e != nil {
		return e
	}
	var structural bool
	for field, value := range in.Changes {
		_, ok := editable[in.Kind][field]
		if !ok {
			return models.Invalid
		}
		var v any
		if json.Unmarshal(value, &v) != nil {
			return models.Invalid
		}
		switch field {
		case "active", "consumable":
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
		if len(args) > 1 {
			q += ","
		}
		args = append(args, string(value))
		col := editable[in.Kind][field]
		q += fmt.Sprintf("%s=(json_populate_record(null::%s,json_build_object('%s',$%d::json))).%s", col, table, col, len(args), col)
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
		e = tx.QueryRowContext(ctx, "select exists(select from courier_shifts a join courier_shifts b on a.courier_id=b.courier_id and a.id<>b.id and a.start_at<b.end_at and a.end_at>b.start_at where a.id=$1)", in.ID).Scan(&overlap)
		if e != nil {
			return e
		}
		if overlap {
			return models.Conflict
		}
	}
	return tx.Commit()
}
