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

type Etat struct {
	EnLigne bool      `json:"en_ligne"`
	Code    int       `json:"code"`
	DureeMs int64     `json:"duree_ms"`
	Erreur  string    `json:"erreur,omitempty"`
	Verifie time.Time `json:"verifie"`
}

var (
	mu    sync.Mutex
	etats = map[string]Etat{}
)

// env lit une variable, ou renvoie une valeur par défaut.
func env(nom, defaut string) string {
	if v := os.Getenv(nom); v != "" {
		return v
	}
	return defaut
}

// surveiller vérifie un site en boucle, sans jamais s'arrêter.
func surveiller(url string, intervalle time.Duration) {
	for {
		debut := time.Now()
		code, err := Monitoring(url)
		etat := Etat{EnLigne: err == nil, Code: code, DureeMs: time.Since(debut).Milliseconds(), Verifie: debut}
		if err != nil {
			etat.Erreur = err.Error()
			log.Printf("HORS LIGNE %s : %v", url, err)
		} else {
			log.Printf("en ligne %s : code %d en %d ms", url, code, etat.DureeMs)
		}

		mu.Lock()
		etats[url] = etat
		mu.Unlock()

		time.Sleep(intervalle)
	}
}

func LaunchMonitoring() {
	intervalle, err := time.ParseDuration(env("INTERVALLE", "1m"))
	if err != nil || intervalle <= 0 {
		log.Fatal("INTERVALLE invalide, exemples : 30s, 1m, 1h")
	}

	for _, url := range strings.Split(env("SITES", ""), ",") {
		if url = strings.TrimSpace(url); url != "" {
			go surveiller(url, intervalle)
		}
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	http.HandleFunc("/sites", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(etats)
	})

	adresse := net.JoinHostPort(env("HOST", "127.0.0.1"), env("PORT", "3010"))
	log.Printf("upmon écoute sur %s", adresse)
	log.Fatal(http.ListenAndServe(adresse, nil))
}
