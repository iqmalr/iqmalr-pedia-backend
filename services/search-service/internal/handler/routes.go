package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/elasticsearch"
)

func RegisterRoutes(r *gin.Engine, h *SearchHandler, admin *AdminSearchHandler, jwtSecret []byte, esClient *elasticsearch.Client, pgReady func() bool) {
	r.GET("/health", healthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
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
		search.POST("/analytics/click", h.TrackSearchClick)
	}

	auth := api.Group("/search")
	auth.Use(requireUserMiddleware(jwtSecret))
	{
		auth.GET("/recent", h.Recent)
		auth.DELETE("/recent", h.ClearRecent)
	}

	if admin != nil {
		ad := api.Group("/admin/search")
		ad.Use(requireAdminMiddleware(jwtSecret))
		{
			ad.GET("/synonyms", admin.ListSynonyms)
			ad.POST("/synonyms", admin.AddSynonyms)
			ad.DELETE("/synonyms/:id", admin.DeleteSynonym)
			ad.GET("/stop-words", admin.ListStopWords)
			ad.POST("/stop-words", admin.AddStopWords)
			ad.DELETE("/stop-words/:id", admin.DeleteStopWord)
			ad.GET("/boost", admin.ListBoost)
			ad.PUT("/boost", admin.UpdateBoost)
			ad.GET("/analytics", admin.Analytics)
		}
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
