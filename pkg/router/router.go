package router

import (
  "net/http"
  "github.com/gin-gonic/gin"
	"github.com/slaghuis/YC-Preference/pkg/handler"
  "github.com/slaghuis/YC-Preference/pkg/config"
  "github.com/slaghuis/YC-Preference/pkg/middleware"
)

func NewRouter(h *handler.Handler, cfg config.JwtConfigurations) *gin.Engine {
    r := gin.Default()

    // Health
    r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

    v1 := r.Group("/api/v1")

    // Example protected route for your own testing
    auth := v1.Group("/")
    auth.Use(middleware.RequireAccessToken(cfg))

    auth.POST("/filters", h.AddOrUpdateFilters)
    auth.GET("/filters", h.GetFilters)
    auth.DELETE("/filters/:filterType", h.DeleteFilter)
    auth.DELETE("/filters", h.ClearFilters)

    auth.POST("/sort_order", h.AddOrUpdateSort)
    auth.GET("/sort_order", h.GetSort)

    auth.PUT("/:id/like", h.ToggleLike)
    auth.GET("/:id/like", h.GetLike)
    auth.GET("/:id/like/count", h.CountLikes)

    return r
}
