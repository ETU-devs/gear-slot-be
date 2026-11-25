package handlers

import (
	"errors"
	"time"

	"github.com/ETU-devs/gear-slot-be/internal/database"
	"github.com/ETU-devs/gear-slot-be/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func bookingError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		fail(c, 404, "оборудование или бронирование не найдено")
	case errors.Is(err, database.ErrConflict), errors.Is(err, database.ErrUnavailable):
		fail(c, 409, err.Error())
	default:
		fail(c, 500, "ошибка базы данных")
	}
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
	if !in.StartTime.Before(in.EndTime) || in.StartTime.Year() < 1 || in.EndTime.Year() > 9999 || in.StartTime.Nanosecond()%1000 != 0 || in.EndTime.Nanosecond()%1000 != 0 {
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
func (h Handler) ListBookings(c *gin.Context) {
	result, err := database.ListBookings(c.Request.Context(), h.DB, userID(c))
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
