package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/ETU-devs/gear-slot-be/internal/database"
)

func main() {
	if os.Getenv("DATABASE_URL") == "" {
		log.Fatal("задайте DATABASE_URL")
	}
	db, err := database.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("не удалось подключиться к PostgreSQL")
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := database.Seed(ctx, db); err != nil {
		log.Fatal("seed не выполнен: проверьте миграции и права БД")
	}
	log.Print("seed выполнен")
}
