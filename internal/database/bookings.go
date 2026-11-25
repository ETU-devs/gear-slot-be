package database

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ETU-devs/gear-slot-be/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrUnavailable = errors.New("оборудование находится на обслуживании")
	ErrConflict    = errors.New("оборудование уже забронировано на выбранный интервал")
)

func CreateBooking(ctx context.Context, db *gorm.DB, b *models.Booking) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item models.Equipment
		// Все создания брони одного предмета проходят через одну строковую блокировку.
		// После ожидания READ COMMITTED видит брони, зафиксированные предыдущим запросом.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, b.EquipmentID).Error; err != nil {
			return err
		}
		if item.Status != models.Available {
			return ErrUnavailable
		}
		var count int64
		if err := tx.Model(&models.Booking{}).Where("equipment_id = ? AND start_time < ? AND end_time > ?", b.EquipmentID, b.EndTime, b.StartTime).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrConflict
		}
		return tx.Create(b).Error
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
}

type BusyInterval struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

func ListBusyIntervals(ctx context.Context, db *gorm.DB, equipmentID uint64, from, to time.Time) ([]BusyInterval, error) {
	// Брони хранятся с точностью до микросекунд. Для строгих сравнений с ними
	// округление from вниз и to вверх сохраняет точные границы пересечения.
	fromFloor := from.Truncate(time.Microsecond)
	toCeil := to.Truncate(time.Microsecond)
	if toCeil.Before(to) {
		toCeil = toCeil.Add(time.Microsecond)
	}

	intervals := make([]BusyInterval, 0)
	err := db.WithContext(ctx).Model(&models.Booking{}).
		Select("start_time", "end_time").
		Where("equipment_id = ? AND start_time < ? AND end_time > ?", equipmentID, toCeil, fromFloor).
		Order("start_time ASC").Find(&intervals).Error
	if err != nil {
		return nil, err
	}
	for i := range intervals {
		intervals[i].StartTime = intervals[i].StartTime.UTC()
		intervals[i].EndTime = intervals[i].EndTime.UTC()
	}
	return intervals, nil
}

func ListBookings(ctx context.Context, db *gorm.DB, userID uint64) ([]models.Booking, error) {
	result := make([]models.Booking, 0)
	err := db.WithContext(ctx).Where("user_id = ?", userID).Order("id ASC").Find(&result).Error
	return result, err
}
func OwnBooking(ctx context.Context, db *gorm.DB, id, userID uint64) (models.Booking, error) {
	var b models.Booking
	err := db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&b).Error
	return b, err
}
func CancelBooking(ctx context.Context, db *gorm.DB, id, userID uint64) error {
	// Физическое удаление — согласованная отмена для MVP без журнала истории.
	r := db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&models.Booking{})
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
