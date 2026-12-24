package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"upmon/internal"
)

func TestMonitoring_ServerUp(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	status, err := internal.Monitoring(server.URL)

	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	if status != http.StatusOK {
		t.Errorf("status attendu %d, obtenu %d", http.StatusOK, status)
	}
}

func TestMonitoring_ServerDown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	status, err := internal.Monitoring(server.URL)

	if err == nil {
		t.Fatal("une erreur était attendue pour un statut 500, aucune reçue")
	}
	if status != 0 {
		t.Errorf("status attendu 0 en cas d'erreur, obtenu %d", status)
	}
}

func TestMonitoring_NoHost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close()

	status, err := internal.Monitoring(url)

	if err == nil {
		t.Fatal("une erreur était attendue pour un hôte injoignable, aucune reçue")
	}
	if status != 0 {
		t.Errorf("status attendu 0 en cas d'erreur, obtenu %d", status)
	}
}
