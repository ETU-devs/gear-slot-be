package handlers

import (
	"errors"

	"github.com/ETU-devs/gear-slot-be/internal/database"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (h Handler) AddFavorite(c *gin.Context) {
	id, ok := pathID(c, "некорректный идентификатор оборудования")
	if !ok {
		return
	}
	if err := database.AddFavorite(c.Request.Context(), h.DB, userID(c), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, 404, "оборудование не найдено")
			return
		}
		fail(c, 500, "ошибка базы данных")
		return
	}
	c.Status(204)
}

func (h Handler) RemoveFavorite(c *gin.Context) {
	id, ok := pathID(c, "некорректный идентификатор оборудования")
	if !ok {
		return
	}
	if err := database.RemoveFavorite(c.Request.Context(), h.DB, userID(c), id); err != nil {
		fail(c, 500, "ошибка базы данных")
		return
	}
	c.Status(204)
}

func (h Handler) ListFavorites(c *gin.Context) {
	search, status, ok := parseCatalogFilters(c)
	if !ok {
		return
	}
	items, err := database.ListFavorites(c.Request.Context(), h.DB, userID(c), search, status)
	if err != nil {
		fail(c, 500, "ошибка базы данных")
		return
	}
	c.JSON(200, items)
}

func (h Handler) ListFavoriteIDs(c *gin.Context) {
	ids, err := database.ListFavoriteIDs(c.Request.Context(), h.DB, userID(c))
	if err != nil {
		fail(c, 500, "ошибка базы данных")
		return
	}
	c.JSON(200, ids)
}
