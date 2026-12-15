package tests

import (
	"testing"

	"github.com/ETU-devs/gear-slot-be/internal/models"
)

func TestBookingsFilter(t *testing.T) {
	f := setup(t)
	_, tokenA := f.account("filter-a@example.com")
	_, tokenB := f.account("filter-b@example.com")
	item := f.item(models.Available)
	other := f.item(models.Available)

	// A: две брони на item в разные даты. B: одна бронь на other — чтобы не конфликтовать с A.
	f.request("POST", "/api/bookings", bookingBody(item.ID, "2030-09-01T10:00:00Z", "2030-09-01T11:00:00Z"), tokenA, 201)
	f.request("POST", "/api/bookings", bookingBody(item.ID, "2030-09-15T10:00:00Z", "2030-09-15T11:00:00Z"), tokenA, 201)
	f.request("POST", "/api/bookings", bookingBody(other.ID, "2030-09-01T10:00:00Z", "2030-09-01T11:00:00Z"), tokenB, 201)

	// Без фильтров — прежнее поведение: все свои брони, сортировка по start_time.
	var list []models.Booking
	mustJSON(t, f.request("GET", "/api/bookings", "", tokenA, 200), &list)
	if len(list) != 2 {
		t.Fatalf("ожидалось 2 брони, получено %d", len(list))
	}
	if list[0].StartTime.After(list[1].StartTime) {
		t.Fatal("список не отсортирован по start_time")
	}

	// Поиск по названию оборудования: оба item называются Projector (f.item).
	mustJSON(t, f.request("GET", "/api/bookings?search=Projector", "", tokenA, 200), &list)
	if len(list) != 2 {
		t.Fatalf("поиск не вернул брони: %d", len(list))
	}
	mustJSON(t, f.request("GET", "/api/bookings?search=nonexistent", "", tokenA, 200), &list)
	if len(list) != 0 {
		t.Fatalf("поиск вернул лишнее: %d", len(list))
	}

	// Период: только сентябрь 1–10 — попадает первая бронь A.
	mustJSON(t, f.request("GET", "/api/bookings?from=2030-09-01T00:00:00Z&to=2030-09-10T00:00:00Z", "", tokenA, 200), &list)
	if len(list) != 1 {
		t.Fatalf("фильтр периода: ожидалась 1, получено %d", len(list))
	}

	// Пересечение интервалов: бронь 10:00–11:00 должна попадать в [10:30, 12:00).
	mustJSON(t, f.request("GET", "/api/bookings?from=2030-09-01T10:30:00Z&to=2030-09-01T12:00:00Z", "", tokenA, 200), &list)
	if len(list) != 1 {
		t.Fatalf("пересечение интервалов: ожидалась 1, получено %d", len(list))
	}

	// Чужие брони не видны: B видит только свою на other.
	mustJSON(t, f.request("GET", "/api/bookings?search=Projector", "", tokenB, 200), &list)
	if len(list) != 1 {
		t.Fatalf("B должен видеть только свою бронь: %d", len(list))
	}

	// Невалидные параметры → 400.
	f.request("GET", "/api/bookings?from=invalid", "", tokenA, 400)
	f.request("GET", "/api/bookings?from=2030-09-10T00:00:00Z&to=2030-09-01T00:00:00Z", "", tokenA, 400)

	// Без токена → 401.
	f.request("GET", "/api/bookings?search=Projector", "", "", 401)
}
