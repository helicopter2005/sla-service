package bootstrap

import (
	"log"
	"os"
	"sla/internal/platform"
	"sla/microservices/geo/config"
	"sla/microservices/geo/internal/services/geo"
	"sla/microservices/geo/internal/transport/httpapi"
)

func Run(cfg config.Config) {
	db := platform.Open("geo")
	defer db.Close()
	mux := platform.Mux(db)
	svc, err := geo.New(cfg.Mock, os.Getenv("GRAPH"))
	if err != nil {
		log.Fatal(err)
	}
	httpapi.Register(mux, svc)
	platform.Serve(mux)
}
