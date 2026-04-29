package main

import (
	"log"

	"xq-backend/config"
	"xq-backend/db"
	"xq-backend/routes"
)

func main() {
	cfg := config.Load()

	database, err := db.OpenMySQL(cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("open mysql failed: %v", err)
	}
	defer database.Close()

	r := routes.SetupRouter(cfg, database)
	log.Printf("server listening on %s", cfg.ListenAddr)
	if err := r.Run(cfg.ListenAddr); err != nil {
		log.Fatalf("server run failed: %v", err)
	}
}

