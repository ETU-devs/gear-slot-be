package database

import (
	"context"

	"github.com/ETU-devs/gear-slot-be/seeds"
	"gorm.io/gorm"
)

func Seed(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Exec(seeds.EquipmentSQL).Error
}
