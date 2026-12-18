package routes

import (
	"github.com/gin-gonic/gin"
	"sharevault/handlers"
	"sharevault/middleware"
)

func New(a handlers.API) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.Cors(a.Config.Origin))
	api := r.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		db, err := a.DB.DB()
		if err != nil || db.PingContext(c.Request.Context()) != nil {
			c.JSON(503, gin.H{"error": "Database unavailable"})
			return
		}
		c.JSON(200, gin.H{"status": "ok", "max_bytes": a.Config.Limit})
	})
	api.POST("/auth/register", a.Auth(true))
	api.POST("/auth/login", a.Auth(false))
	api.GET("/share/:token", a.Public(false))
	api.GET("/share/:token/download", a.Public(true))
	private := api.Group("", middleware.Auth(a.Config.Secret))
	private.GET("/auth/profile", a.Profile)
	private.GET("/dashboard/stats", a.Stats)
	private.POST("/files/upload", a.Upload)
	private.GET("/files", a.List)
	file := private.Group("/files/:id")
	file.GET("", a.Owner(a.Detail))
	file.DELETE("", a.Owner(a.Delete))
	file.GET("/download", a.Owner(a.Download))
	file.POST("/share", a.Owner(a.Share))
	file.GET("/share", a.Owner(a.Link))
	file.DELETE("/share", a.Owner(a.Revoke))
	return r
}
