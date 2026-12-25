package pgstorage

import (
	"context"
	"database/sql"
	"sla/microservices/auth/internal/models"
)

type Users struct{ DB *sql.DB }

func (u Users) Active(ctx context.Context, login string) (models.User, error) {
	var v models.User
	err := u.DB.QueryRowContext(ctx, "select id,role,password_hash from users where login=$1 and is_active", login).Scan(&v.ID, &v.Role, &v.Hash)
	return v, err
}
func (u Users) Save(id, role, hash string) error {
	_, err := u.DB.Exec("insert into users values ($1,$2,$3,$2,true) on conflict(login) do update set password_hash=excluded.password_hash", id, role, hash)
	return err
}
