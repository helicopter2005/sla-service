package pgstorage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"sla/microservices/dispatch/internal/models"
)

func (r Resources) Nearest(ctx context.Context, p models.Point, service string) (string, error) {
	var id string
	if os.Getenv("GRAPH") == "tyumen" {
		e := r.DB.QueryRowContext(ctx, `select tyumen_zone($1,$2)`, p.Latitude, p.Longitude).Scan(&id)
		return id, e
	}
	e := r.DB.QueryRowContext(ctx, `select b.id from branches b
 join services v on v.id=$3 and v.is_active
 where b.is_active and exists(select from couriers c where c.branch_id=b.id and c.is_active
 and not exists(select from service_required_skills k where k.service_id=v.id and not exists(
 select from courier_skills ck where ck.courier_id=c.id and ck.skill_id=k.skill_id)))
 order by sin(radians(b.latitude-$1)/2)^2+
 cos(radians($1))*cos(radians(b.latitude))*sin(radians(b.longitude-$2)/2)^2,b.id limit 1`, p.Latitude, p.Longitude, service).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		return "", nil
	}
	return id, e
}

func (r Resources) ZoneSites(ctx context.Context) (json.RawMessage, error) {
	var sites json.RawMessage
	err := r.DB.QueryRowContext(ctx, `
 select coalesce(json_agg(json_build_object('id',s.id,'name',b.name,'latitude',s.latitude,'longitude',s.longitude) order by s.id),'[]')
 from tyumen_zone_sites() s join branches b on b.id=s.id
 `).Scan(&sites)
	return sites, err
}
