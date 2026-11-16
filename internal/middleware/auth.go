package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/ETU-devs/gear-slot-be/internal/auth"
	"github.com/ETU-devs/gear-slot-be/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RequireAuth(db *gorm.DB, tokens auth.Tokens) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "требуется Bearer JWT"})
			return
		}
		claims, userID, err := tokens.Parse(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "недействительный токен"})
			return
		}
		var session models.Session
		result := db.WithContext(c.Request.Context()).Where("id = ? AND user_id = ? AND expires_at > ?", claims.ID, userID, time.Now()).Limit(1).Find(&session)
		if result.Error != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "ошибка базы данных"})
			return
		}
		if result.RowsAffected == 0 {
			c.AbortWithStatusJSON(401, gin.H{"error": "сессия завершена"})
			return
		}
		var user models.User
		result = db.WithContext(c.Request.Context()).Select("id", "role").Where("id = ?", userID).Limit(1).Find(&user)
		if result.Error != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "ошибка базы данных"})
			return
		}
		if result.RowsAffected == 0 {
			c.AbortWithStatusJSON(401, gin.H{"error": "пользователь не найден"})
			return
		}
		// Роль читается из БД: изменение прав действует без перевыпуска JWT.
		c.Set("role", user.Role)
		c.Set("userID", userID)
		c.Set("sessionID", claims.ID)
		c.Next()
	}
}
