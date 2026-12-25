package main

import (
	"sla/microservices/dispatch/config"
	"sla/microservices/dispatch/internal/bootstrap"
)

func main() { bootstrap.Run(config.LoadConfig()) }
