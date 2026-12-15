package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/ETU-devs/gear-slot-be/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrUnavailable = errors.New("оборудование находится на обслуживании")
	ErrConflict    = errors.New("оборудование уже забронировано на выбранный интервал")
	ErrForbidden   = errors.New("нет прав на изменение этой записи")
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

// RescheduleBooking атомарно проверяет владельца и пересечения и переносит бронь.
// Блокировка строки оборудования — та же точка сериализации, что в CreateBooking.
func RescheduleBooking(ctx context.Context, db *gorm.DB, id, userID uint64, start, end time.Time) (models.Booking, error) {
	var result models.Booking
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Загружаем бронь и проверяем владельца.
		var b models.Booking
		if err := tx.First(&b, id).Error; err != nil {
			return err // gorm.ErrRecordNotFound -> 404
		}
		if b.UserID != userID {
			return ErrForbidden
		}

		// 2. Блокируем строку оборудования: та же сериализация, что в CreateBooking.
		var item models.Equipment
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, b.EquipmentID).Error; err != nil {
			return err
		}
		if item.Status != models.Available {
			return ErrUnavailable
		}

		// 3. Проверка пересечений, исключая текущую бронь.
		var count int64
		if err := tx.Model(&models.Booking{}).
			Where("equipment_id = ? AND id <> ? AND start_time < ? AND end_time > ?",
				b.EquipmentID, b.ID, end, start).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrConflict
		}

		// 4. Обновляем только после всех проверок — транзакция закоммитится целиком.
		if err := tx.Model(&b).Updates(map[string]any{
			"start_time": start.UTC(),
			"end_time":   end.UTC(),
		}).Error; err != nil {
			return err
		}
		result = b
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return models.Booking{}, err
	}
	return result, nil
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
	err := db.WithContext(ctx).Preload("Equipment").
		Where("user_id = ?", userID).Order("start_time ASC").Find(&result).Error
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

type BookingFilter struct {
	Search string
	From   *time.Time
	To     *time.Time
}

func ListBookingsFiltered(ctx context.Context, db *gorm.DB, userID uint64, f BookingFilter) ([]models.Booking, error) {
	result := make([]models.Booking, 0)
	q := db.WithContext(ctx).Where("user_id = ?", userID)
	if f.Search != "" {
		escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Search)
		q = q.Joins("JOIN equipment ON equipment.id = bookings.equipment_id").
			Where("equipment.name ILIKE ?", "%"+escaped+"%")
	}
	if f.From != nil {
		q = q.Where("bookings.end_time > ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("bookings.start_time < ?", *f.To)
	}
	err := q.Preload("Equipment").Order("bookings.start_time ASC").Find(&result).Error
	return result, err
}
