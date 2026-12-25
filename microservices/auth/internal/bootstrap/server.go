package bootstrap

import (
	"log"
	"os"
	"sla/internal/platform"
	"sla/microservices/auth/config"
	"sla/microservices/auth/internal/services/auth"
	"sla/microservices/auth/internal/storage/pgstorage"
	"sla/microservices/auth/internal/transport/httpapi"
)

func Run(cfg config.Config) {
	db := platform.Open("auth")
	defer db.Close()
	mux := platform.Mux(db)
	svc := auth.Service{Users: pgstorage.Users{DB: db}}
	if len(os.Args) > 1 {
		if os.Args[1] != "seed" || len(os.Getenv("TEST_PASSWORD")) < 16 {
			log.Fatal("seed denied")
		}
		if err := svc.Seed(os.Getenv("TEST_PASSWORD")); err != nil {
			log.Fatal(err)
		}
		return
	}
	httpapi.Register(mux, svc)
	platform.Serve(mux)
}
