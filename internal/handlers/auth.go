package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"milena/internal/config"
	"milena/internal/database"
	"milena/internal/models"
	services "milena/internal/services/mail"
	"net/http"
	"time"
)

type LoginInput struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterInput struct {
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	BirthDate string `json:"birth_date" binding:"omitempty"`
}

func Login(c *gin.Context) {
	var input LoginInput
	var foundUser models.User

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Where("email = ?", input.Email).First(&foundUser).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "There is no user with this email."})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(foundUser.PasswordHash), []byte(input.Password)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid password"})
		return
	}

	claims := jwt.MapClaims{
		"sub": foundUser.ID,
		"exp": time.Now().Add(5 * time.Minute).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	JWTSecretKeyByte := []byte(config.JWTSecretKey)

	tokenString, err := token.SignedString(JWTSecretKeyByte)

	if err != nil {
		c.JSON(500, gin.H{"JWTSecretKey": err})
		return
	}

	c.SetCookie("token", tokenString, int(time.Now().Unix()), "/", "localhost", false, true)
	c.JSON(http.StatusOK, gin.H{"success": "user logged in"})
}

func Register(c *gin.Context) {
	var input RegisterInput
	var existingUser models.User

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Where("email = ?", input.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "A user with this email already exists."})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error processing password"})
		return
	}

	var parsedBirthDate time.Time
	if input.BirthDate != "" {
		var err error

		parsedBirthDate, err = time.Parse("2006-01-02", input.BirthDate)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format, use YYYY-MM-DD"})
			return
		}
	}

	user := models.User{
		Email:        input.Email,
		PasswordHash: string(hashedPassword),
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		BirthDate:    parsedBirthDate,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error saving user"})
		return
	}

	services.RegisterMail(input.Email, input.FirstName)

	c.JSON(http.StatusOK, gin.H{
		"message": "The user has been successfully registered.",
	})
}
