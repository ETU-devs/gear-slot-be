package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/ETU-devs/gear-slot-be/internal/database"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		log.Fatal("использование: go run ./cmd/migrate up|down (down удаляет данные!)")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("задайте DATABASE_URL")
	}
	db, err := database.Open(dsn)
	if err != nil {
		log.Fatal("не удалось подключиться к PostgreSQL")
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = database.Migrate(ctx, db, os.Args[1]); err != nil {
		log.Fatal("ошибка миграции; проверьте состояние и права БД")
	}
	log.Print("миграция выполнена")
}
