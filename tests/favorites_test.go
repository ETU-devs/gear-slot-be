package tests

import (
	"fmt"
	"testing"

	"github.com/ETU-devs/gear-slot-be/internal/models"
)

func TestFavorites(t *testing.T) {
	f := setup(t)
	_, tokenA := f.account("fav-a@example.com")
	_, tokenB := f.account("fav-b@example.com")
	item := f.item(models.Available)
	other := f.item(models.Maintenance)

	// Пустое избранное.
	if string(f.request("GET", "/api/favorites", "", tokenA, 200)) != "[]" {
		t.Fatal("ожидался пустой список избранного")
	}

	// Добавление идемпотентно.
	f.request("PUT", fmt.Sprintf("/api/favorites/%d", item.ID), "", tokenA, 204)
	f.request("PUT", fmt.Sprintf("/api/favorites/%d", item.ID), "", tokenA, 204)

	var list []models.Equipment
	mustJSON(t, f.request("GET", "/api/favorites", "", tokenA, 200), &list)
	if len(list) != 1 || list[0].ID != item.ID {
		t.Fatalf("неверное избранное: %+v", list)
	}

	// Чужой список недоступен.
	if string(f.request("GET", "/api/favorites", "", tokenB, 200)) != "[]" {
		t.Fatal("видны чужие избранные")
	}

	// Фильтры совместимы с поиском и статусом.
	f.request("PUT", fmt.Sprintf("/api/favorites/%d", other.ID), "", tokenA, 204)
	mustJSON(t, f.request("GET", "/api/favorites?status=available", "", tokenA, 200), &list)
	if len(list) != 1 || list[0].ID != item.ID {
		t.Fatal("фильтр status не работает")
	}
	mustJSON(t, f.request("GET", "/api/favorites?search=Projector", "", tokenA, 200), &list)
	if len(list) != 2 {
		t.Fatal("поиск по названию не работает")
	}

	// Удаление.
	f.request("DELETE", fmt.Sprintf("/api/favorites/%d", item.ID), "", tokenA, 204)
	mustJSON(t, f.request("GET", "/api/favorites", "", tokenA, 200), &list)
	if len(list) != 1 {
		t.Fatal("удаление из избранного не сработало")
	}

	// 404 на несуществующее оборудование.
	f.request("PUT", "/api/favorites/999999", "", tokenA, 404)

	// Без токена — 401.
	f.request("GET", "/api/favorites", "", "", 401)
}
