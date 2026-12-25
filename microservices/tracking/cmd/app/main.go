package main

import (
	"sla/microservices/tracking/config"
	"sla/microservices/tracking/internal/bootstrap"
)

func main() { bootstrap.Run(config.LoadConfig()) }
