package main

import (
	"log"
	"test/internal/api"
	v1 "test/internal/api/handlers/v1"
	"test/internal/application"
	"test/internal/config"
	"test/internal/store/sqlite"
)

func main() {
	conf, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sqlite.NewDB(conf.DataSourceName)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	defer db.Close()

	svc := application.NewCVService(db)

	engine := api.Register(v1.NewCVHandlerV1(&svc), conf)

	if err = engine.Run(conf.AppPort); err != nil {
		log.Fatal(err)
	}
}
