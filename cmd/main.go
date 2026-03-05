package main

import (
	"test-service/config"
	"test-service/internal/di"

	"github.com/joho/godotenv"
	"go.uber.org/fx"
)

func init() {
	godotenv.Load()
	config.ConnectDB()
}

func main() {
	fx.New(
		di.Module,
	).Run()
}
