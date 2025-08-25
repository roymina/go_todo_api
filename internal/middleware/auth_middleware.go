package middleware

import (
	"net/http"
	"strings"
	"todo-api/internal/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}
		// 提取 Bearer Token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader { // 说明没有 Bearer 前缀
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Could not find Bearer token in Authorization header"})
			c.Abort()
			return
		}
		// 解析和验证 JWT
		claims, err := utils.ParseJWT(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}
		// 将解析出的用户信息存入上下文，方便后续处理器使用
		c.Set("userID", claims.UserID)
		c.Next()
	}
}
