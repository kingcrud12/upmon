package internal

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"
)

type Result struct {
	URL        string `json:"url"`
	Online     bool   `json:"online"`
	StatusCode int    `json:"status_code"`
	DurationMs int64  `json:"duration_ms"`
	Error      string `json:"error,omitempty"`
}

var (
	mu      sync.Mutex
	results = map[string]Result{}
)

func Watch(url string, intervalle time.Duration) {
	for {
		result := Result{URL: url}

		statusCode, duration, err := Monitoring(url)
		if err != nil {
			result.Error = err.Error()
			log.Println("HORS LIGNE", url, err)
		} else {
			result.Online = true
			result.StatusCode = statusCode
			result.DurationMs = duration.Milliseconds()
			log.Println("en ligne", url, statusCode, duration)
		}

		mu.Lock()
		results[url] = result
		mu.Unlock()

		time.Sleep(intervalle)
	}
}

func StartMonitoring() error {
	intervalle, err := time.ParseDuration(os.Getenv("INTERVALLE"))
	if err != nil || intervalle <= 0 {
		return fmt.Errorf("INTERVALLE invalide, exemple : 30s")
	}

	for url := range strings.SplitSeq(os.Getenv("SITES"), ",") {
		go Watch(strings.TrimSpace(url), intervalle)
	}
	return nil
}
