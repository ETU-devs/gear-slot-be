package database

import (
	"context"
	"strings"

	"github.com/ETU-devs/gear-slot-be/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AddFavorite идемпотентно добавляет оборудование в избранное пользователя.
func AddFavorite(ctx context.Context, db *gorm.DB, userID, equipmentID uint64) error {
	// Проверяем, что оборудование существует.
	var count int64
	if err := db.WithContext(ctx).Model(&models.Equipment{}).
		Where("id = ?", equipmentID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrRecordNotFound
	}
	fav := models.Favorite{UserID: userID, EquipmentID: equipmentID}
	return db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&fav).Error
}

// RemoveFavorite удаляет оборудование из избранного; отсутствие записи — не ошибка.
func RemoveFavorite(ctx context.Context, db *gorm.DB, userID, equipmentID uint64) error {
	return db.WithContext(ctx).
		Where("user_id = ? AND equipment_id = ?", userID, equipmentID).
		Delete(&models.Favorite{}).Error
}

// ListFavoriteIDs возвращает ID избранного оборудования пользователя.
func ListFavoriteIDs(ctx context.Context, db *gorm.DB, userID uint64) ([]uint64, error) {
	result := make([]uint64, 0)
	err := db.WithContext(ctx).Model(&models.Favorite{}).
		Where("user_id = ?", userID).Order("equipment_id ASC").
		Pluck("equipment_id", &result).Error
	return result, err
}

// ListFavorites возвращает оборудование из избранного пользователя с учётом поиска и статуса.
func ListFavorites(ctx context.Context, db *gorm.DB, userID uint64, search, status string) ([]models.Equipment, error) {
	result := make([]models.Equipment, 0)
	q := db.WithContext(ctx).
		Joins("JOIN favorites f ON f.equipment_id = equipment.id AND f.user_id = ?", userID)
	if search != "" {
		escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search)
		q = q.Where("equipment.name ILIKE ?", "%"+escaped+"%")
	}
	if status != "" {
		q = q.Where("equipment.status = ?", status)
	}
	err := q.Order("equipment.id ASC").Find(&result).Error
	return result, err
}
