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
	steps := []string{"001"}
	if name == "dispatch" {
		steps = append(steps, "002", "003", "004", "005", "006", "007", "008", "009", "010", "011", "012")
	}
	if name == "tracking" {
		steps = append(steps, "002")
	}
	start := 0
	if version != "" && version != "standard public schema" {
		for i, v := range steps {
			if version == "sla:"+v {
				start = i + 1
			}
		}
		if start == 0 {
			log.Fatal("unknown schema version")
		}
	}
	for _, v := range steps[start:] {
		data, e := os.ReadFile("/sql/" + v + ".sql")
		if e != nil {
			log.Fatal(e)
		}
		if _, e = db.Exec(string(data)); e != nil {
			log.Fatal(e)
		}
	}
	return db
}
