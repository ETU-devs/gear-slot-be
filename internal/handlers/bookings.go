package handlers

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ETU-devs/gear-slot-be/internal/database"
	"github.com/ETU-devs/gear-slot-be/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func bookingError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		fail(c, 404, "оборудование или бронирование не найдено")
	case errors.Is(err, database.ErrForbidden):
		fail(c, 403, err.Error())
	case errors.Is(err, database.ErrConflict), errors.Is(err, database.ErrUnavailable):
		fail(c, 409, err.Error())
	default:
		fail(c, 500, "ошибка базы данных")
	}
}

// validInterval проверяет порядок и точность времени, совместимые с PostgreSQL.
func validInterval(start, end time.Time) bool {
	return start.Before(end) &&
		start.Year() >= 1 && end.Year() <= 9999 &&
		start.Nanosecond()%1000 == 0 && end.Nanosecond()%1000 == 0
}
func (h Handler) CreateBooking(c *gin.Context) {
	var in struct {
		EquipmentID uint64    `json:"equipment_id" binding:"required,min=1,max=9223372036854775807"`
		StartTime   time.Time `json:"start_time" binding:"required"`
		EndTime     time.Time `json:"end_time" binding:"required"`
	}
	if !decode(c, &in) {
		return
	}
	// PostgreSQL хранит микросекунды: отклоняем потерю точности, а не меняем интервал молча.
	if !validInterval(in.StartTime, in.EndTime) {
		fail(c, 400, "start_time должен быть раньше end_time; точность — до микросекунд")
		return
	}
	b := models.Booking{UserID: userID(c), EquipmentID: in.EquipmentID, StartTime: in.StartTime.UTC(), EndTime: in.EndTime.UTC()}
	if err := database.CreateBooking(c.Request.Context(), h.DB, &b); err != nil {
		bookingError(c, err)
		return
	}
	c.JSON(201, b)
}
func (h Handler) UpdateBooking(c *gin.Context) {
	id, ok := pathID(c, "некорректный ID")
	if !ok {
		return
	}
	var in struct {
		StartTime time.Time `json:"start_time" binding:"required"`
		EndTime   time.Time `json:"end_time" binding:"required"`
	}
	if !decode(c, &in) {
		return
	}
	if !validInterval(in.StartTime, in.EndTime) {
		fail(c, 400, "start_time должен быть раньше end_time; точность — до микросекунд")
		return
	}
	b, err := database.RescheduleBooking(c.Request.Context(), h.DB, id, userID(c), in.StartTime, in.EndTime)
	if err != nil {
		bookingError(c, err)
		return
	}
	c.JSON(200, b)
}
func (h Handler) ListBookings(c *gin.Context) {
	search := strings.TrimSpace(c.Query("search"))
	if utf8.RuneCountInString(search) > 200 {
		fail(c, 400, "некорректный search")
		return
	}
	var from, to *time.Time
	if v := c.Query("from"); v != "" {
		t, ok := parseAvailabilityTime(v)
		if !ok {
			fail(c, 400, "некорректный from")
			return
		}
		from = &t
	}
	if v := c.Query("to"); v != "" {
		t, ok := parseAvailabilityTime(v)
		if !ok {
			fail(c, 400, "некорректный to")
			return
		}
		to = &t
	}
	if from != nil && to != nil && !from.Before(*to) {
		fail(c, 400, "from должен быть раньше to")
		return
	}
	result, err := database.ListBookingsFiltered(c.Request.Context(), h.DB, userID(c), database.BookingFilter{
		Search: search, From: from, To: to,
	})
	if err != nil {
		bookingError(c, err)
		return
	}
	c.JSON(200, result)
}
func (h Handler) GetBooking(c *gin.Context) {
	id, ok := pathID(c, "некорректный ID")
	if !ok {
		return
	}
	b, err := database.OwnBooking(c.Request.Context(), h.DB, id, userID(c))
	if err != nil {
		bookingError(c, err)
		return
	}
	c.JSON(200, b)
}
func (h Handler) DeleteBooking(c *gin.Context) {
	id, ok := pathID(c, "некорректный ID")
	if !ok {
		return
	}
	if err := database.CancelBooking(c.Request.Context(), h.DB, id, userID(c)); err != nil {
		bookingError(c, err)
		return
	}
	c.Status(204)
}
