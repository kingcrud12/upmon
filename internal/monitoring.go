package internal

import (
	"fmt"
	"net/http"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Second}

func Monitoring(url string) (int, error) {
	resp, err := client.Get(url)
	if err != nil {
		return 0, fmt.Errorf("site injoignable : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 600 {
		return resp.StatusCode, fmt.Errorf("erreur du serveur : %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}
