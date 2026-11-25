# Gear Slot — Backend

REST API для каталога оборудования и бронирования. Пользователь выбирает оборудование и бронирует время. Администратор может добавлять оборудование в каталог. Веб-интерфейс разрабатывается отдельно.

## Локальный запуск в WSL2

Инструкция рассчитана на Windows с Ubuntu 24.04 в WSL2. PostgreSQL, Go и сервер приложения будут работать внутри Ubuntu.

### 1. Установите WSL2 и Ubuntu

Если Ubuntu в WSL2 уже есть, откройте её терминал и переходите к следующему шагу. Для установки откройте PowerShell от имени администратора и выполните команду.

```powershell
wsl --install -d Ubuntu-24.04
```

Если Windows попросит перезагрузиться, перезагрузите компьютер. Откройте **Ubuntu 24.04** из меню «Пуск» и при первом запуске создайте Linux-пользователя. Проверить версию WSL можно командой `wsl -l -v` в PowerShell. В столбце `VERSION` у Ubuntu должно быть `2`. [Документация Microsoft по установке WSL](https://learn.microsoft.com/en-us/windows/wsl/install)

Дальше выполняйте все команды **в терминале Ubuntu**.

### 2. Установите пакеты и Go

```bash
sudo apt update
sudo apt install git curl ca-certificates openssl nano postgresql postgresql-client
```

Проекту нужен Go 1.27.0 или новее. Если подходящая версия уже установлена внутри Ubuntu, пропустите установку Go. Команды ниже устанавливают Go 1.27.4 для компьютеров с процессорами Intel или AMD (`uname -m` показывает `x86_64`).

```bash
curl -fL https://go.dev/dl/go1.27.4.linux-amd64.tar.gz -o /tmp/go1.27.4.tar.gz
printf '%s  %s\n' '7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840' /tmp/go1.27.4.tar.gz | sha256sum -c -
```

Если `uname -m` показывает `aarch64`, скачайте архив `linux-arm64` вместо `linux-amd64` и возьмите его SHA-256 со страницы загрузок. [Официальные загрузки Go](https://go.dev/dl/#go1.27.4)

Когда проверка покажет `OK`, распакуйте архив и добавьте Go в `PATH`.

```bash
mkdir -p "$HOME/.local/share/gear-slot"
tar -xzf /tmp/go1.27.4.tar.gz -C "$HOME/.local/share/gear-slot"
printf '%s\n' 'export PATH="$HOME/.local/share/gear-slot/go/bin:$PATH"' >> ~/.bashrc
export PATH="$HOME/.local/share/gear-slot/go/bin:$PATH"
go version
```

### 3. Запустите PostgreSQL и создайте базу

Запустите службу и проверьте, что она принимает соединения.

```bash
sudo service postgresql start
pg_isready -h 127.0.0.1 -p 5432
```

Ожидаемый результат — `accepting connections`. Сгенерируйте пароль для пользователя базы.

```bash
openssl rand -hex 16
```

Сохраните эту строку, она понадобится при настройке `.env`. Создайте пользователя PostgreSQL и базу, которой он будет владеть.

```bash
(cd /tmp && sudo -u postgres createuser --pwprompt gear_slot)
(cd /tmp && sudo -u postgres createdb --owner=gear_slot gear_slot)
```

Когда `createuser` попросит пароль новой роли, дважды введите сгенерированную строку. Если роль и база уже существуют, используйте их и пароль существующей роли. Проверьте подключение, введя тот же пароль.

```bash
psql -h 127.0.0.1 -U gear_slot -d gear_slot -W -c 'SELECT current_database();'
```

В результате должна появиться база `gear_slot`.

### 4. Скачайте проект и заполните .env

```bash
cd ~
git clone https://github.com/ETU-devs/gear-slot-be.git
cd gear-slot-be
test -f .env || cp .env.example .env
chmod 600 .env
openssl rand -hex 32
nano .env
```

В `.env` замените `CHANGE_ME` в строке `DATABASE_URL` на пароль пользователя PostgreSQL, а значение `JWT_SECRET` — на строку из последней команды `openssl`. В `nano` сохраните файл через `Ctrl+O`, `Enter` и выйдите через `Ctrl+X`.

Оставьте `HTTP_ADDR=127.0.0.1:8080` и `JWT_TTL=1h`. `TEST_DATABASE_URL` нужен для [интеграционных тестов](#тесты). Реальный `.env` хранится локально и исключён из Git.

### 5. Примените миграции и запустите сервер

В корне проекта, где лежат `go.mod` и `.env`, загрузите настройки, скачайте зависимости Go и примените миграции.

```bash
set -a
source .env
set +a
go mod download
go run ./cmd/migrate up
```

Первые три команды загружают настройки из `.env` для текущего терминала. Миграции создают таблицы, необходимые серверу. После сообщения `миграция выполнена` можно запускать API.

При желании заполните каталог шестью демонстрационными предметами.

```bash
go run ./cmd/seed
```

Запустите API в том же терминале.

```bash
go run ./cmd/api
```

В терминале появится `API слушает 127.0.0.1:8080`. Оставьте его открытым и отправьте запрос из второго терминала Ubuntu.

```bash
curl -i http://127.0.0.1:8080/api/auth/me
```

Ответ `401 Unauthorized` означает, что сервер отвечает и ждёт токен для этого маршрута. Чтобы проверить регистрацию и вход, используйте [примеры запросов к API](#регистрация-login-me-logout).

Сервер останавливается через `Ctrl+C`. При следующем запуске проверьте, что PostgreSQL работает, перейдите в папку проекта и снова загрузите `.env`, если открыли новый терминал. Повторно запускать `go run ./cmd/migrate up` нужно при появлении новых миграций.

## Роли и первый администратор

При регистрации аккаунт получает роль `user`. Чтобы назначить ему роль администратора, выполните команды из корня проекта. Замените `admin@example.com` на email, указанный при регистрации.

```bash
set -a
source .env
set +a
go run ./cmd/admin admin@example.com
```

После сообщения `роль admin назначена` войдите с теми же email и паролем. Если сессия уже открыта, новые права действуют со следующего запроса. Текущую роль можно проверить через `GET /api/auth/me`. Администратор может добавлять оборудование и видит свои бронирования.

## Стек и структура

Go 1.27+, Gin, PostgreSQL 15+, GORM, JWT HS256, bcrypt, SQL-миграции.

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

HTTP-обработчики вызывают функции `internal/database`. Ошибки API имеют вид `{"error":"описание"}`.

### Миграции и сборка

`go run ./cmd/migrate up` применяет отсутствующие миграции и записывает их версии в таблицу `schema_migrations`. Команду можно запускать повторно. Миграция `002_gear_slot` добавляет роли и таблицы оборудования и бронирований, сохраняя пользователей, сессии и архивную таблицу `tasks`.

`go run ./cmd/migrate down` откатывает последнюю применённую миграцию и удаляет связанные с ней данные. Перед откатом сделайте резервную копию. Эти команды соберут сервер в файл `bin/api`.

```bash
mkdir -p bin
go build -o bin/api ./cmd/api
```

## API и интеграция Frontend

Запросы и ответы — JSON, даты — RFC 3339. Тело ограничено 1 МиБ. Неизвестные поля и несколько JSON-объектов в одном теле отклоняются. API не выполняет перенаправления: после ответа регистрации 201 frontend сам открывает страницу входа.

| Метод | Путь | Доступ | Успех |
|---|---|---|---|
| POST | /api/auth/register | публичный | 201: User |
| POST | /api/auth/login | публичный | 200: JWT и expires_at |
| GET | /api/auth/me | user/admin | 200: User с role |
| POST | /api/auth/logout | user/admin | 204 без тела |
| GET | /api/equipment?search=projector&status=available | user/admin | 200: массив Equipment |
| GET | /api/equipment/:id | user/admin | 200: объект Equipment |
| GET | /api/equipment/:id/availability | user/admin | 200: занятые интервалы за период |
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

### Подробная информация об оборудовании

`GET /api/equipment/:id` возвращает название, описание, текущий статус и даты создания и обновления оборудования. Запрос требует Bearer JWT с активной сессией пользователя с ролью `user` или `admin`. ID должен быть целым числом от 1 до 9223372036854775807.

```bash
curl -i http://localhost:8080/api/equipment/1 \
 -H "Authorization: Bearer $TOKEN"
```

Пример ответа с HTTP 200.

```json
{
  "id": 1,
  "name": "Projector Epson",
  "description": "Проектор для аудитории",
  "status": "available",
  "created_at": "2030-01-01T09:00:00Z",
  "updated_at": "2030-01-01T09:00:00Z"
}
```

| Код | Причина | Поле `error` |
|---|---|---|
| 400 | Некорректный ID | `некорректный идентификатор оборудования` |
| 401 | JWT отсутствует, недействителен или сессия завершена | Сообщение JWT middleware, например `требуется Bearer JWT` |
| 404 | Оборудование с указанным ID отсутствует | `оборудование не найдено` |
| 500 | Ошибка базы данных | `ошибка базы данных` |

Для страницы Nuxt `/equipment/[id]` Nitro передаёт заголовок `Authorization: Bearer <JWT>` в Go API и сохраняет HTTP-статус ответа. Одного запроса достаточно для отображения деталей. Статус `maintenance` возвращается с HTTP 200 и позволяет показать детали с недоступной кнопкой бронирования. Попытка бронирования такого оборудования через `POST /api/bookings` возвращает HTTP 409.

### Занятые интервалы оборудования

`GET /api/equipment/:id/availability` возвращает бронирования оборудования за запрошенный период. Нужен Bearer JWT с активной сессией пользователя с ролью `user` или `admin`. Эндпоинт также доступен для оборудования со статусом `maintenance`.

Укажите `from` и `to` ровно по одному разу. Оба параметра принимают даты в формате RFC 3339 с `Z` или явным смещением, например `+03:00`. Допускается до девяти знаков в дробной части секунды. `from` должен быть строго раньше `to`. Ответ содержит даты в UTC.

```bash
curl -i -G 'http://localhost:8080/api/equipment/1/availability' \
  -H "Authorization: Bearer $TOKEN" \
  --data-urlencode 'from=2026-12-01T00:00:00Z' \
  --data-urlencode 'to=2026-12-02T00:00:00Z'
```

Пример ответа с HTTP 200.

```json
{
  "equipment_id": 1,
  "from": "2026-12-01T00:00:00Z",
  "to": "2026-12-02T00:00:00Z",
  "busy_intervals": [
    {"start_time": "2026-12-01T09:00:00Z", "end_time": "2026-12-01T11:00:00Z"},
    {"start_time": "2026-12-01T14:00:00Z", "end_time": "2026-12-01T16:30:00Z"}
  ]
}
```

Интервалы полуоткрытые: `[start_time, end_time)`. Бронь попадает в ответ, если `start_time < to AND end_time > from`. Соприкасающиеся границы не считаются пересечением. API возвращает исходные границы каждой брони в порядке возрастания `start_time`. Если пересечений нет, `busy_intervals` равен `[]`. Каждый элемент содержит только `start_time` и `end_time`.

| Код | Причина |
|---|---|
| 400 | Некорректный ID, диапазон либо отсутствующий, повторный или неизвестный параметр |
| 401 | JWT отсутствует, недействителен или сессия завершена |
| 404 | Оборудование с указанным ID отсутствует |
| 500 | Ошибка базы данных |

Для `/equipment/[id]` передавайте через Nitro JWT и границы выбранного дня с часовым поясом пользователя. Повторяйте запрос после смены даты, успешного бронирования или ответа `409` при создании брони. `POST /api/bookings` заново проверяет пересечения при записи.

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

Для интеграционных тестов создайте отдельную базу.

```bash
(cd /tmp && sudo -u postgres createdb --owner=gear_slot gear_slot_test)
```

В `.env` замените `CHANGE_ME` в строке `TEST_DATABASE_URL` на пароль пользователя `gear_slot`. Загрузите `.env` и запустите проверки из корня проекта.

```bash
gofmt -l .
go vet ./...
REQUIRE_DATABASE_TESTS=1 go test ./... -count=1 -v
go build ./...
```

Пустой вывод gofmt означает правильное форматирование. SDK и сторонний Go-код не должны физически лежать в дереве исходников: gofmt обходит и скрытые каталоги.

TEST_DATABASE_URL должен указывать на отдельную базу с именем, заканчивающимся `_test`; тесты не используют DATABASE_URL. Внутри неё каждый тест создаёт уникальную схему, применяет SQL-миграции, а затем удаляет только свою схему. Роль должна иметь CREATE в тестовой базе. Без TEST_DATABASE_URL интеграционные тесты пропускаются; REQUIRE_DATABASE_TESTS=1 превращает это в ошибку (как в CI).

Тесты: TestRegistrationAndAuth, TestEquipmentAndRBAC, TestEquipmentAvailability, TestBookings, TestConcurrentBookings, TestSeedIdempotent, TestMigrationPreservesLegacyData; отдельно JWT и безопасная ошибка подключения сервера. Конкурентный тест делает три раунда по десять запросов от двух пользователей: ожидается одна 201 и девять 409, в БД ровно одна запись.

Дополнительная проверка при наличии GCC/Clang:

```bash
CGO_ENABLED=1 REQUIRE_DATABASE_TESTS=1 go test -race ./... -count=1
```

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
