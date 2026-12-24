package internal

import (
	"fmt"
	"net/http"
)

func Monitoring(url string) (int, error) {
	resp, err := http.Get(url)

	if err != nil {
		return 0, fmt.Errorf("No host : %v", err)
	}

	if resp.StatusCode == 500 {
		return 0, fmt.Errorf("Server is down : %v", resp.StatusCode)
	}

	return resp.StatusCode, nil
}
