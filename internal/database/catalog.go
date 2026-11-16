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

func AddEquipment(ctx context.Context, db *gorm.DB, item *models.Equipment) error {
	return db.WithContext(ctx).Create(item).Error
}
