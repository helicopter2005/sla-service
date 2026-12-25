package bootstrap

import (
	"sla/internal/platform"
	"sla/microservices/dispatch/config"
	"sla/microservices/dispatch/internal/services/dispatch"
	"sla/microservices/dispatch/internal/storage/pgstorage"
	"sla/microservices/dispatch/internal/transport/httpapi"
)

func Run(cfg config.Config) {
	db := platform.Open("dispatch")
	defer db.Close()
	mux := platform.Mux(db)
	svc := dispatch.Service{Mock: cfg.Mock, Resources: pgstorage.Resources{DB: db}}
	httpapi.Register(mux, svc)
	platform.Serve(mux)
}
