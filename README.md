# EventHub — хакатон (6 часов)

Система бронирования мероприятий. Это **только каркас**: папки и пустые файлы с TODO.
Вся логика пишется на хакатоне вручную (по правилам ИИ использовать нельзя).

## Порты
| Сервис | Порт | Кто |
|---|---|---|
| Go (event-service) | 8080 | Амин |
| Node (booking-service) | 3000 | Егор |
| Laravel (admin) | 8000 | Егор |
| React (Vite) | 5173 | Егор |
| PostgreSQL | 5432 | Амин |

## Структура
```
eventhub/
├── db/schema.sql                  # таблицы events, bookings
├── event-service/                 # Go
├── booking-service/               # Node.js + Express
├── frontend/                      # React (Vite)
└── admin-laravel/                 # файлы поверх свежего Laravel
```

## Зависимости (поставить ДО хакатона)

### Общее ПО
- Git
- PostgreSQL 15+ (+ DBeaver или PhpStorm || выбери на свое усмотрение для работы с БД)
- Node.js 20 LTS (+ npm)
- Go 1.21+
- PHP 8.2+ с расширениями: pdo_pgsql, mbstring, xml, curl, openssl
- Composer 2

### Node.js — booking-service
```
cd booking-service
npm init -y
npm i express pg cors dotenv
npm i -D nodemon
```
В package.json: `"type": "module"` (если пишешь через import) и скрипт `"dev": "nodemon src/index.js"`.

### React — frontend
```
npm create vite@latest frontend -- --template react
cd frontend
npm i
```
Входят: react, react-dom, vite, @vitejs/plugin-react, eslint.
Мои файлы из каркаса (`src/api.js` и т.д.) положить в созданный проект.

### Laravel — admin
```
composer create-project laravel/laravel admin
```
Затем скопировать файлы из `admin-laravel/` в проект `admin/` по тем же путям.
- HTTP-запросы к Go: встроенный фасад `Http` (Guzzle уже в составе Laravel, ничего ставить не надо)
- В `.env` Laravel: `DB_CONNECTION=pgsql`, `DB_HOST`, `DB_PORT=5432`, `DB_DATABASE=event_hub`, `DB_USERNAME`, `DB_PASSWORD`, плюс `GO_API_URL=http://localhost:8080`
- Запуск: `php artisan serve --port=8000`

### Go — event-service
```
cd event-service
go mod init event-service
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/pgxpool
go get github.com/joho/godotenv
```
Роутинг: стандартный `net/http` (Go 1.22+ поддерживает методы в паттернах) либо `go get github.com/gorilla/mux`.
CORS: пишется своим middleware либо `go get github.com/rs/cors`.

## API-контракты (согласовать в первые 15 минут)
- `GET  :8080/api/events` → `[{id, title, event_date, total_seats, available_seats}]`
- `POST :8080/api/events` ← `{title, event_date, total_seats}`
- `POST :3000/api/bookings` ← `{event_id, user_name, seats}`; 400 если мест не хватает
- `GET  :3000/api/bookings` → список броней
- `GET  :8000/admin/events` — таблица в админке; `POST :8000/admin/events` — создание

## Чеклист перед стартом
- [ ] БД `event_hub` создана, скрипт из `db/schema.sql` выполнен у обоих
- [ ] CORS включён на Go и Node
- [ ] `.env` файлы созданы из `.env.example`
- [ ] Все зависимости установлены и проверены (`node -v`, `go version`, `php -v`, `composer -V`, `psql --version`)
- [ ] 05:30 — стоп кода, начинаем интеграцию
