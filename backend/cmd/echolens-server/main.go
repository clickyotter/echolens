package main

import (
	"context"
	httpapi "github.com/FlashPoint007/echolens/backend/internal/http"
	"github.com/FlashPoint007/echolens/backend/internal/storage"
	"log"
	"net/http"
	"os"
)

func main() {
	ctx := context.Background()
	db, err := storage.OpenPostgres(ctx)
	if err != nil {
		log.Fatalf("database startup failed: %v", err)
	}
	server := httpapi.NewServer()
	if db != nil {
		defer db.Close()
		if err := storage.Migrate(ctx, db); err != nil {
			log.Fatalf("database migration failed: %v", err)
		}
		server = httpapi.NewServerWithDB(db)
		log.Println("PostgreSQL task persistence enabled")
	} else {
		log.Println("ECHOLENS_DATABASE_URL is empty; using in-memory development mode")
	}
	addr := os.Getenv("ECHOLENS_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("EchoLens API listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, server.Routes()))
}
