package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/redis/go-redis/v9"
)

func HealthCheck(pg *sql.DB, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := map[string]string{
			"server": "ok",
		}

		if err := pg.Ping(); err != nil {
			status["postgres"] = "down"
		} else {
			status["postgres"] = "ok"
		}

		if err := rdb.Ping(context.Background()).Err(); err != nil {
			status["redis"] = "down"
		} else {
			status["redis"] = "ok"
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)
	}
}
