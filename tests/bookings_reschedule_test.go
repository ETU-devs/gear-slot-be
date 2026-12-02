package tests

import (
	"fmt"
	"sync"
	"testing"

	"github.com/ETU-devs/gear-slot-be/internal/models"
)

func rescheduleBody(start, end string) string {
	return fmt.Sprintf(`{"start_time":%q,"end_time":%q}`, start, end)
}

func TestRescheduleBooking(t *testing.T) {
	f := setup(t)
	owner, ownerToken := f.account("reschedule-owner@example.com")
	_, otherToken := f.account("reschedule-other@example.com")
	item := f.item(models.Available)

	const day = "2030-01-01T"
	// Исходная бронь владельца: 10:00–12:00.
	var b models.Booking
	mustJSON(t, f.request("POST", "/api/bookings",
		bookingBody(item.ID, day+"10:00:00Z", day+"12:00:00Z"), ownerToken, 201), &b)
	path := fmt.Sprintf("/api/bookings/%d", b.ID)

	// 1. Владелец переносит на свободный слот → 200, новые времена в ответе.
	var moved models.Booking
	mustJSON(t, f.request("PATCH", path,
		rescheduleBody(day+"13:00:00Z", day+"14:00:00Z"), ownerToken, 200), &moved)
	if moved.ID != b.ID || moved.UserID != owner.ID || moved.EquipmentID != item.ID {
		t.Fatalf("неверная бронь после переноса: %+v", moved)
	}
	if moved.StartTime.Format("2006-01-02T15:04:05Z") != day+"13:00:00Z" ||
		moved.EndTime.Format("2006-01-02T15:04:05Z") != day+"14:00:00Z" {
		t.Fatalf("времена не обновились: %+v", moved)
	}
	var stored models.Booking
	if err := f.db.First(&stored, b.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !stored.StartTime.Equal(moved.StartTime) || !stored.EndTime.Equal(moved.EndTime) {
		t.Fatal("перенос не зафиксирован в БД")
	}

	// 2. Конфликт → 409, исходная запись сохраняется.
	f.request("POST", "/api/bookings",
		bookingBody(item.ID, day+"15:00:00Z", day+"16:00:00Z"), otherToken, 201)
	before := stored
	f.request("PATCH", path,
		rescheduleBody(day+"15:30:00Z", day+"16:30:00Z"), ownerToken, 409)
	if err := f.db.First(&stored, b.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !stored.StartTime.Equal(before.StartTime) || !stored.EndTime.Equal(before.EndTime) {
		t.Fatalf("исходная бронь изменилась при 409: было %+v, стало %+v", before, stored)
	}

	// 3. Чужой пользователь → 403.
	f.request("PATCH", path,
		rescheduleBody(day+"17:00:00Z", day+"18:00:00Z"), otherToken, 403)

	// 4. Невалидные интервалы → 400.
	for _, body := range []string{
		rescheduleBody(day+"10:00:00Z", day+"10:00:00Z"),
		rescheduleBody(day+"11:00:00Z", day+"10:00:00Z"),
		rescheduleBody(day+"10:00:00.0000001Z", day+"11:00:00Z"),
	} {
		f.request("PATCH", path, body, ownerToken, 400)
	}

	// 5. Несуществующая бронь → 404. Невалидный ID → 400.
	f.request("PATCH", "/api/bookings/999999",
		rescheduleBody(day+"10:00:00Z", day+"11:00:00Z"), ownerToken, 404)
	for _, id := range []string{"abc", "0", "-1", "9223372036854775808"} {
		f.request("PATCH", "/api/bookings/"+id,
			rescheduleBody(day+"10:00:00Z", day+"11:00:00Z"), ownerToken, 400)
	}

	// 7. Оборудование переведено в maintenance → перенос невозможен (409).
	if err := f.db.Model(&models.Equipment{}).Where("id = ?", item.ID).
		Update("status", models.Maintenance).Error; err != nil {
		t.Fatal(err)
	}
	f.request("PATCH", path,
		rescheduleBody(day+"18:00:00Z", day+"19:00:00Z"), ownerToken, 409)

	// Существующая бронь не пострадала от перевода в maintenance.
	if err := f.db.First(&stored, b.ID).Error; err != nil {
		t.Fatal("бронь пропала после maintenance")
	}
}
func TestConcurrentRescheduleAndCreate(t *testing.T) {
	f := setup(t)
	_, ownerToken := f.account("conc-resch-owner@example.com")
	_, otherToken := f.account("conc-resch-other@example.com")
	item := f.item(models.Available)

	const day = "2030-01-01T"
	var b models.Booking
	mustJSON(t, f.request("POST", "/api/bookings",
		bookingBody(item.ID, day+"10:00:00Z", day+"11:00:00Z"), ownerToken, 201), &b)
	path := fmt.Sprintf("/api/bookings/%d", b.ID)

	const n = 10
	start := make(chan struct{})
	codes := make(chan int, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if i%2 == 0 {
				// Перенос текущей брони на общий слот 12:00–13:00.
				codes <- f.call("PATCH", path,
					fmt.Sprintf(`{"start_time":%q,"end_time":%q}`,
						day+"12:00:00Z", day+"13:00:00Z"), ownerToken).Code
			} else {
				// Создание новой брони на тот же слот другим пользователем.
				codes <- f.call("POST", "/api/bookings",
					bookingBody(item.ID, day+"12:00:00Z", day+"13:00:00Z"), otherToken).Code
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(codes)

	// Успешен хотя бы один PATCH (перенос), все POST-ы должны получить 409.
	successes, conflicts := 0, 0
	for code := range codes {
		switch code {
		case 200, 201:
			successes++
		case 409:
			conflicts++
		default:
			t.Fatalf("неожиданный статус %d", code)
		}
	}
	if successes < 1 || conflicts != n-successes {
		t.Fatalf("успешных %d, конфликтов %d", successes, conflicts)
	}

	var count int64
	if err := f.db.Model(&models.Booking{}).
		Where("equipment_id = ? AND start_time < ? AND end_time > ?",
			item.ID, day+"13:00:00Z", day+"12:00:00Z").
		Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("на слот 12:00–13:00 в БД %d броней, ожидалась 1", count)
	}
}
