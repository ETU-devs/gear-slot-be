// Назначение администратора доступно только оператору с доступом к DATABASE_URL.
package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/ETU-devs/gear-slot-be/internal/database"
	"github.com/ETU-devs/gear-slot-be/internal/models"
)

func main() {
	if len(os.Args) != 2 || os.Getenv("DATABASE_URL") == "" {
		log.Fatal("использование: go run ./cmd/admin email (требуется DATABASE_URL)")
	}
	db, err := database.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("не удалось подключиться к PostgreSQL")
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r := db.WithContext(ctx).Model(&models.User{}).Where("email = ?", strings.ToLower(os.Args[1])).Update("role", models.RoleAdmin)
	if r.Error != nil {
		log.Fatal("не удалось назначить роль")
	}
	if r.RowsAffected == 0 {
		log.Fatal("пользователь не найден: сначала зарегистрируйтесь")
	}
	log.Print("роль admin назначена")
}
