package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"upmon/internal"
)

// fakeSite crée un site local qui répond toujours avec le code demandé.
func fakeSite(t *testing.T, code int) string {
	t.Helper()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(code)
	}))
	t.Cleanup(site.Close)
	return site.URL
}

func TestSiteOnline(t *testing.T) {
	code, err := internal.Monitoring(fakeSite(t, 200))
	if err != nil {
		t.Fatalf("aucune erreur attendue, reçu : %v", err)
	}
	if code != 200 {
		t.Errorf("code attendu : 200, reçu : %d", code)
	}
}

func TestSiteUnreachable(t *testing.T) {
	_, err := internal.Monitoring("http://127.0.0.1:1")
	if err == nil {
		t.Error("une erreur était attendue pour un site injoignable")
	}
}

func TestSiteServerError(t *testing.T) {
	_, err := internal.Monitoring(fakeSite(t, 500))
	if err == nil {
		t.Error("une erreur était attendue pour un code 500")
	}
}
