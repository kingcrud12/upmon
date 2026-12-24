package internal

import (
	"fmt"
	"os"
	"time"
)

var Intervalle = 10 * time.Minute

func LaunchMonitoring() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: Please provide an url , eg : https://example.fr")
		return
	}

	url := os.Args[1]

	if len(os.Args) >= 3 {
		d, err := time.ParseDuration(os.Args[2])
		if err != nil {
			fmt.Println("Usage : Please provide a valid duration : 10s, 1m , 1h")
			return
		}

		Intervalle = d
	}

	fmt.Printf("Monitoring %s every %s\n", url, Intervalle)

	for {
		status, err := Monitoring(url)

		if err != nil {
			fmt.Println(err)
			return
		} else {
			fmt.Println("Server is up , status code :", status)
		}

		time.Sleep(Intervalle)
	}
}
