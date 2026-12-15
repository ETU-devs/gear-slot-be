package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ETU-devs/gear-slot-be/internal/database"
	"github.com/ETU-devs/gear-slot-be/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

func (h Handler) GetEquipment(c *gin.Context) {
	id, ok := pathID(c, "некорректный идентификатор оборудования")
	if !ok {
		return
	}

	item, err := database.EquipmentByID(c.Request.Context(), h.DB, id)
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		fail(c, http.StatusNotFound, "оборудование не найдено")
	case err != nil:
		fail(c, http.StatusInternalServerError, "ошибка базы данных")
	default:
		c.JSON(http.StatusOK, item)
	}
}

func (h Handler) GetEquipmentAvailability(c *gin.Context) {
	id, ok := pathID(c, "некорректный идентификатор оборудования")
	if !ok {
		return
	}

	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil || len(query) != 2 || len(query["from"]) != 1 || len(query["to"]) != 1 {
		fail(c, http.StatusBadRequest, "требуются одиночные параметры from и to")
		return
	}
	from, fromOK := parseAvailabilityTime(query.Get("from"))
	to, toOK := parseAvailabilityTime(query.Get("to"))
	if !fromOK || !toOK || !from.Before(to) {
		fail(c, http.StatusBadRequest, "ожидается диапазон RFC 3339, где from раньше to")
		return
	}

	ctx := c.Request.Context()
	if _, err := database.EquipmentByID(ctx, h.DB, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, http.StatusNotFound, "оборудование не найдено")
		} else {
			fail(c, http.StatusInternalServerError, "ошибка базы данных")
		}
		return
	}
	intervals, err := database.ListBusyIntervals(ctx, h.DB, id, from, to)
	if err != nil {
		fail(c, http.StatusInternalServerError, "ошибка базы данных")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"equipment_id":   id,
		"from":           from,
		"to":             to,
		"busy_intervals": intervals,
	})
}

// time.Parse допускает некоторые отклонения от RFC 3339 в записи времени и смещения.
var availabilityTimestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}[Tt][0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?([Zz]|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func parseAvailabilityTime(value string) (time.Time, bool) {
	if !availabilityTimestamp.MatchString(value) {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339, strings.ToUpper(value))
	utc := parsed.UTC()
	return utc, err == nil && utc.Year() >= 1 && utc.Year() <= 9999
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

func (h Handler) UpdateEquipment(c *gin.Context) {
	id, ok := pathID(c, "некорректный идентификатор оборудования")
	if !ok {
		return
	}
	var in struct {
		Name        *string `json:"name" binding:"omitempty,max=200"`
		Description *string `json:"description" binding:"omitempty,max=10000"`
		Status      *string `json:"status" binding:"omitempty,oneof=available maintenance"`
	}
	if !decode(c, &in) {
		return
	}
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
		if trimmed == "" {
			fail(c, 400, "name не должен быть пустым")
			return
		}
		in.Name = &trimmed
	}
	item, err := database.UpdateEquipment(c.Request.Context(), h.DB, id, in.Name, in.Description, in.Status)
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		fail(c, 404, "оборудование не найдено")
	case err != nil:
		fail(c, 500, "ошибка базы данных")
	default:
		c.JSON(200, item)
	}
}

// parseCatalogFilters разбирает одиночные query-параметры search и status.
// При ошибке отвечает 400 и возвращает ok=false.
func parseCatalogFilters(c *gin.Context) (search, status string, ok bool) {
	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		fail(c, 400, "некорректные параметры запроса")
		return "", "", false
	}
	for k, v := range query {
		if (k != "search" && k != "status") || len(v) != 1 {
			fail(c, 400, "допустимы только одиночные параметры search и status")
			return "", "", false
		}
	}
	search = strings.TrimSpace(query.Get("search"))
	status = query.Get("status")
	if utf8.RuneCountInString(search) > 200 || (status != "" && status != models.Available && status != models.Maintenance) {
		fail(c, 400, "некорректный search или status")
		return "", "", false
	}
	return search, status, true
}
