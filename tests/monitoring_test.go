package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"upmon/internal"

	"github.com/stretchr/testify/assert"
)

var Fake_url = "https://tickeazy/barabas.com"

var ServerBadRequest = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusBadRequest)
}))

var Bad_request_url = ServerBadRequest.URL

var ServerDown = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
}))

var Internal_error_url = ServerDown.URL

func TestMonitoringFakeurlFailed(t *testing.T) {
	_, _, err := internal.Monitoring(Fake_url)

	assert.NotEqual(t, nil, err)
}

func TestMonitoringIncorectUrlFailed(t *testing.T) {
	code, _, _ := internal.Monitoring(Bad_request_url)

	assert.NotEqual(t, 200, code)
}

func TestServerDown(t *testing.T) {
	code, _, _ := internal.Monitoring(Internal_error_url)

	assert.NotEqual(t, 200, code)
}
