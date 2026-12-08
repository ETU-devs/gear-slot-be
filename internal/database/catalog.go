package database

import (
	"context"
	"strings"

	"github.com/ETU-devs/gear-slot-be/internal/models"
	"gorm.io/gorm"
)

func ListEquipment(ctx context.Context, db *gorm.DB, search, status string) ([]models.Equipment, error) {
	result := make([]models.Equipment, 0)
	q := db.WithContext(ctx)
	if search != "" {
		// Пользователь вводит подстроку, а не SQL-шаблон с % и _.
		escaped := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(search)
		q = q.Where("name ILIKE ?", "%"+escaped+"%")
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Order("id ASC").Find(&result).Error
	return result, err
}

func EquipmentByID(ctx context.Context, db *gorm.DB, id uint64) (models.Equipment, error) {
	var item models.Equipment
	err := db.WithContext(ctx).First(&item, id).Error
	return item, err
}

func AddEquipment(ctx context.Context, db *gorm.DB, item *models.Equipment) error {
	return db.WithContext(ctx).Create(item).Error
}

// UpdateEquipment обновляет переданные поля; nil-поля не трогаются.
func UpdateEquipment(ctx context.Context, db *gorm.DB, id uint64, name, description, status *string) (models.Equipment, error) {
	var item models.Equipment
	if err := db.WithContext(ctx).First(&item, id).Error; err != nil {
		return models.Equipment{}, err
	}
	updates := map[string]any{}
	if name != nil {
		updates["name"] = *name
	}
	if description != nil {
		updates["description"] = *description
	}
	if status != nil {
		updates["status"] = *status
	}
	if len(updates) > 0 {
		if err := db.WithContext(ctx).Model(&item).Updates(updates).Error; err != nil {
			return models.Equipment{}, err
		}
	}
	return item, nil
}
