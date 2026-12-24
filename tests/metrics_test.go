package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"upmon/internal"
)

// TestMetricsFormat vérifie que /metrics répond et respecte le format
// texte attendu par Prometheus (en-têtes HELP/TYPE présents).
func TestMetricsFormat(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	internal.MetricsHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("code attendu : 200, reçu : %d", rec.Code)
	}

	body := rec.Body.String()
	for _, expected := range []string{
		"# HELP upmon_site_en_ligne",
		"# TYPE upmon_site_en_ligne gauge",
		"upmon_sites_surveilles",
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("métrique manquante dans la sortie : %q", expected)
		}
	}
}
