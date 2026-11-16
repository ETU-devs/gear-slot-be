package database

import (
	"context"

	"github.com/ETU-devs/gear-slot-be/internal/models"
	"gorm.io/gorm"
)

func CreateUser(ctx context.Context, db *gorm.DB, u *models.User) error {
	return db.WithContext(ctx).Create(u).Error
}
func UserByEmail(ctx context.Context, db *gorm.DB, email string) (models.User, error) {
	var u models.User
	err := db.WithContext(ctx).Where("email = ?", email).First(&u).Error
	return u, err
}
func UserByID(ctx context.Context, db *gorm.DB, id uint64) (models.User, error) {
	var u models.User
	err := db.WithContext(ctx).First(&u, id).Error
	return u, err
}
func CreateSession(ctx context.Context, db *gorm.DB, s *models.Session) error {
	return db.WithContext(ctx).Create(s).Error
}
func DeleteSession(ctx context.Context, db *gorm.DB, id string) error {
	return db.WithContext(ctx).Where("id = ?", id).Delete(&models.Session{}).Error
}
