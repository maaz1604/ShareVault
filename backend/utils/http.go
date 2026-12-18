package utils

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func Fail(c *gin.Context, status int, msg string) { c.AbortWithStatusJSON(status, gin.H{"error": msg}) }
func Bind(c *gin.Context, v any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if c.ShouldBindJSON(v) != nil {
		Fail(c, 400, "Invalid request fields")
		return false
	}
	return true
}
