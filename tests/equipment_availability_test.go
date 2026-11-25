package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"testing"

	"github.com/ETU-devs/gear-slot-be/internal/models"
)

func TestEquipmentAvailability(t *testing.T) {
	f := setup(t)
	_, ownerToken := f.account("availability-owner@example.com")
	viewer, viewerToken := f.account("availability-viewer@example.com")
	item := f.item(models.Available)
	otherItem := f.item(models.Available)
	path := fmt.Sprintf("/api/equipment/%d/availability", item.ID)

	const day = "2020-12-01T"
	early := [2]string{day + "09:00:00Z", day + "11:00:00Z"}
	late := [2]string{day + "14:00:00Z", day + "16:30:00Z"}
	for _, interval := range [][2]string{late, early} {
		f.request("POST", "/api/bookings", bookingBody(item.ID, interval[0], interval[1]), ownerToken, 201)
	}
	f.request("POST", "/api/bookings", bookingBody(otherItem.ID, day+"12:00:00Z", day+"13:00:00Z"), ownerToken, 201)

	requestPath := func(from, to string) string {
		return path + "?" + url.Values{"from": {from}, "to": {to}}.Encode()
	}
	check := func(from, to, wantFrom, wantTo string, want ...[2]string) {
		t.Helper()
		var result struct {
			EquipmentID   uint64 `json:"equipment_id"`
			From          string `json:"from"`
			To            string `json:"to"`
			BusyIntervals []struct {
				Start string `json:"start_time"`
				End   string `json:"end_time"`
			} `json:"busy_intervals"`
		}
		body := f.request("GET", requestPath(from, to), "", viewerToken, 200)
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&result); err != nil {
			t.Fatalf("неверный формат ответа: %v", err)
		}
		if result.EquipmentID != item.ID || result.From != wantFrom || result.To != wantTo ||
			result.BusyIntervals == nil || len(result.BusyIntervals) != len(want) {
			t.Fatalf("неверный результат для [%s, %s): %s", from, to, body)
		}
		for i, interval := range want {
			if got := result.BusyIntervals[i]; got.Start != interval[0] || got.End != interval[1] {
				t.Fatalf("интервал %d: получено %+v, ожидалось %v", i, got, interval)
			}
		}
	}

	// Оба пересечения частичные. Брони созданы в обратном порядке и принадлежат другому пользователю.
	check(day+"13:00:00+03:00", day+"11:00:00-04:00", day+"10:00:00Z", day+"15:00:00Z", early, late)
	check(early[1], late[0], early[1], late[0])
	check(day+"17:00:00Z", day+"18:00:00Z", day+"17:00:00Z", day+"18:00:00Z")
	check(late[0], day+"14:00:00.000000001Z", late[0], day+"14:00:00.000000001Z", late)
	check(day+"10:59:59.999999999Z", early[1], day+"10:59:59.999999999Z", early[1], early)

	var cancelled models.Booking
	mustJSON(t, f.request("POST", "/api/bookings", bookingBody(item.ID, day+"12:00:00Z", day+"13:00:00Z"), ownerToken, 201), &cancelled)
	check(early[1], late[0], early[1], late[0], [2]string{day + "12:00:00Z", day + "13:00:00Z"})
	f.request("DELETE", fmt.Sprintf("/api/bookings/%d", cancelled.ID), "", ownerToken, 204)
	check(early[1], late[0], early[1], late[0])

	if err := f.db.Model(&models.Equipment{}).Where("id = ?", item.ID).Update("status", models.Maintenance).Error; err != nil {
		t.Fatal(err)
	}
	if err := f.db.Model(&models.User{}).Where("id = ?", viewer.ID).Update("role", models.RoleAdmin).Error; err != nil {
		t.Fatal(err)
	}
	check(early[0], late[1], early[0], late[1], early, late)

	validQuery := "?" + url.Values{"from": {early[0]}, "to": {late[1]}}.Encode()
	f.request("GET", path+validQuery, "", "", 401)
	f.request("GET", path+validQuery, "", "garbage", 401)
	f.request("GET", "/api/equipment/999999/availability"+validQuery, "", viewerToken, 404)
	for _, id := range []string{"abc", "0", "-1", "9223372036854775808"} {
		f.request("GET", "/api/equipment/"+id+"/availability"+validQuery, "", viewerToken, 400)
	}
	for _, badQuery := range []string{
		"", "?from=" + early[0], "?to=" + late[1],
		validQuery + "&from=" + early[0], validQuery + "&extra=1", validQuery + "&to=%ZZ",
	} {
		f.request("GET", path+badQuery, "", viewerToken, 400)
	}
	for _, bounds := range [][2]string{
		{"", late[1]}, {"invalid", late[1]}, {early[0], day + "16:30:00"},
		{early[0], day + "16:30:00+24:00"}, {early[0], day + "16:30:00,1Z"},
		{early[0], day + "12:00:00+03:00"}, {late[1], early[0]},
	} {
		f.request("GET", requestPath(bounds[0], bounds[1]), "", viewerToken, 400)
	}

	// Имитируем ошибку чтения броней в изолированной тестовой схеме.
	if err := f.db.Exec("ALTER TABLE bookings RENAME TO bookings_unavailable").Error; err != nil {
		t.Fatal(err)
	}
	if body := f.request("GET", path+validQuery, "", viewerToken, 500); string(body) != `{"error":"ошибка базы данных"}` {
		t.Fatalf("неверный ответ при ошибке базы данных: %s", body)
	}
}
