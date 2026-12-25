package bootstrap

import (
	"sla/internal/platform"
	"sla/microservices/geo/config"
	"sla/microservices/geo/internal/services/geo"
	"sla/microservices/geo/internal/transport/httpapi"
)

func Run(cfg config.Config) {
	db := platform.Open("geo")
	defer db.Close()
	mux := platform.Mux(db)
	svc := geo.Service{Mock: cfg.Mock}
	httpapi.Register(mux, svc)
	platform.Serve(mux)
}
