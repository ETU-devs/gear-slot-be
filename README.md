# Gear Slot — Backend

REST API для централизованного каталога оборудования и бронирования материально-технических ресурсов организаций и учебных заведений. Пользователь выбирает оборудование и резервирует временной интервал; администратор пополняет каталог. Пересекающиеся брони одного предмета запрещены, включая конкурентные запросы.

Frontend разрабатывается отдельно. Здесь нет HTML, React или других компонентов интерфейса.

## Стек и структура

Go 1.27.4 (минимум из go.mod — 1.27.0), Gin, PostgreSQL 15+, GORM, JWT HS256, bcrypt, SQL-миграции. Новых библиотек для предметной области не добавлено. Локально Docker не требуется; PostgreSQL service в GitHub Actions используется только для CI.

```text
cmd/api/                HTTP-сервер, graceful shutdown, тест ошибки подключения
cmd/migrate/            применение всех новых миграций / откат последней
cmd/seed/               безопасное добавление демонстрационного оборудования
cmd/admin/              назначение admin существующему пользователю по email
internal/auth/          создание и строгая проверка JWT
internal/config/        чтение и проверка переменных окружения
internal/database/      подключение, миграции и запросы пользователей/каталога/броней
internal/handlers/      JSON, валидация, HTTP-статусы
internal/middleware/    JWT, активная сессия, роль из БД, RBAC
internal/models/        User, Session, Equipment, Booking
internal/routes/        маршруты Gin
migrations/             версионированные SQL up/down, встроенные в бинарный файл
seeds/                  SQL для шести тестовых предметов
tests/api_test.go      PostgreSQL-интеграционные тесты в изолированных схемах
.github/workflows/      backend-ci.yml
.env.example            шаблон настроек без реальных секретов
```

HTTP-обработчики вызывают простые функции `internal/database`; отдельные repository/service-слои не введены. Ошибки API имеют вид `{"error":"описание"}`.

## WSL2, Go и GoLand

Код должен храниться внутри WSL, например `/home/alexsudarev/gear-slot-be`, а не `/mnt/c`. Сборка и все команды ниже выполняются в Linux-терминале WSL. Проверка:

```bash
pwd
uname -a
cat /etc/os-release
command -v go git psql
```

При аудите среда агента сообщила Debian 12 и ядро WSL2, хотя целевая среда команды — Ubuntu. Команды PostgreSQL ниже подходят обоим дистрибутивам. В PowerShell проверьте `wsl -l -v`, чтобы выбрать правильный дистрибутив с версией WSL 2.

Если Git, PostgreSQL и curl ещё не установлены, выполните самостоятельно, с разрешения владельца машины:

```bash
sudo apt update
sudo apt install git postgresql postgresql-client curl ca-certificates
```

### Go SDK

В текущем workspace Go уже установлен в пользовательском каталоге `/home/alexsudarev/.local/share/gear-slot/go`, а `.tools/go` — локальная символическая ссылка на него. Каталог SDK вынесен за пределы исходников: `gofmt -l .` не должен проверять тестовые файлы самого компилятора. `.tools` исключён из Git.

```bash
cd /home/alexsudarev/gear-slot-be
export PATH="$HOME/.local/share/gear-slot/go/bin:$PATH"
go version
```

Для нового клонирования скачайте Linux SDK с [официального сайта Go](https://go.dev/dl/) и проверьте SHA-256 из списка релизов. Не распаковывайте поверх старой установки. Пример для версии, проверенной при создании проекта:

```bash
curl -fL https://go.dev/dl/go1.27.4.linux-amd64.tar.gz -o /tmp/go1.27.4.tar.gz
printf '%s  %s\n' '7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840' /tmp/go1.27.4.tar.gz | sha256sum -c -
mkdir -p "$HOME/.local/share/gear-slot"
tar -C "$HOME/.local/share/gear-slot" -xzf /tmp/go1.27.4.tar.gz
export PATH="$HOME/.local/share/gear-slot/go/bin:$PATH"
```

При желании добавьте строку export PATH в `~/.profile`. GOROOT вручную задавать не нужно. Все зависимости приложения устанавливаются через `go mod download`; go.sum нужно хранить в Git.

### GoLand в Windows

1. **File → Open**: `\\wsl.localhost\<имя-дистрибутива>\home\alexsudarev\gear-slot-be`.
2. **Settings → Go → GOROOT**: выберите SDK WSL `/home/alexsudarev/.local/share/gear-slot/go`. При выборе через Windows-диалог откройте тот же каталог через `\\wsl.localhost\<имя-дистрибутива>\...`.
3. **Run → Manage Targets → + → WSL**: нужный дистрибутив, Go executable — `/home/alexsudarev/.local/share/gear-slot/go/bin/go`. Дождитесь определения версии и GOPATH, выберите WSL как target проекта.
4. В терминале IDE проверьте `pwd`, `uname -a`, `go env GOOS GOARCH GOROOT`. Ожидаются Linux, amd64 и SDK в WSL. Для Windows-терминала задайте **Settings → Tools → Terminal → Shell path**: `wsl.exe -d <имя-дистрибутива>`.
5. Простой запуск — команды ниже из терминала IDE. Для Go Build configuration: Package `github.com/ETU-devs/gear-slot-be/cmd/api`, рабочая папка — корень проекта, Run on — WSL; передайте переменные окружения локально, не сохраняйте секреты в общей конфигурации.

Детали зависят от версии IDE: [инструкция JetBrains](https://www.jetbrains.com/help/go/how-to-use-wsl-development-environment-in-product.html). Запуск из UI GoLand агентом не проверялся.

## PostgreSQL и окружение

```bash
pg_lsclusters
sudo pg_ctlcluster 15 main start
pg_isready -h 127.0.0.1 -p 5432
```

Для другого кластера замените `15 main`. При наличии systemd допустимо `sudo systemctl start postgresql`. Создайте роль и две базы, если они ещё не существуют:

```bash
cd /tmp
sudo -u postgres createuser --pwprompt gear_slot
sudo -u postgres createdb --owner=gear_slot gear_slot
sudo -u postgres createdb --owner=gear_slot gear_slot_test
```

Роль без superuser/createdb/createrole владеет своими базами. Если объект существует, сначала проверьте его, не пересоздавайте и не удаляйте данные. Предупреждение `could not change directory to ... Permission denied` означает недоступный текущий каталог для postgres; `cd /tmp` устраняет его. Пароль задайте в локальном терминале, не присылайте и не коммитьте.

Из корня проекта:

```bash
cp .env.example .env  # только если собственного .env ещё нет!
chmod 600 .env
```

Заполните локально:

| Переменная | Назначение |
|---|---|
| DATABASE_URL | `postgres://gear_slot:<пароль>@127.0.0.1:5432/gear_slot?sslmode=disable` |
| TEST_DATABASE_URL | такой же URL, но отдельная база `gear_slot_test` |
| JWT_SECRET | случайный секрет минимум 32 байта, например `openssl rand -hex 32` |
| JWT_TTL | от `1m` до `24h`, по умолчанию `1h` |
| HTTP_ADDR | по умолчанию `127.0.0.1:8080` |

Спецсимволы пароля в URL нужно percent-encode. Значения с shell-символами заключайте в одинарные кавычки; не используйте необработанную одинарную кавычку внутри такого значения. `.env` — доверенный локальный shell-файл, приложение автоматически его не читает:

```bash
cd /home/alexsudarev/gear-slot-be
set -a
source .env
set +a
go mod download
```

`.env` исключён из Git. Не меняйте системную аутентификацию PostgreSQL на trust. Проверка подключения с интерактивным вводом пароля:

```bash
psql -h 127.0.0.1 -U gear_slot -d gear_slot -W -c 'SELECT current_user, current_database();'
```

## Миграции, seed и запуск

```bash
go run ./cmd/migrate up
go run ./cmd/seed
go run ./cmd/api
```

`up` применяет все отсутствующие версии транзакционно с учётом `schema_migrations` и advisory-lock. Повторный запуск безопасен. При ошибке подключения сервер завершает работу с понятным сообщением, не выводя DSN или пароль. API не запускает миграции автоматически. Остановка — Ctrl+C, время graceful shutdown до 10 секунд.

Миграция `001_init` сохранена без изменений. Миграция `002_gear_slot` добавляет роль `user` существующим пользователям и таблицы equipment/bookings. Прежняя таблица tasks и её данные остаются архивными; модель, обработчики и `/api/tasks` удалены из действующего API. Автоматического преобразования задач в оборудование нет.

Seed добавляет шесть предметов: проектор, ноутбук, камеру, микрофон, штатив и колонку. У каждого есть внутренний уникальный seed_key. `ON CONFLICT DO NOTHING` не создаёт дубликаты и не перезаписывает изменения существующих предметов. Название оборудования не уникально: у организации могут быть одинаковые модели.

Откат **удаляет данные последней миграции** и требует осознанного решения владельца базы:

```bash
go run ./cmd/migrate down
```

Один down откатывает только последнюю применённую версию. Для 002 удаляются equipment/bookings и role; пользователи, сессии и tasks сохраняются. Следующий down откатит 001 и удалит их. На базе разработки откаты агентом не выполнялись. Перед откатом сделайте резервную копию. Новые изменения оформляйте новой версией SQL и записью в списке `versions` мигратора.

Сборка:

```bash
go build ./...
mkdir -p bin
go build -o bin/api ./cmd/api
```

## Роли и первый администратор

Регистрация всегда создаёт `user`. Поля role, id и другие неизвестные поля в JSON регистрации запрещены. У обычного пользователя нет API для изменения роли.

После регистрации назначить первого администратора может оператор с доступом к базе и локальной CLI:

```bash
go run ./cmd/admin admin@example.com
```

Команда меняет роль только существующего пользователя, не создаёт аккаунт и не содержит паролей. Middleware берёт текущую роль из БД при каждом запросе; повышение и отзыв прав действуют без перевыпуска JWT. Администратор может добавлять оборудование, но видит только собственные бронирования.

## API и интеграция Frontend

Запросы и ответы — JSON, даты — RFC 3339. Тело ограничено 1 МиБ. Неизвестные поля и несколько JSON-объектов в одном теле отклоняются. API не выполняет перенаправления: после ответа регистрации 201 frontend сам открывает страницу входа.

| Метод | Путь | Доступ | Успех |
|---|---|---|---|
| POST | /api/auth/register | публичный | 201: User |
| POST | /api/auth/login | публичный | 200: JWT и expires_at |
| GET | /api/auth/me | user/admin | 200: User с role |
| POST | /api/auth/logout | user/admin | 204 без тела |
| GET | /api/equipment?search=projector&status=available | user/admin | 200: массив Equipment |
| POST | /api/equipment | admin | 201: Equipment |
| POST | /api/bookings | user/admin | 201: Booking |
| GET | /api/bookings | user/admin | 200: массив своих Booking |
| GET | /api/bookings/:id | владелец | 200: Booking |
| DELETE | /api/bookings/:id | владелец | 204 без тела |

Frontend передаёт JWT в каждом защищённом запросе:

```http
Authorization: Bearer <access_token>
Content-Type: application/json
```

Токен нельзя передавать в query-параметрах. При 401 frontend прекращает использование токена и предлагает вход. После logout удаляет его локально. CORS для произвольных origin не включён: для браузерной разработки используйте proxy `/api` в dev-сервере frontend; в развёртывании — общий origin через reverse proxy. Конфигурация frontend в этот репозиторий не входит.

### Регистрация, login, me, logout

```bash
curl -i http://localhost:8080/api/auth/register \
 -H 'Content-Type: application/json' \
 -d '{"email":"student@example.com","password":"learning-go-123"}'
```

Пример 201 (ID и даты в примерах условные):

```json
{"id":1,"email":"student@example.com","role":"user","created_at":"2030-01-01T09:00:00Z","updated_at":"2030-01-01T09:00:00Z"}
```

Email валидируется, приводится к нижнему регистру и уникален. Пароль — минимум 8 символов и максимум 72 байта (предел bcrypt). Password и password_hash никогда не возвращаются.

```bash
curl -sS http://localhost:8080/api/auth/login \
 -H 'Content-Type: application/json' \
 -d '{"email":"student@example.com","password":"learning-go-123"}'
```

```json
{"access_token":"<JWT>","token_type":"Bearer","expires_at":"2030-01-01T10:00:00Z"}
```

Введите полученный JWT без сохранения его в истории:

```bash
read -rsp 'JWT: ' TOKEN
printf '\n'
curl -sS http://localhost:8080/api/auth/me -H "Authorization: Bearer $TOKEN"
```

me возвращает такой же User с текущей role. Logout:

```bash
curl -i -X POST http://localhost:8080/api/auth/logout -H "Authorization: Bearer $TOKEN"
```

JWT проверяется по алгоритму HS256, подписи, exp, iss, aud, sub, jti и iat. В sessions хранится случайный jti, user_id и expires_at, но не сам токен. Каждый запрос проверяет активную сессию; logout удаляет её. Отзыв сохраняется после перезапуска API и работает между экземплярами с общей БД. Другие сессии пользователя продолжают работать; уже выполняющийся запрос может завершиться одновременно с logout. Истёкшие сессии не дают доступа; оператор может периодически удалять их через `DELETE FROM sessions WHERE expires_at <= now();`. Refresh token не реализован.

### Каталог

```bash
curl -sS 'http://localhost:8080/api/equipment?search=projector&status=available' \
 -H "Authorization: Bearer $TOKEN"
```

```json
[{"id":1,"name":"Projector Epson","description":"Проектор для аудитории","status":"available","created_at":"2030-01-01T09:00:00Z","updated_at":"2030-01-01T09:00:00Z"}]
```

search — подстрока названия без учёта регистра, до 200 символов; %, _ и обратная косая черта ищутся буквально. status — available или maintenance; оба параметра можно совмещать. Неизвестные/повторные параметры и недопустимый status дают 400. Пустое значение status означает отсутствие фильтра. Порядок — по id, пустой список — `[]`.

Создание (только admin):

```bash
curl -i http://localhost:8080/api/equipment \
 -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
 -d '{"name":"Camera Canon","description":"Камера для мероприятий","status":"available"}'
```

Ответ 201 — созданный Equipment. name обязателен, после удаления пробелов не пустой, максимум 200 символов; description до 10000 символов; status обязателен. Без JWT — 401, для user — 403. available означает исправность и возможность бронировать, а не свободность всех временных интервалов.

### Бронирования

```bash
curl -i http://localhost:8080/api/bookings \
 -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
 -d '{"equipment_id":1,"start_time":"2030-01-01T10:00:00Z","end_time":"2030-01-01T12:00:00Z"}'
```

```json
{"id":1,"user_id":1,"equipment_id":1,"start_time":"2030-01-01T10:00:00Z","end_time":"2030-01-01T12:00:00Z","created_at":"2030-01-01T09:30:00Z","updated_at":"2030-01-01T09:30:00Z"}
```

Принимаются даты с Z или явным смещением, например +03:00; начало и конец нормализуются в UTC, в PostgreSQL используется TIMESTAMPTZ. start_time строго меньше end_time. Точность — до микросекунд: более точные значения отклоняются, чтобы округление в PostgreSQL не меняло интервал. Ограничение «только будущее» не введено, поскольку его нет в требованиях.

```bash
curl -sS http://localhost:8080/api/bookings -H "Authorization: Bearer $TOKEN"
curl -sS http://localhost:8080/api/bookings/1 -H "Authorization: Bearer $TOKEN"
curl -i -X DELETE http://localhost:8080/api/bookings/1 -H "Authorization: Bearer $TOKEN"
unset TOKEN
```

Список — массив своих Booking, GET по id — один объект. Для чужой и отсутствующей брони одинаковый 404, включая запрос администратора. DELETE физически удаляет собственную бронь: после фиксации удаления интервал свободен. История отмен в MVP не ведётся. Повторный DELETE — 404.

Пересечение: `new_start < existing_end AND new_end > existing_start`. Интервалы полуоткрытые `[start, end)`, поэтому 10:00–12:00 и 12:00–13:00 совместимы. Статус maintenance и конфликт времени дают 409:

```json
{"error":"оборудование уже забронировано на выбранный интервал"}
```

Защита от конкуренции: PostgreSQL-транзакция READ COMMITTED блокирует строку оборудования `FOR UPDATE`, проверяет статус, читает пересечения и вставляет бронь. Второй запрос ждёт освобождения блокировки и затем видит зафиксированную бронь. Это работает и между процессами API. Все создания броней должны идти через `database.CreateBooking`; прямые INSERT сторонними скриптами без этого протокола не защищены от пересечений. [Блокировки PostgreSQL](https://www.postgresql.org/docs/current/explicit-locking.html), [GORM locking](https://gorm.io/docs/advanced_query.html#Locking).

Коды ошибок: 400 — данные/параметры; 401 — учётные данные/JWT/сессия; 403 — роль; 404 — предмет/бронь/маршрут отсутствует либо бронь чужая; 405 — неподдерживаемый метод; 409 — email занят, оборудование на обслуживании или конфликт брони; 500 — внутренняя ошибка без деталей SQL и секретов.

SQL-логи и дампы запросов отключены. Перед публичным размещением нужны HTTPS и ограничение частоты login/register. По умолчанию сервер доступен только на loopback; sslmode=disable предназначен для локального PostgreSQL.

## Тесты

После загрузки .env и запуска PostgreSQL:

```bash
gofmt -l .
go vet ./...
REQUIRE_DATABASE_TESTS=1 go test ./... -count=1 -v
go build ./...
```

Пустой вывод gofmt означает правильное форматирование. SDK и сторонний Go-код не должны физически лежать в дереве исходников: gofmt обходит и скрытые каталоги. Текущая ссылка .tools/go не обходится.

TEST_DATABASE_URL должен указывать на отдельную базу с именем, заканчивающимся `_test`; тесты не используют DATABASE_URL. Внутри неё каждый тест создаёт уникальную схему, применяет SQL-миграции, а затем удаляет только свою схему. Роль должна иметь CREATE в тестовой базе. Без TEST_DATABASE_URL интеграционные тесты пропускаются; REQUIRE_DATABASE_TESTS=1 превращает это в ошибку (как в CI).

Тесты: TestRegistrationAndAuth, TestEquipmentAndRBAC, TestBookings, TestConcurrentBookings, TestSeedIdempotent, TestMigrationPreservesLegacyData; отдельно JWT и безопасная ошибка подключения сервера. Конкурентный тест делает три раунда по десять запросов: ожидается одна 201 и девять 409, в БД ровно одна запись.

Дополнительная проверка при наличии GCC/Clang:

```bash
CGO_ENABLED=1 REQUIRE_DATABASE_TESTS=1 go test -race ./... -count=1
```

В текущей среде C-компилятора нет, поэтому локальный -race не выполнен; обычные тесты и конкурентные HTTP-запросы проверены. Установка компилятора требует отдельного решения владельца машины.

## GitHub Actions

`.github/workflows/backend-ci.yml` запускается на push и pull_request, использует Go из go.mod, PostgreSQL 15 service с временными CI-учётными данными, проверяет форматирование, go vet, сборку и тесты с -race. Настоящий .env и secrets разработки не нужны. REQUIRE_DATABASE_TESTS запрещает незаметно пропустить тесты БД. CI проверяет только каталоги исходников, не локальный SDK.

Workflow создан, его команды без -race проверены локально. Сам GitHub-run не выполнялся: push не разрешён и не выполнялся. После вашего push результат появится в разделе Actions репозитория. [PostgreSQL service в GitHub Actions](https://docs.github.com/en/actions/tutorials/use-containerized-services/create-postgresql-service-containers).

## Состояние проверки и Git

Подробное соответствие User Stories и ограничения проверок: [docs/requirements-report.md](docs/requirements-report.md).

Локально проверены миграции и seed на PostgreSQL, полный набор тестов, конкурентные брони, CLI администратора, HTTP-маршруты запущенного бинарного файла, logout, остановка по SIGTERM и отсутствие тестовых секретов в логах. Тестовые HTTP-данные создавались в отдельной схеме тестовой базы и удалены вместе с ней. База разработки получила только миграции и шесть seed-предметов.

Перед коммитом:

```bash
git status --short
git diff --check
git check-ignore .env .tools/go .idea/workspace.xml
```

Не добавляйте .env, SDK, бинарные файлы и локальные настройки IDE. История Git не переписывалась, push не выполнялся.
