package internal

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetHealth(c *gin.Context) {
	c.String(http.StatusOK, "ok")
}

func GetSites(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()

	sites := []Result{}
	for _, result := range results {
		sites = append(sites, result)
	}
	c.JSON(http.StatusOK, sites)
}
