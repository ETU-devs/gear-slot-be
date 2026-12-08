package tests

import (
	"fmt"
	"testing"

	"github.com/ETU-devs/gear-slot-be/internal/models"
)

func TestUpdateEquipment(t *testing.T) {
	f := setup(t)
	admin, adminToken := f.account("admin-upd@example.com")
	_, userToken := f.account("user-upd@example.com")
	item := f.item(models.Available)

	// Назначаем админа.
	if err := f.db.Model(&models.User{}).Where("id = ?", admin.ID).Update("role", models.RoleAdmin).Error; err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/equipment/%d", item.ID)

	// 1. Обычный пользователь → 403.
	f.request("PATCH", path, `{"name":"Hacked"}`, userToken, 403)

	// 2. Невалидный статус → 400.
	f.request("PATCH", path, `{"status":"broken"}`, adminToken, 400)

	// 3. Пустое имя → 400.
	f.request("PATCH", path, `{"name":"   "}`, adminToken, 400)

	// 4. Админ меняет поля → 200, БД обновлена.
	var updated models.Equipment
	mustJSON(t, f.request("PATCH", path,
		`{"name":"New Name","description":"New Desc","status":"maintenance"}`, adminToken, 200), &updated)
	if updated.Name != "New Name" || updated.Description != "New Desc" || updated.Status != models.Maintenance {
		t.Fatalf("неверные данные после обновления: %+v", updated)
	}
	var stored models.Equipment
	if err := f.db.First(&stored, item.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Name != "New Name" || stored.Status != models.Maintenance {
		t.Fatal("изменения не сохранены в БД")
	}

	// 5. maintenance запрещает новые брони, но не удаляет существующие.
	f.request("POST", "/api/bookings",
		fmt.Sprintf(`{"equipment_id":%d,"start_time":"2030-03-01T10:00:00Z","end_time":"2030-03-01T11:00:00Z"}`, item.ID),
		userToken, 409)

	// Создаём бронь до перевода в maintenance (на другом оборудовании), затем переводим и проверяем, что она на месте.
	other := f.item(models.Available)
	f.request("POST", "/api/bookings",
		fmt.Sprintf(`{"equipment_id":%d,"start_time":"2030-03-02T10:00:00Z","end_time":"2030-03-02T11:00:00Z"}`, other.ID),
		userToken, 201)
	if err := f.db.Model(&models.Equipment{}).Where("id = ?", other.ID).Update("status", models.Maintenance).Error; err != nil {
		t.Fatal(err)
	}
	var list []models.Booking
	mustJSON(t, f.request("GET", "/api/bookings", "", userToken, 200), &list)
	if len(list) != 1 {
		t.Fatalf("существующая бронь пропала после maintenance: %d", len(list))
	}
}
