package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"milena/internal/config"
	"milena/internal/database"
	"milena/internal/models"
	"net/http"
)

func Profile(c *gin.Context) {
	var foundUser models.User
	tokenString, err := c.Cookie("token")

	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not authorize"})
		return
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(config.JWTSecretKey), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil || !token.Valid {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if err := database.DB.Where("id = ?", claims["sub"]).First(&foundUser).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "There is no user with this id."})
			return
		}
	} else {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired claims"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": foundUser,
	})
}
