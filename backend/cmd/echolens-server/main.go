package main

import (
	httpapi "github.com/FlashPoint007/echolens/backend/internal/http"
	"log"
	"net/http"
)

func main() {
	server := httpapi.NewServer()
	log.Println("EchoLens API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", server.Routes()))
}
