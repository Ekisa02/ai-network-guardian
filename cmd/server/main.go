package main

import (
	"log"
	"os"

	"github.com/example/ai-network-guardian/internal/api"
	"github.com/example/ai-network-guardian/internal/store"

	"github.com/gin-gonic/gin"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "file::memory:?cache=shared"
	}

	db, err := store.New(dsn)
	if err != nil {
		log.Fatalf("failed connect db: %v", err)
	}

	r := gin.Default()
	api.RegisterRoutes(r, db)

	if err := r.Run(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
