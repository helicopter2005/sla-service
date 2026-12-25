package bootstrap

import (
	"sla/internal/platform"
	"sla/microservices/tracking/config"
	"sla/microservices/tracking/internal/services/tracking"
	"sla/microservices/tracking/internal/storage/pgstorage"
	"sla/microservices/tracking/internal/transport/httpapi"
)

func Run(cfg config.Config) {
	db := platform.Open("tracking")
	defer db.Close()
	mux := platform.Mux(db)
	svc := tracking.Service{Store: pgstorage.Store{DB: db}}
	httpapi.Register(mux, svc)
	platform.Serve(mux)
}
