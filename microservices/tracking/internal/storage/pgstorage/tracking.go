package pgstorage

import (
	"context"
	"database/sql"
	"errors"
	"sla/internal/trip"
	"sla/microservices/tracking/internal/models"
	"time"
)

type Store struct{ DB *sql.DB }

func (s Store) Save(ctx context.Context, engineer, hash string, g models.GPS) (bool, error) {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return false, e
	}
	defer tx.Rollback()
	r, e := tx.ExecContext(ctx, "insert into processed_events(event_id,processed_at,fingerprint) values($1,now(),$2) on conflict do nothing", g.EventID, hash)
	if e != nil {
		return false, e
	}
	if n, _ := r.RowsAffected(); n == 0 {
		var same bool
		if e = tx.QueryRowContext(ctx, "select coalesce(fingerprint=$2,false) from processed_events where event_id=$1", g.EventID, hash).Scan(&same); e != nil {
			return false, e
		}
		if !same {
			return false, models.Conflict
		}
		return true, nil
	}
	args := []any{engineer, g.Shift, g.Latitude, g.Longitude, g.Accuracy, g.RecordedAt}
	_, e = tx.ExecContext(ctx, `insert into courier_location_history(courier_id,shift_id,latitude,longitude,accuracy_meters,recorded_at,received_at) values($1,$2,$3,$4,$5,$6,clock_timestamp())`, args...)
	if e != nil {
		return false, e
	}
	_, e = tx.ExecContext(ctx, `insert into courier_locations values($1,$2,$3,$4,$5,$6,clock_timestamp()) on conflict(courier_id) do update set
 shift_id=excluded.shift_id,latitude=excluded.latitude,longitude=excluded.longitude,accuracy_meters=excluded.accuracy_meters,
 recorded_at=excluded.recorded_at,received_at=excluded.received_at where courier_locations.recorded_at<excluded.recorded_at`, args...)
	if e != nil {
		return false, e
	}
	return false, tx.Commit()
}
func (s Store) Replace(ctx context.Context, order, assignment, hash string, end time.Time) error {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "select pg_advisory_xact_lock(hashtextextended($1,3))", order); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "update tracking_access_tokens set revoked_at=now() where order_id=$1 and revoked_at is null", order); e != nil {
		return e
	}
	if hash != "" {
		if _, e = tx.ExecContext(ctx, "insert into tracking_access_tokens values(gen_random_uuid(),$1,$2,now(),least($3,now()+interval '6 days'),null,$4)", order, hash, end, assignment); e != nil {
			return e
		}
	}
	return tx.Commit()
}
func (s Store) Grant(ctx context.Context, hash string) (models.Grant, error) {
	var g models.Grant
	e := s.DB.QueryRowContext(ctx, "select order_id,assignment_id from tracking_access_tokens where token_hash=$1 and revoked_at is null and expires_at>clock_timestamp() and assignment_id is not null", hash).Scan(&g.Order, &g.Assignment)
	if errors.Is(e, sql.ErrNoRows) {
		return g, models.Closed
	}
	return g, e
}
func (s Store) Close(ctx context.Context, g models.Grant) {
	s.DB.ExecContext(ctx, "update tracking_sessions set ended_at=now() where assignment_id=$1 and ended_at is null", g.Assignment)
	s.DB.ExecContext(ctx, "update tracking_access_tokens set revoked_at=now() where assignment_id=$1 and revoked_at is null", g.Assignment)
}
func (s Store) Current(ctx context.Context, g models.Grant, t trip.State) (*models.Position, error) {
	_, e := s.DB.ExecContext(ctx, `insert into tracking_sessions values(gen_random_uuid(),$1,$2,$3,$4,null,$5) on conflict(assignment_id) do nothing`, g.Order, t.Engineer, t.Shift, t.Start, g.Assignment)
	if e != nil {
		return nil, e
	}
	var p models.Position
	e = s.DB.QueryRowContext(ctx, `select l.latitude,l.longitude,l.recorded_at from tracking_sessions s
 join courier_location_history l on l.courier_id=s.courier_id and l.shift_id=s.shift_id
 where s.assignment_id=$1 and s.order_id=$2 and s.courier_id=$3 and s.shift_id=$4 and s.started_at=$5 and s.ended_at is null
 and l.recorded_at>=s.started_at and l.recorded_at>clock_timestamp()-interval '2 minutes'
 order by l.recorded_at desc,l.id desc limit 1`, g.Assignment, g.Order, t.Engineer, t.Shift, t.Start).Scan(&p.Latitude, &p.Longitude, &p.RecordedAt)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, nil
	}
	return &p, e
}
