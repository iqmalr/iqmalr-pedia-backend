package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/elasticsearch"
)

func RegisterRoutes(r *gin.Engine, h *SearchHandler, jwtSecret []byte, esClient *elasticsearch.Client, pgReady func() bool) {
	r.GET("/health", healthCheck)
	r.GET("/ready", func(c *gin.Context) {
		if esClient != nil {
			if err := esClient.Ping(c.Request.Context()); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "elasticsearch": err.Error()})
				return
			}
		}
		if pgReady != nil && !pgReady() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "database": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	api := r.Group("/api/v1")
	search := api.Group("/search")
	search.Use(optionalUserMiddleware(jwtSecret))
	{
		search.GET("", h.Search)
		search.GET("/suggest", h.Suggest)
		search.GET("/vendors", h.SearchVendors)
		search.GET("/categories", h.SearchCategories)
		search.GET("/popular", h.Popular)
		search.GET("/trending", h.Trending)
		search.POST("/facets", h.Facets)
	}

	auth := api.Group("/search")
	auth.Use(requireUserMiddleware(jwtSecret))
	{
		auth.GET("/recent", h.Recent)
		auth.DELETE("/recent", h.ClearRecent)
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
