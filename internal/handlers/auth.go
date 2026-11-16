package handlers

import (
	"errors"
	"strings"

	"github.com/ETU-devs/gear-slot-be/internal/database"
	"github.com/ETU-devs/gear-slot-be/internal/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type credentials struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

func (h Handler) Register(c *gin.Context) {
	var in credentials
	if !decode(c, &in) {
		return
	}
	if len(in.Password) > 72 {
		fail(c, 400, "пароль не должен превышать 72 байта")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "ошибка хеширования")
		return
	}
	u := models.User{Role: models.RoleUser, Email: strings.ToLower(in.Email), PasswordHash: string(hash)}
	if err = database.CreateUser(c.Request.Context(), h.DB, &u); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			fail(c, 409, "email уже зарегистрирован")
		} else {
			fail(c, 500, "ошибка базы данных")
		}
		return
	}
	c.JSON(201, u)
}

// Сравнение с готовым хешем уменьшает разницу во времени ответа для неизвестного email.
const dummyHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

func (h Handler) Login(c *gin.Context) {
	var in credentials
	if !decode(c, &in) {
		return
	}
	if len(in.Password) > 72 {
		fail(c, 400, "пароль не должен превышать 72 байта")
		return
	}
	u, err := database.UserByEmail(c.Request.Context(), h.DB, strings.ToLower(in.Email))
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 500, "ошибка базы данных")
		return
	}
	hash := u.PasswordHash
	if err != nil {
		hash = dummyHash
	}
	passwordErr := bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password))
	if err != nil || passwordErr != nil {
		fail(c, 401, "неверный email или пароль")
		return
	}
	token, id, expires, err := h.Tokens.Issue(u.ID)
	if err != nil {
		fail(c, 500, "ошибка создания токена")
		return
	}
	session := models.Session{ID: id, UserID: u.ID, ExpiresAt: expires}
	if err = database.CreateSession(c.Request.Context(), h.DB, &session); err != nil {
		fail(c, 500, "ошибка базы данных")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"access_token": token, "token_type": "Bearer", "expires_at": expires})
}

func (h Handler) Logout(c *gin.Context) {
	if err := database.DeleteSession(c.Request.Context(), h.DB, c.MustGet("sessionID").(string)); err != nil {
		fail(c, 500, "ошибка базы данных")
		return
	}
	c.Status(204)
}

func (h Handler) Me(c *gin.Context) {
	u, err := database.UserByID(c.Request.Context(), h.DB, userID(c))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, 401, "пользователь не найден")
		} else {
			fail(c, 500, "ошибка базы данных")
		}
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, u)
}
