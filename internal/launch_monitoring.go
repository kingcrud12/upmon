package internal

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Status struct {
	Online     bool      `json:"en_ligne"`
	Code       int       `json:"code"`
	DurationMs int64     `json:"duree_ms"`
	Error      string    `json:"erreur,omitempty"`
	CheckedAt  time.Time `json:"verifie"`
}

var (
	mu       sync.Mutex
	statuses = map[string]Status{}
)

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func watch(url string, interval time.Duration) {
	for {
		start := time.Now()
		code, err := Monitoring(url)
		status := Status{Online: err == nil, Code: code, DurationMs: time.Since(start).Milliseconds(), CheckedAt: start}
		if err != nil {
			status.Error = err.Error()
			log.Printf("HORS LIGNE %s : %v", url, err)
		} else {
			log.Printf("en ligne %s : code %d en %d ms", url, code, status.DurationMs)
		}

		mu.Lock()
		statuses[url] = status
		mu.Unlock()

		time.Sleep(interval)
	}
}

func LaunchMonitoring() {
	interval, err := time.ParseDuration(env("INTERVALLE", "1m"))
	if err != nil || interval <= 0 {
		log.Fatal("INTERVALLE invalide, exemples : 30s, 1m, 1h")
	}

	for _, url := range strings.Split(env("SITES", ""), ",") {
		if url = strings.TrimSpace(url); url != "" {
			go watch(url, interval)
		}
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	http.HandleFunc("/sites", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(statuses)
	})
	http.HandleFunc("/metrics", MetricsHandler)

	address := net.JoinHostPort(env("HOST", "127.0.0.1"), env("PORT", "3010"))
	log.Printf("upmon écoute sur %s", address)
	log.Fatal(http.ListenAndServe(address, nil))
}
