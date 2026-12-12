package main

import (
	"context"
	httpapi "github.com/FlashPoint007/echolens/backend/internal/http"
	"github.com/FlashPoint007/echolens/backend/internal/storage"
	"github.com/FlashPoint007/echolens/backend/internal/worker"
	"log"
	"net/http"
	"os"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db, err := storage.OpenPostgres(ctx)
	if err != nil {
		log.Fatalf("database startup failed: %v", err)
	}
	if db != nil {
		defer db.Close()
		if err = storage.Migrate(ctx, db); err != nil {
			log.Fatalf("database migration failed: %v", err)
		}
	}
	var server *httpapi.Server
	if db != nil {
		server = httpapi.NewServerWithDB(db)
	} else {
		server = httpapi.NewServer()
	}
	if redisURL := os.Getenv("ECHOLENS_REDIS_URL"); redisURL != "" {
		client, redisErr := worker.NewRedisClient(redisURL)
		if redisErr != nil {
			log.Fatalf("redis configuration failed: %v", redisErr)
		}
		defer client.Close()
		queue := worker.NewRedisQueue(client, "echolens:tasks")
		if db != nil {
			server = httpapi.NewServerWithDBAndQueue(db, queue)
		} else {
			server = httpapi.NewServerWithQueue(queue)
		}
		rw := &worker.RedisWorker{Queue: queue, Handler: server.ProcessQueuedTask, Logger: log.Default()}
		go func() {
			if workerErr := rw.Run(ctx); workerErr != nil && ctx.Err() == nil {
				log.Printf("redis worker stopped: %v", workerErr)
			}
		}()
		log.Println("Redis task worker enabled")
	} else {
		log.Println("ECHOLENS_REDIS_URL is empty; using local task processor")
	}
	addr := os.Getenv("ECHOLENS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	log.Printf("EchoLens API listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, server.Routes()))
}
