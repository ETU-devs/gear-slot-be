package middleware

import "github.com/gin-gonic/gin"

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("role") != role {
			c.AbortWithStatusJSON(403, gin.H{"error": "недостаточно прав"})
			return
		}
		c.Next()
	}
}
