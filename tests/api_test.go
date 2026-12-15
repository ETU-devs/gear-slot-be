package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ETU-devs/gear-slot-be/internal/auth"
	"github.com/ETU-devs/gear-slot-be/internal/database"
	"github.com/ETU-devs/gear-slot-be/internal/models"
	"github.com/ETU-devs/gear-slot-be/internal/routes"
	"github.com/ETU-devs/gear-slot-be/migrations"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type fixture struct {
	t      *testing.T
	db     *gorm.DB
	router http.Handler
	tokens auth.Tokens
}

// Только отдельная база *_test, дополнительно каждый тест изолируется своей схемой.
func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		if os.Getenv("REQUIRE_DATABASE_TESTS") == "1" {
			t.Fatal("обязателен TEST_DATABASE_URL")
		}
		t.Skip("задайте TEST_DATABASE_URL для PostgreSQL")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || !strings.HasSuffix(u.Path, "_test") {
		t.Fatal("нужен URL отдельной базы *_test")
	}
	admin, err := database.Open(dsn)
	if err != nil {
		t.Fatal("подключение к тестовой БД не установлено")
	}
	adminSQL, _ := admin.DB()
	t.Cleanup(func() { _ = adminSQL.Close() })
	schema := fmt.Sprintf("api_test_%d", time.Now().UnixNano())
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := admin.Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
			t.Error(err)
		}
	})
	q := u.Query()
	q.Set("search_path", schema)
	q.Set("timezone", "UTC")
	u.RawQuery = q.Encode()
	db, err := database.Open(u.String())
	if err != nil {
		t.Fatal("подключение к тестовой схеме не установлено")
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })
	return db
}
func setup(t *testing.T) *fixture {
	t.Helper()
	db := testDB(t)
	if err := database.Migrate(context.Background(), db, "up"); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	tokens := auth.Tokens{Secret: strings.Repeat("s", 32), TTL: time.Hour}
	return &fixture{t: t, db: db, router: routes.New(db, tokens), tokens: tokens}
}
func (f *fixture) call(method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	return w
}
func (f *fixture) request(method, path, body, token string, status int) []byte {
	f.t.Helper()
	w := f.call(method, path, body, token)
	if w.Code != status {
		f.t.Fatalf("%s %s: статус %d, ожидался %d; %s", method, path, w.Code, status, w.Body.String())
	}
	if bytes.Contains(w.Body.Bytes(), []byte(`"password`)) || bytes.Contains(w.Body.Bytes(), []byte("$2a$")) {
		f.t.Fatal("утечка пароля или хеша")
	}
	return w.Body.Bytes()
}
func (f *fixture) account(email string) (models.User, string) {
	f.t.Helper()
	body := fmt.Sprintf(`{"email":%q,"password":"password123"}`, email)
	var user models.User
	mustJSON(f.t, f.request("POST", "/api/auth/register", body, "", 201), &user)
	return user, f.login(body)
}
func (f *fixture) login(body string) string {
	f.t.Helper()
	var result struct {
		Token string `json:"access_token"`
	}
	mustJSON(f.t, f.request("POST", "/api/auth/login", body, "", 200), &result)
	if result.Token == "" {
		f.t.Fatal("пустой токен")
	}
	return result.Token
}
func mustJSON(t *testing.T, b []byte, dst any) {
	t.Helper()
	if err := json.Unmarshal(b, dst); err != nil {
		t.Fatal(err)
	}
}
func (f *fixture) item(status string) models.Equipment {
	f.t.Helper()
	item := models.Equipment{Name: "Projector", Status: status}
	if err := database.AddEquipment(context.Background(), f.db, &item); err != nil {
		f.t.Fatal(err)
	}
	return item
}
func bookingBody(id uint64, start, end string) string {
	return fmt.Sprintf(`{"equipment_id":%d,"start_time":%q,"end_time":%q}`, id, start, end)
}

func TestRegistrationAndAuth(t *testing.T) {
	f := setup(t)
	user, token := f.account("Student@example.com")
	if user.Email != "student@example.com" || user.Role != models.RoleUser {
		t.Fatal("неверный email или роль по умолчанию")
	}
	var stored models.User
	if err := f.db.First(&stored, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("password123")) != nil {
		t.Fatal("неверный bcrypt-хеш")
	}
	f.request("POST", "/api/auth/register", `{"email":"STUDENT@example.com","password":"password123"}`, "", 409)
	f.request("POST", "/api/auth/register", `{"email":"invalid","password":"password123"}`, "", 400)
	f.request("POST", "/api/auth/register", `{"email":"short@example.com","password":"short"}`, "", 400)
	f.request("POST", "/api/auth/register", `{"email":"admin@example.com","password":"password123","role":"admin"}`, "", 400)
	f.request("POST", "/api/auth/register", `{"email":"x@example.com","password":"password123","id":7}`, "", 400)
	f.request("POST", "/api/auth/register", `{"email":"x@example.com","password":"password123"} {}`, "", 400)
	f.request("POST", "/api/auth/login", `{"email":"student@example.com","password":"incorrect"}`, "", 401)
	f.request("POST", "/api/auth/login", `{"email":"missing@example.com","password":"incorrect"}`, "", 401)
	var me models.User
	mustJSON(t, f.request("GET", "/api/auth/me", "", token, 200), &me)
	if me.ID != user.ID || me.Role != "user" {
		t.Fatal("me не вернул пользователя и роль")
	}
	for _, p := range []struct{ method, path string }{{"GET", "/api/equipment"}, {"POST", "/api/equipment"}, {"GET", "/api/bookings"}, {"POST", "/api/bookings"}, {"GET", "/api/bookings/1"}, {"DELETE", "/api/bookings/1"}, {"GET", "/api/auth/me"}, {"POST", "/api/auth/logout"}} {
		f.request(p.method, p.path, "", "", 401)
	}
	f.request("GET", "/api/equipment", "", "garbage", 401)
	for _, tokens := range []auth.Tokens{{Secret: strings.Repeat("x", 32), TTL: time.Hour}, {Secret: f.tokens.Secret, TTL: -time.Hour}} {
		raw, _, _, err := tokens.Issue(user.ID)
		if err != nil {
			t.Fatal(err)
		}
		f.request("GET", "/api/equipment", "", raw, 401)
	}
	forged, err := jwt.NewWithClaims(jwt.SigningMethodHS384, jwt.RegisteredClaims{Subject: fmt.Sprint(user.ID), Issuer: auth.Issuer, Audience: jwt.ClaimStrings{auth.Issuer}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}).SignedString([]byte(f.tokens.Secret))
	if err != nil {
		t.Fatal(err)
	}
	f.request("GET", "/api/equipment", "", forged, 401)
	another := f.login(`{"email":"student@example.com","password":"password123"}`)
	f.request("POST", "/api/auth/logout", "", token, 204)
	f.router = routes.New(f.db, f.tokens)
	f.request("GET", "/api/auth/me", "", token, 401)
	f.request("GET", "/api/auth/me", "", another, 200)
}

func TestEquipmentAndRBAC(t *testing.T) {
	f := setup(t)
	user, token := f.account("catalog@example.com")
	if string(f.request("GET", "/api/equipment", "", token, 200)) != "[]" {
		t.Fatal("ожидался пустой список")
	}
	body := `{"name":"Projector Epson","description":"Lecture room","status":"available"}`
	f.request("POST", "/api/equipment", body, token, 403)
	if err := f.db.Model(&models.User{}).Where("id = ?", user.ID).Update("role", "admin").Error; err != nil {
		t.Fatal(err)
	}
	var item models.Equipment
	mustJSON(t, f.request("POST", "/api/equipment", body, token, 201), &item)
	if item.ID == 0 || item.Status != "available" || item.Description != "Lecture room" {
		t.Fatal("оборудование не сохранено")
	}
	var stored models.Equipment
	if err := f.db.First(&stored, item.ID).Error; err != nil || stored.Name != item.Name {
		t.Fatal("созданный предмет не найден в БД")
	}
	path := fmt.Sprintf("/api/equipment/%d", item.ID)
	var details models.Equipment
	mustJSON(t, f.request("GET", path, "", token, 200), &details)
	if details.ID != stored.ID || details.Name != stored.Name || details.Description != stored.Description ||
		details.Status != stored.Status || !details.CreatedAt.Equal(stored.CreatedAt) || !details.UpdatedAt.Equal(stored.UpdatedAt) {
		t.Fatalf("неверные данные оборудования: %+v", details)
	}
	var maintenance models.Equipment
	mustJSON(t, f.request("POST", "/api/equipment", `{"name":"projector Broken","status":"maintenance"}`, token, 201), &maintenance)
	f.request("POST", "/api/equipment", `{"name":"Laptop 100%","status":"available"}`, token, 201)
	for _, bad := range []string{`{"name":" ","status":"available"}`, `{"name":"Camera","status":"busy"}`, `{"name":"Camera"}`, `{"name":"Camera","status":"available","seed_key":"x"}`, `{"name":"` + strings.Repeat("a", 201) + `","status":"available"}`} {
		f.request("POST", "/api/equipment", bad, token, 400)
	}
	for _, tc := range []struct {
		query string
		count int
	}{{"", 3}, {"?search=PROJECTOR", 2}, {"?status=available", 2}, {"?status=maintenance", 1}, {"?search=projector&status=available", 1}, {"?search=nonexistent", 0}, {"?search=%25", 1}, {"?search=%5C", 0}, {"?search=_", 0}, {"?search=%27%20OR%201=1--", 0}} {
		var items []models.Equipment
		mustJSON(t, f.request("GET", "/api/equipment"+tc.query, "", token, 200), &items)
		if len(items) != tc.count {
			t.Fatalf("фильтр %s: %d вместо %d", tc.query, len(items), tc.count)
		}
	}
	for _, query := range []string{"?status=busy", "?status=available&status=maintenance", "?unknown=1", "?search=" + strings.Repeat("a", 201)} {
		f.request("GET", "/api/equipment"+query, "", token, 400)
	}
	var me models.User
	mustJSON(t, f.request("GET", "/api/auth/me", "", token, 200), &me)
	if me.Role != "admin" {
		t.Fatal("роль не обновилась")
	}
	if err := f.db.Model(&models.User{}).Where("id = ?", user.ID).Update("role", "user").Error; err != nil {
		t.Fatal(err)
	}
	f.request("POST", "/api/equipment", body, token, 403)
	f.request("GET", path, "", token, 200)
	var maintenanceDetails models.Equipment
	mustJSON(t, f.request("GET", fmt.Sprintf("/api/equipment/%d", maintenance.ID), "", token, 200), &maintenanceDetails)
	if maintenanceDetails.ID != maintenance.ID || maintenanceDetails.Status != models.Maintenance {
		t.Fatalf("неверные данные оборудования на обслуживании: %+v", maintenanceDetails)
	}
	f.request("GET", path, "", "", 401)
	for _, tc := range []struct {
		id      string
		status  int
		message string
	}{
		{"abc", 400, "некорректный идентификатор оборудования"},
		{"0", 400, "некорректный идентификатор оборудования"},
		{"-1", 400, "некорректный идентификатор оборудования"},
		{"9223372036854775808", 400, "некорректный идентификатор оборудования"},
		{"9223372036854775807", 404, "оборудование не найдено"},
		{"999999", 404, "оборудование не найдено"},
	} {
		response := f.request("GET", "/api/equipment/"+tc.id, "", token, tc.status)
		if want := fmt.Sprintf(`{"error":%q}`, tc.message); string(response) != want {
			t.Errorf("ID %s: ответ %s, ожидался %s", tc.id, response, want)
		}
	}

	// Переименование таблицы в изолированной тестовой схеме сохраняет работающую авторизацию.
	if err := f.db.Exec("ALTER TABLE equipment RENAME TO equipment_unavailable").Error; err != nil {
		t.Fatal(err)
	}
	if response := f.request("GET", path, "", token, 500); string(response) != `{"error":"ошибка базы данных"}` {
		t.Fatalf("неверный ответ при ошибке базы данных: %s", response)
	}
}

func TestBookings(t *testing.T) {
	f := setup(t)
	user, token := f.account("booking@example.com")
	_, other := f.account("other@example.com")
	item := f.item(models.Available)
	maintenance := f.item(models.Maintenance)
	body := bookingBody(item.ID, "2030-01-01T10:00:00Z", "2030-01-01T12:00:00Z")
	var b models.Booking
	mustJSON(t, f.request("POST", "/api/bookings", body, token, 201), &b)
	if b.ID == 0 || b.UserID != user.ID || b.EquipmentID != item.ID {
		t.Fatal("некорректная бронь")
	}
	path := fmt.Sprintf("/api/bookings/%d", b.ID)
	f.request("GET", path, "", token, 200)
	var list []models.Booking
	mustJSON(t, f.request("GET", "/api/bookings", "", token, 200), &list)
	if len(list) != 1 {
		t.Fatal("список своих броней")
	}
	f.request("GET", path, "", other, 404)
	f.request("DELETE", path, "", other, 404)
	if string(f.request("GET", "/api/bookings", "", other, 200)) != "[]" {
		t.Fatal("видны чужие брони")
	}
	for _, times := range [][2]string{{"09:00", "11:00"}, {"11:00", "13:00"}, {"10:00", "12:00"}, {"10:30", "11:00"}, {"09:00", "13:00"}} {
		f.request("POST", "/api/bookings", bookingBody(item.ID, "2030-01-01T"+times[0]+":00Z", "2030-01-01T"+times[1]+":00Z"), other, 409)
	}
	for _, times := range [][2]string{{"08:00", "10:00"}, {"12:00", "13:00"}} {
		f.request("POST", "/api/bookings", bookingBody(item.ID, "2030-01-01T"+times[0]+":00Z", "2030-01-01T"+times[1]+":00Z"), other, 201)
	}
	f.request("POST", "/api/bookings", bookingBody(maintenance.ID, "2030-01-01T10:00:00Z", "2030-01-01T12:00:00Z"), token, 409)
	f.request("POST", "/api/bookings", bookingBody(999999, "2030-01-01T10:00:00Z", "2030-01-01T12:00:00Z"), token, 404)
	for _, times := range [][2]string{{"2030-01-01T12:00:00Z", "2030-01-01T12:00:00Z"}, {"2030-01-01T13:00:00Z", "2030-01-01T12:00:00Z"}, {"not-a-date", "2030-01-01T12:00:00Z"}, {"2030-01-01T10:00:00", "2030-01-01T12:00:00Z"}, {"2030-01-01T10:00:00.0000001Z", "2030-01-01T12:00:00Z"}} {
		f.request("POST", "/api/bookings", bookingBody(item.ID, times[0], times[1]), token, 400)
	}
	f.request("GET", "/api/bookings/0", "", token, 400)
	f.request("GET", "/api/bookings/999999", "", token, 404)
	f.request("POST", "/api/bookings", `{"equipment_id":1,"user_id":2,"start_time":"2030-01-01T10:00:00Z","end_time":"2030-01-01T12:00:00Z"}`, token, 400)
	f.request("DELETE", path, "", token, 204)
	f.request("GET", path, "", token, 404)
	var count int64
	if err := f.db.Model(&models.Booking{}).Where("id = ?", b.ID).Count(&count).Error; err != nil || count != 0 {
		t.Fatal("отмена не отражена в БД")
	}
	// Смещение +03:00 обозначает тот же UTC-интервал; после отмены он свободен.
	var utc models.Booking
	mustJSON(t, f.request("POST", "/api/bookings", bookingBody(item.ID, "2030-01-01T13:00:00+03:00", "2030-01-01T15:00:00+03:00"), other, 201), &utc)
	if utc.StartTime.Format(time.RFC3339) != "2030-01-01T10:00:00Z" {
		t.Fatal("ответ не нормализован в UTC")
	}
	f.request("POST", "/api/bookings", body, token, 409)
}

func TestConcurrentBookings(t *testing.T) {
	f := setup(t)
	_, token := f.account("concurrent@example.com")
	_, otherToken := f.account("concurrent-other@example.com")
	tokens := []string{token, otherToken}
	// Несколько раундов на новом предмете. Участники стартуют через общий барьер.
	for round := 0; round < 3; round++ {
		item := f.item(models.Available)
		body := bookingBody(item.ID, "2030-01-01T10:00:00Z", "2030-01-01T12:00:00Z")
		const n = 10
		start := make(chan struct{})
		codes := make(chan int, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(token string) {
				defer wg.Done()
				<-start
				codes <- f.call("POST", "/api/bookings", body, token).Code
			}(tokens[i%len(tokens)])
		}
		close(start)
		wg.Wait()
		close(codes)
		successes, conflicts := 0, 0
		for code := range codes {
			switch code {
			case 201:
				successes++
			case 409:
				conflicts++
			default:
				t.Fatalf("неожиданный статус %d", code)
			}
		}
		if successes != 1 || conflicts != n-1 {
			t.Fatalf("успешных %d, конфликтов %d", successes, conflicts)
		}
		var count int64
		if err := f.db.Model(&models.Booking{}).Where("equipment_id = ?", item.ID).Count(&count).Error; err != nil || count != 1 {
			t.Fatal("двойное бронирование в БД")
		}
	}
}

func TestSeedIdempotent(t *testing.T) {
	f := setup(t)
	for i := 0; i < 2; i++ {
		if err := database.Seed(context.Background(), f.db); err != nil {
			t.Fatal(err)
		}
	}
	var count int64
	if err := f.db.Model(&models.Equipment{}).Count(&count).Error; err != nil || count != 6 {
		t.Fatal("seed создаёт дубликаты")
	}
	// Повторный seed не перезаписывает изменения администратора.
	if err := f.db.Model(&models.Equipment{}).Where("seed_key = ?", "demo-projector").Update("status", "maintenance").Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Seed(context.Background(), f.db); err != nil {
		t.Fatal(err)
	}
	var item models.Equipment
	if err := f.db.Where("seed_key = ?", "demo-projector").First(&item).Error; err != nil || item.Status != "maintenance" {
		t.Fatal("seed изменил существующий предмет")
	}
}

func TestMigrationPreservesLegacyData(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	body, err := migrations.Files.ReadFile("001_init.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(string(body)).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY); INSERT INTO schema_migrations VALUES (1)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO users(email,password_hash) VALUES ('legacy@example.com','legacy-hash'); INSERT INTO tasks(user_id,title) VALUES (1,'Legacy task'); INSERT INTO sessions(id,user_id,expires_at) VALUES ('legacy-session',1,now()+interval '1 hour')").Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := database.Migrate(ctx, db, "up"); err != nil {
			t.Fatal(err)
		}
	}
	var user models.User
	if err := db.First(&user, 1).Error; err != nil || user.Role != "user" || user.PasswordHash != "legacy-hash" {
		t.Fatal("потеря пользователя или нет роли по умолчанию")
	}
	var count int64
	for _, table := range []string{"tasks", "sessions"} {
		if err := db.Table(table).Count(&count).Error; err != nil || count != 1 {
			t.Fatal("потеря старых данных", table)
		}
	}
	// После добавления 003_favorites первый down откатывает именно её, а не 002.
	if err := database.Migrate(ctx, db, "down"); err != nil {
		t.Fatal(err)
	}
	if db.Migrator().HasTable("favorites") || !db.Migrator().HasTable("equipment") {
		t.Fatal("down должен откатить только 003")
	}

	// Второй down откатывает 002, оставляя 001 (tasks, users, sessions).
	if err := database.Migrate(ctx, db, "down"); err != nil {
		t.Fatal(err)
	}
	if db.Migrator().HasTable("equipment") || !db.Migrator().HasTable("tasks") {
		t.Fatal("down должен откатить 002")
	}

	// up возвращает 002 и 003.
	if err := database.Migrate(ctx, db, "up"); err != nil {
		t.Fatal(err)
	}
	if !db.Migrator().HasTable("equipment") || !db.Migrator().HasTable("favorites") {
		t.Fatal("up должен вернуть 002 и 003")
	}
}
