package handlers

import (
	"github.com/gin-gonic/gin"
	"milena/internal/database"
	"net/http"
	"strings"
)

func GetArtsMetadata(c *gin.Context) {
	categoryParam := c.Query("category")

	categories := strings.Split(categoryParam, ",")
	results := make(map[string]interface{})

	tables := map[string]string{
		"categories": "art_categories",
		"materials":  "art_materials",
		"media":      "art_media",
		"packagings": "art_packagings",
		"rarities":   "art_rarities",
		"styles":     "art_styles",
	}

	for _, category := range categories {
		category = strings.TrimSpace(category)
		table, ok := tables[category]

		if !ok {
			results[category] = gin.H{"error": "unknown category"}
			continue
		}

		var data []map[string]interface{}

		if err := database.DB.Table(table).Order("name ASC").Find(&data).Error; err != nil {
			results[category] = gin.H{"error": "failed to fetch data"}
			continue
		}

		results[category] = data
	}

	c.JSON(http.StatusOK, results)
}
