package api

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"os"
	"time"
)

type Identity struct {
	ID   string
	Role string
}

var client = &http.Client{Timeout: 4 * time.Second}

func local() bool { return os.Getenv("APP_ENV") == "development" || os.Getenv("APP_ENV") == "test" }
func Run(name string) {
	provider := os.Getenv("AUTH_PROVIDER")
	mock := os.Getenv("MOCK") == "true"
	if provider != "freeipa" && provider != "local" || !local() && (provider == "local" || mock) {
		log.Fatal("unsafe profile")
	}
	db, err := sql.Open("pgx", fmt.Sprintf("postgres://%s:%s@db/%s_db?sslmode=disable", name, os.Getenv("DB_PASSWORD"), name))
	if err != nil {
		log.Fatal("database configuration")
	}
	var version string
	if db.QueryRow("select coalesce(obj_description('public'::regnamespace,'pg_namespace'),'')").Scan(&version) != nil {
		log.Fatal("database unavailable")
	}
	if name != "auth" || provider == "local" {
		if version != "sla:001" {
			data, e := os.ReadFile("/sql/001.sql")
			if e != nil {
				log.Fatal(e)
			}
			if _, e = db.Exec(string(data)); e != nil {
				log.Fatal(e)
			}
		}
	} else if version == "sla:001" {
		log.Fatal("use a clean FreeIPA database")
	}
	if len(os.Args) > 1 {
		if name != "auth" || provider != "local" || os.Args[1] != "seed" || len(os.Getenv("TEST_PASSWORD")) < 16 {
			log.Fatal("seed denied")
		}
		for i, role := range []string{"admin", "dispatcher", "engineer"} {
			hash, e := bcrypt.GenerateFromPassword([]byte(os.Getenv("TEST_PASSWORD")), 12)
			if e != nil {
				log.Fatal("hash")
			}
			_, e = db.Exec("insert into users values ($1,$2,$3,$2,true) on conflict(login) do update set password_hash=excluded.password_hash", fmt.Sprintf("00000000-0000-4000-8000-%012d", i+1), role, string(hash))
			if e != nil {
				log.Fatal(e)
			}
		}
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		if db.PingContext(r.Context()) != nil {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, "ready")
	})
	register := func(path, role, fixture string) {
		mux.HandleFunc("POST /v1/"+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fail := func(code int) {
				w.WriteHeader(code)
				json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(code)})
			}
			if path == "login" {
				if provider != "local" {
					fail(503)
					return
				}
				login, pwd, ok := r.BasicAuth()
				var id Identity
				var hash string
				if !ok || db.QueryRowContext(r.Context(), "select id,role,password_hash from users where login=$1 and is_active", login).Scan(&id.ID, &id.Role, &hash) != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd)) != nil {
					fail(401)
					return
				}
				json.NewEncoder(w).Encode(id)
				return
			}
			if role != "" {
				req, _ := http.NewRequestWithContext(r.Context(), "POST", "http://auth:8080/v1/login", nil)
				req.Header.Set("Authorization", r.Header.Get("Authorization"))
				resp, e := client.Do(req)
				if e != nil {
					fail(503)
					return
				}
				defer resp.Body.Close()
				var id Identity
				if resp.StatusCode != 200 {
					fail(resp.StatusCode)
					return
				}
				if json.NewDecoder(resp.Body).Decode(&id) != nil || id.Role != role {
					fail(403)
					return
				}
			}
			if path == "route" || path == "matrix" {
				route(w, r, path, mock, fail)
				return
			}
			if !mock || path == "position" {
				fail(503)
				return
			}
			w.Header().Set("X-Mock", "true")
			fmt.Fprint(w, fixture)
		})
	}
	switch name {
	case "dispatch":
		register("windows", "", `{"windows":["2027-01-11T09:00:00+05:00"]}`)
		register("book", "", `{"status":"simulation","order":"demo"}`)
		register("plan", "engineer", `{"version":1,"orders":["demo"]}`)
		register("status", "engineer", `{"accepted":true}`)
		register("glpi", "admin", `{"state":"simulation"}`)
	case "auth":
		register("login", "", "")
	case "tracking":
		register("gps", "engineer", `{"accepted":true}`)
		register("position", "", "")
	case "geo":
		register("route", "", "")
		register("matrix", "", "")
		register("geocode", "", `{"latitude":57.1522,"longitude":65.5272}`)
	}
	srv := http.Server{Addr: ":8080", ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 6 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", rand.Text())
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		r.Body = http.MaxBytesReader(w, r.Body, 65536)
		mux.ServeHTTP(w, r.WithContext(ctx))
	})}
	log.Fatal(srv.ListenAndServe())
}
