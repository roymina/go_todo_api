package handlers

import (
	"net/http"
	"todo-api/internal/database"
	"todo-api/internal/models"
	"todo-api/internal/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Register godoc
// @Summary Register a new user
// @Description Create a new user account
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user body dtos.RegisterRequest true "User registration data"
// @Success 201 {object} dtos.AuthResponse "User created successfully"
// @Failure 400 {object} dtos.ErrorResponse "Bad request"
// @Failure 500 {object} dtos.ErrorResponse "Internal server error"
// @Router /auth/register [post]
func Register(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not hash password"})
		return
	}
	user.Password = string(hashedPassword)
	// 创建用户
	result := database.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create user: " + result.Error.Error()})
		return
	}
	// 生成 JWT
	token, err := utils.GenerateJWT(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"user":  gin.H{"id": user.ID, "username": user.Username},
		"token": token,
	})
}

// Login godoc
// @Summary User login
// @Description Authenticate user and get JWT token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user body dtos.LoginRequest true "User login credentials"
// @Success 200 {object} dtos.AuthResponse "Login successful"
// @Failure 400 {object} dtos.ErrorResponse "Bad request"
// @Failure 401 {object} dtos.ErrorResponse "Invalid credentials"
// @Failure 500 {object} dtos.ErrorResponse "Internal server error"
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var inputUser models.User
	if err := c.ShouldBindJSON(&inputUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var dbUser models.User
	// 根据用户名查找用户
	result := database.DB.Where("username = ?", inputUser.Username).First(&dbUser)
	if result.Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(inputUser.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	// 生成 JWT
	token, err := utils.GenerateJWT(dbUser.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user":  gin.H{"id": dbUser.ID, "username": dbUser.Username},
		"token": token,
	})
}
