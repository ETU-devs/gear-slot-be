package database

import (
	"context"
	"fmt"

	"github.com/ETU-devs/gear-slot-be/migrations"
	"gorm.io/gorm"
)

var versions = []string{"001_init", "002_gear_slot", "003_favorites"}

// Up применяет все новые миграции; down откатывает только последнюю версию.
// Миграции 001 не изменяются: данные прежней предметной области сохраняются.
func Migrate(ctx context.Context, db *gorm.DB, direction string) error {
	if direction != "up" && direction != "down" {
		return fmt.Errorf("используйте up или down")
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(47139021)").Error; err != nil {
			return err
		}
		if err := tx.Exec("CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY)").Error; err != nil {
			return err
		}
		var applied []int
		if err := tx.Table("schema_migrations").Order("version").Pluck("version", &applied).Error; err != nil {
			return err
		}
		for i, v := range applied {
			if v != i+1 || v > len(versions) {
				return fmt.Errorf("неизвестная или непоследовательная версия миграций")
			}
		}
		if direction == "down" {
			if len(applied) == 0 {
				return nil
			}
			v := applied[len(applied)-1]
			return applyMigration(tx, v, "down")
		}
		for v := len(applied) + 1; v <= len(versions); v++ {
			if err := applyMigration(tx, v, "up"); err != nil {
				return err
			}
		}
		return nil
	})
}

func applyMigration(tx *gorm.DB, version int, direction string) error {
	body, err := migrations.Files.ReadFile(versions[version-1] + "." + direction + ".sql")
	if err != nil {
		return err
	}
	if err = tx.Exec(string(body)).Error; err != nil {
		return err
	}
	if direction == "up" {
		return tx.Exec("INSERT INTO schema_migrations(version) VALUES (?)", version).Error
	}
	return tx.Exec("DELETE FROM schema_migrations WHERE version = ?", version).Error
}
