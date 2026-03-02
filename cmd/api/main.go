package main

import (
	"fmt"
	"log"

	"github.com/cbramhesh/go-blog/internal/api"
	"github.com/cbramhesh/go-blog/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	server := api.NewServer(cfg)

	fmt.Printf("🚀 Server starting on port %s\n", cfg.Port)

	if err := server.Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
