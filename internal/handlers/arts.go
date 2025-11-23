package handlers

import (
	"github.com/gin-gonic/gin"
	"milena/internal/database"
	"milena/internal/models"
	"milena/internal/utils"
	"net/http"
	"strconv"
	"strings"
)

func GetArtById(c *gin.Context) {
	var art models.Art

	id := c.Param("id")

	if err :=
		database.DB.
			Preload("Category").
			Preload("Material").
			Preload("Medium").
			Preload("Packaging").
			Preload("Rarity").
			Preload("Style").
			First(&art, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Art not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": art,
	})
}

func GetArts(c *gin.Context) {
	var data []map[string]interface{}
	var totalDataCount int64

	pageParam := c.DefaultQuery("page", "1")
	limitParam := c.DefaultQuery("limit", "10")
	randomParam := c.DefaultQuery("is_random", "0")

	page, _ := strconv.Atoi(pageParam)
	limit, _ := strconv.Atoi(limitParam)
	offset := (page - 1) * limit

	totalQuery := database.DB.Table("arts")
	query := database.DB.Table("arts")

	addFilter := func(param string, field string) {
		value := c.Query(param)

		if value != "" {
			values := strings.Split(value, ",")
			totalQuery = totalQuery.Where(field+" IN ?", values)
			query = query.Where(field+" IN ?", values)
		}
	}

	addFilter("category", "category_id")
	addFilter("style", "style_id")
	addFilter("material", "material_id")
	addFilter("medium", "medium_id")

	totalQuery.Count(&totalDataCount)
	query.Limit(limit).Offset(offset)

	if utils.StringToBoolean(randomParam) {
		query = query.Order("RANDOM()")
	} else {
		query = query.Order("title ASC")
	}

	if err := query.Find(&data).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"results": data,
		"count":   totalDataCount,
		"limit":   limit,
		"page":    page,
	})
}
