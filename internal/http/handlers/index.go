package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Index(c *gin.Context) {
	c.String(http.StatusOK, "Alive s2!")
}

func RedirectToAlive(c *gin.Context) {
	c.Redirect(http.StatusFound, "/health-check/alive")
}
