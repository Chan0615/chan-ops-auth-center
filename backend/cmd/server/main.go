package main

import (
	"chan-ops/auth-center/internal/config"
	"chan-ops/auth-center/internal/httpapi"
	"log"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	srv := httpapi.NewServer(cfg.Server.Addr)
	log.Printf("auth center listening on %s", cfg.Server.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
