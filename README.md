# go-pr5-incident-tracker

Практична робота №5 — «Розробка REST-сервісу на базі фреймворку Gin та СУБД PostgreSQL».

Виконала: Бецанич Тетяна.

## Мета роботи

Опанувати розробку вебсервісів на фреймворку `gin-gonic/gin` і роботу з `gin.Context`, застосувати декларативну валідацію DTO через теги `binding`, підключити PostgreSQL через ORM `GORM`, реалізувати хешування паролів `bcrypt` та випуск JWT-токенів (`golang-jwt/jwt/v5`), захистити приватні маршрути власним JWT Middleware та згенерувати інтерактивну документацію Swagger UI (`swaggo/swag`).

## Структура проєкту

```
incident-tracker/
├── go.mod
├── main.go                 # підключення до БД, міграція, маршрути
├── docker-compose.yml
├── README.md
├── docs/                   # документація Swagger (swag init)
├── models/
│   └── models.go           # моделі User та Incident
├── dto/
│   ├── dto.go              # DTO з тегами binding
│   └── dto_test.go
├── handler/
│   ├── handler.go          # структура Handler, відповіді про помилки
│   ├── auth.go             # register / login
│   └── incident.go         # CRUD інцидентів
├── middleware/
│   ├── auth.go             # JWT Middleware
│   └── auth_test.go
└── screenshots/
```

## Що реалізовано

- **Рівень 1. Gin, PostgreSQL та валідація DTO.** Підключення до PostgreSQL через GORM (`gorm.Open` і перевірка `Ping`), модель `Incident` (`ID`, `Title`, `Description`, `Priority`, `Status` зі значенням за замовчуванням `open`, `CreatedAt`) та авто-міграція `db.AutoMigrate`. `CreateIncidentDTO` має теги `binding`: `title` — обов'язкове, від 3 до 100 символів, `description` — обов'язкове, `priority` — `oneof=low medium high critical`. Обробник `POST /api/v1/incidents` читає тіло через `c.ShouldBindJSON`; при помилці валідації повертає `400` зі списком некоректних полів, при успіху — `201 Created`. `GET /api/v1/incidents` читає записи через `db.Find`.
- **Рівень 2. Повний CRUD та автентифікація.** `GET /incidents/:id` (`c.Param("id")` і `db.First`, `404` якщо запису немає), `PATCH /incidents/:id/status` (статус з `oneof=open in_progress resolved closed`), `DELETE /incidents/:id` (`204 No Content`). Модель `User` має унікальний індекс на `email`, а `PasswordHash` — тег `json:"-"`, тому геш не потрапляє у відповіді. `POST /auth/register` хешує пароль через `bcrypt.GenerateFromPassword` і повертає `201` (якщо email уже є — `409`). `POST /auth/login` перевіряє пароль через `bcrypt.CompareHashAndPassword`, при помилці повертає `401`, а при успіху — `{"token": "..."}` з JWT на 24 години.
- **Рівень 3. JWT Middleware та Swagger UI.** `AuthMiddleware(secretKey)` перевіряє заголовок `Authorization: Bearer <token>`, перевіряє підпис і строк дії токена та зберігає `userID` у контексті через `c.Set`. Якщо токена немає або він недійсний, запит переривається через `c.AbortWithStatusJSON(401, {"error": "Unauthorized access"})`. Публічні маршрути: `POST /auth/register`, `POST /auth/login`, `GET /incidents`, `GET /incidents/:id`. Захищені: `POST /incidents` (інцидент прив'язується до `userID` з токена), `PATCH /incidents/:id/status`, `DELETE /incidents/:id`. Ендпоінти описані анотаціями swag, документація доступна у Swagger UI з кнопкою **Authorize**.

## Ендпоінти

| Метод | Шлях | Доступ | Успіх | Помилки |
|---|---|---|---|---|
| POST | `/api/v1/auth/register` | публічний | 201 | 400, 409 |
| POST | `/api/v1/auth/login` | публічний | 200 | 400, 401 |
| GET | `/api/v1/incidents` | публічний | 200 | — |
| GET | `/api/v1/incidents/{id}` | публічний | 200 | 400, 404 |
| POST | `/api/v1/incidents` | JWT | 201 | 400, 401 |
| PATCH | `/api/v1/incidents/{id}/status` | JWT | 200 | 400, 401, 404 |
| DELETE | `/api/v1/incidents/{id}` | JWT | 204 | 400, 401, 404 |
| GET | `/swagger/index.html` | публічний | 200 | — |

Приклад помилки валідації (`priority: "urgent"`):

```json
{
  "error": "Validation failed",
  "details": [
    { "field": "priority", "message": "must be one of: low medium high critical" }
  ]
}
```

## Вимоги

- Go 1.22 або новіший
- Visual Studio Code з розширенням Go
- Docker (для PostgreSQL)
- `curl` (у PowerShell — `curl.exe`), Postman або Thunder Client

## Запуск

Запуск PostgreSQL у Docker:

```
docker run -d --name postgres-dev -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgres:alpine
```

Встановлення залежностей і запуск сервера:

```
go mod tidy
go run .
```

Запуск із детектором стану гонитви:

```
go run -race .
```

Генерація Swagger-документації:

```
go install github.com/swaggo/swag/cmd/swag@latest
swag init
```

Swagger UI: http://localhost:8080/swagger/index.html

За замовчуванням сервіс підключається до `localhost:5432` (користувач і пароль `postgres`). Налаштування можна змінити змінними середовища `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, а секрет для JWT — змінною `JWT_SECRET`.

Для завершення роботи сервера натисніть `Ctrl+C`.

## Тести

```
go test -race ./...
```

Перевіряються `AuthMiddleware` (без токена, недійсний токен, прострочений токен, чужий підпис, неправильний префікс, дійсний токен) та валідація DTO.

## Перевірка через curl

Усі приклади розраховані на PowerShell (`curl.exe`). JSON передається через конвеєр (`--data-binary "@-"`), тому лапки не ламаються.

Реєстрація та вхід (токен зберігається у змінну `$token`):

```
'{"email":"engineer@company.internal","password":"SuperSecretPassword123"}' | curl.exe -i -X POST http://localhost:8080/api/v1/auth/register -H "Content-Type: application/json" --data-binary "@-"
'{"email":"engineer@company.internal","password":"SuperSecretPassword123"}' | curl.exe -i -X POST http://localhost:8080/api/v1/auth/login -H "Content-Type: application/json" --data-binary "@-"
$token = ('{"email":"engineer@company.internal","password":"SuperSecretPassword123"}' | curl.exe -s -X POST http://localhost:8080/api/v1/auth/login -H "Content-Type: application/json" --data-binary "@-" | ConvertFrom-Json).token
```

Створення інциденту з токеном та перегляд:

```
'{"title":"Overheating on Gateway-01","description":"Core temperature reached 85C","priority":"critical"}' | curl.exe -i -X POST http://localhost:8080/api/v1/incidents -H "Content-Type: application/json" -H "Authorization: Bearer $token" --data-binary "@-"
curl.exe -i http://localhost:8080/api/v1/incidents
curl.exe -i http://localhost:8080/api/v1/incidents/1
```

Валідація (невалідний пріоритет, `400`):

```
'{"title":"Overheating on Gateway-01","description":"Core temperature reached 85C","priority":"urgent"}' | curl.exe -i -X POST http://localhost:8080/api/v1/incidents -H "Content-Type: application/json" -H "Authorization: Bearer $token" --data-binary "@-"
```

Зміна статусу та видалення:

```
'{"status":"in_progress"}' | curl.exe -i -X PATCH http://localhost:8080/api/v1/incidents/1/status -H "Content-Type: application/json" -H "Authorization: Bearer $token" --data-binary "@-"
curl.exe -i -X DELETE http://localhost:8080/api/v1/incidents/1 -H "Authorization: Bearer $token"
curl.exe -i http://localhost:8080/api/v1/incidents/1
```

Доступ без токена та з недійсним токеном (`401`):

```
curl.exe -i -X DELETE http://localhost:8080/api/v1/incidents/1
curl.exe -i -X DELETE http://localhost:8080/api/v1/incidents/1 -H "Authorization: Bearer invalid.token.value"
```

## Результат

### PostgreSQL у Docker

![docker](screenshots/01-docker-postgres.png)

### Сервер: запуск, підключення до БД, авто-міграція та маршрути Gin

![server](screenshots/02-server-start.png)

### Реєстрація та вхід: отримання JWT

![auth](screenshots/03-register-login.png)

### Валідація: невалідний пріоритет повертає `400`

![validation](screenshots/04-validation-400.png)

### Створення інциденту з токеном (`201`) та перегляд списку

![create](screenshots/05-create-and-list.png)

### Зміна статусу, видалення (`204`) та повторне читання (`404`)

![lifecycle](screenshots/06-patch-delete.png)

### Блокування без токена та з недійсним токеном (`401`)

![unauthorized](screenshots/07-unauthorized-401.png)

### Swagger UI

![swagger](screenshots/08-swagger-ui.png)

### Swagger UI: авторизація через кнопку Authorize та успішний запит

![swagger-auth](screenshots/09-swagger-authorize.png)

### Лог сервера та тести з `-race`

![tests](screenshots/10-server-log-and-tests.png)
