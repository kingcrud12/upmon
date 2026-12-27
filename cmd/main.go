package main

import (
	"log"
	"os"

	"upmon/internal"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	if err := internal.StartMonitoring(); err != nil {
		log.Fatal(err)
	}

	router := gin.Default()
	router.GET("/health", internal.GetHealth)
	router.GET("/sites", internal.GetSites)

	log.Fatal(router.Run(os.Getenv("HOST") + ":" + os.Getenv("PORT")))
}
