package main

import (
	"log"
	"net/http"

	"cspractical-6/internal/handler"
)

func main() {
	http.HandleFunc("GET /api/v1/metrics/stream", handler.MetricsStream)

	log.Println("Server started on port 8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
