package internal

import (
	"fmt"
	"net/http"
	"time"
)

func Monitoring(url string) (int, time.Duration, error) {
	d := time.Now()
	resp, err := http.Get(url)

	duration := time.Since(d)

	if err != nil {
		return 0, duration, fmt.Errorf("No host : %V", err)
	}

	if resp.StatusCode == 500 {
		return 0, duration, fmt.Errorf("Server is down : %v", resp.StatusCode)
	}

	if resp.StatusCode != 200 {
		return 0, duration, fmt.Errorf("Expectiong to get status code : 200 but receveid : %v", resp.StatusCode)
	}

	return resp.StatusCode, duration, nil

}
