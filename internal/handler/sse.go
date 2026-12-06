package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"cspractical-6/internal/metrics"
)

func MetricsStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)

	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	log.Println("Client connected")
	defer log.Println("Client disconnected")

	for {
		select {
		case <-r.Context().Done():
			return

		case <-ticker.C:
			data := metrics.GetMetrics()

			jsonData, err := json.Marshal(data)
			if err != nil {
				return
			}

			if _, err := fmt.Fprintf(w, "data: %s\n\n", jsonData); err != nil {
				return
			}

			flusher.Flush()
		}
	}
}
