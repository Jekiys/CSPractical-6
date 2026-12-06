package metrics

import (
	"runtime"
	"time"
)

type Metrics struct {
	Time       string  `json:"time"`
	Goroutines int     `json:"goroutines"`
	AllocMB    float64 `json:"alloc_mb"`
}

func GetMetrics() Metrics {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	return Metrics{
		Time:       time.Now().Format(time.RFC3339),
		Goroutines: runtime.NumGoroutine(),
		AllocMB:    float64(mem.Alloc) / 1024 / 1024,
	}
}
