package main

import (
	"sla/microservices/auth/config"
	"sla/microservices/auth/internal/bootstrap"
)

func main() { bootstrap.Run(config.LoadConfig()) }
