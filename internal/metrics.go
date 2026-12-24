package internal

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
)

func escapeLabel(v string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return r.Replace(v)
}

func MetricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	writeMetrics(w)
}

func writeMetrics(w http.ResponseWriter) {
	mu.Lock()
	snapshot := make(map[string]Status, len(statuses))
	for url, status := range statuses {
		snapshot[url] = status
	}
	mu.Unlock()

	urls := make([]string, 0, len(snapshot))
	for url := range snapshot {
		urls = append(urls, url)
	}
	sort.Strings(urls)

	fmt.Fprintln(w, "# HELP upmon_site_en_ligne 1 si le site répond, 0 sinon.")
	fmt.Fprintln(w, "# TYPE upmon_site_en_ligne gauge")
	for _, url := range urls {
		value := 0
		if snapshot[url].Online {
			value = 1
		}
		fmt.Fprintf(w, "upmon_site_en_ligne{site=\"%s\"} %d\n", escapeLabel(url), value)
	}

	fmt.Fprintln(w, "# HELP upmon_site_code_http Dernier code HTTP renvoyé par le site.")
	fmt.Fprintln(w, "# TYPE upmon_site_code_http gauge")
	for _, url := range urls {
		fmt.Fprintf(w, "upmon_site_code_http{site=\"%s\"} %d\n", escapeLabel(url), snapshot[url].Code)
	}

	fmt.Fprintln(w, "# HELP upmon_site_duree_secondes Durée de la dernière vérification.")
	fmt.Fprintln(w, "# TYPE upmon_site_duree_secondes gauge")
	for _, url := range urls {
		seconds := float64(snapshot[url].DurationMs) / 1000
		fmt.Fprintf(w, "upmon_site_duree_secondes{site=\"%s\"} %g\n", escapeLabel(url), seconds)
	}

	fmt.Fprintln(w, "# HELP upmon_site_derniere_verification_secondes Date de la dernière vérification (epoch Unix).")
	fmt.Fprintln(w, "# TYPE upmon_site_derniere_verification_secondes gauge")
	for _, url := range urls {
		status := snapshot[url]
		if status.CheckedAt.IsZero() {
			continue
		}
		fmt.Fprintf(w, "upmon_site_derniere_verification_secondes{site=\"%s\"} %d\n", escapeLabel(url), status.CheckedAt.Unix())
	}

	fmt.Fprintln(w, "# HELP upmon_sites_surveilles Nombre de sites surveillés.")
	fmt.Fprintln(w, "# TYPE upmon_sites_surveilles gauge")
	fmt.Fprintf(w, "upmon_sites_surveilles %d\n", len(snapshot))
}
