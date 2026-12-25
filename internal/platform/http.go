package platform

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
)

type Identity struct {
	ID   string
	Role string
}

type employeeKey struct{}

func Employee(ctx context.Context) Identity { id, _ := ctx.Value(employeeKey{}).(Identity); return id }

var client = &http.Client{Timeout: 4 * time.Second}

func Mux(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		if db.PingContext(r.Context()) != nil {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, "ready")
	})
	return mux
}
func Handle(mux *http.ServeMux, path, role string, h func(http.ResponseWriter, *http.Request, func(int))) {
	mux.HandleFunc("POST /v1/"+path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fail := func(code int) {
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(code)})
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
			if json.NewDecoder(resp.Body).Decode(&id) != nil || !slices.Contains(strings.Split(role, "|"), id.Role) {
				fail(403)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), employeeKey{}, id))
		}
		h(w, r, fail)
	})
}
func Serve(mux *http.ServeMux) {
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
