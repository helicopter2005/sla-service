package platform

import (
	"database/sql"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"os"
)

func Open(name string) *sql.DB {
	db, err := sql.Open("pgx", fmt.Sprintf("postgres://%s:%s@db/%s_db?sslmode=disable", name, os.Getenv("DB_PASSWORD"), name))
	if err != nil {
		log.Fatal("database configuration")
	}
	var version string
	if db.QueryRow("select coalesce(obj_description('public'::regnamespace,'pg_namespace'),'')").Scan(&version) != nil {
		log.Fatal("database unavailable")
	}
	if version != "sla:001" {
		data, e := os.ReadFile("/sql/001.sql")
		if e != nil {
			log.Fatal(e)
		}
		if _, e = db.Exec(string(data)); e != nil {
			log.Fatal(e)
		}
	}
	return db
}
