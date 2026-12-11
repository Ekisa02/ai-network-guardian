package api

import (
	"net/http"

	"github.com/example/ai-network-guardian/internal/ai"
	"github.com/example/ai-network-guardian/internal/core"
	"github.com/example/ai-network-guardian/internal/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB) {
	sc := ai.NewScorer()
	svc := core.NewService(db, sc)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/ingest", func(c *gin.Context) {
			var in store.Flow
			if err := c.ShouldBindJSON(&in); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			alert, err := svc.IngestFlow(&in)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			if alert != nil {
				c.JSON(http.StatusCreated, gin.H{"alert": alert})
				return
			}
			c.JSON(http.StatusOK, gin.H{"status": "ingested"})
		})

		v1.GET("/alerts", func(c *gin.Context) {
			var alerts []store.Alert
			if err := db.Find(&alerts).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, alerts)
		})

		v1.POST("/policies", func(c *gin.Context) {
			var p store.Policy
			if err := c.ShouldBindJSON(&p); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if err := db.Create(&p).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, p)
		})
	}
}
