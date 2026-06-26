package main

import (
	"fmt"
	"log"
	"net/http"

	"test/pkg/config"
	"test/pkg/db"
	"test/pkg/handlers"
)

func main() {
	cfg := config.Load()

	fmt.Printf("Environment Configuration Loaded:\nPORT: %s\nPG_DSN: %s\nREDIS_URL: %s\n\n",
		cfg.Port, cfg.PostgresDSN, cfg.RedisURL)

	pgConn, err := db.ConnectPostgres(cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("Failed to connect to Postgres: %v", err)
	}
	defer pgConn.Close()
	fmt.Println("Postgres connected successfully.")

	redisClient, err := db.ConnectRedis(cfg.RedisURL)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()
	fmt.Println("Redis connected successfully.")

	http.HandleFunc("/health", handlers.HealthCheck(pgConn, redisClient))

	port := cfg.Port
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Starting net/http server on :%s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
