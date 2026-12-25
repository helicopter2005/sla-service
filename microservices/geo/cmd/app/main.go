package main

import (
	"sla/microservices/geo/config"
	"sla/microservices/geo/internal/bootstrap"
)

func main() { bootstrap.Run(config.LoadConfig()) }
