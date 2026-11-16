package handlers

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/ETU-devs/gear-slot-be/internal/database"
	"github.com/ETU-devs/gear-slot-be/internal/models"
	"github.com/gin-gonic/gin"
)

func (h Handler) ListEquipment(c *gin.Context) {
	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		fail(c, 400, "некорректные параметры запроса")
		return
	}
	for k, v := range query {
		if (k != "search" && k != "status") || len(v) != 1 {
			fail(c, 400, "допустимы только одиночные параметры search и status")
			return
		}
	}
	search, status := strings.TrimSpace(query.Get("search")), query.Get("status")
	if utf8.RuneCountInString(search) > 200 || (status != "" && status != models.Available && status != models.Maintenance) {
		fail(c, 400, "некорректный search или status")
		return
	}
	items, err := database.ListEquipment(c.Request.Context(), h.DB, search, status)
	if err != nil {
		fail(c, 500, "ошибка базы данных")
		return
	}
	c.JSON(200, items)
}

func (h Handler) CreateEquipment(c *gin.Context) {
	var in struct {
		Name        string `json:"name" binding:"required,max=200"`
		Description string `json:"description" binding:"max=10000"`
		Status      string `json:"status" binding:"required,oneof=available maintenance"`
	}
	if !decode(c, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		fail(c, 400, "name не должен быть пустым")
		return
	}
	item := models.Equipment{Name: in.Name, Description: in.Description, Status: in.Status}
	if err := database.AddEquipment(c.Request.Context(), h.DB, &item); err != nil {
		fail(c, 500, "ошибка базы данных")
		return
	}
	c.JSON(201, item)
}
