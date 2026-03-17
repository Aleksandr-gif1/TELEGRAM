# Telegram Clone на Go

Полноценный клон мессенджера Telegram с использованием Go, WebSocket для real-time коммуникации, PostgreSQL для хранения данных и React-подобным фронтендом.

## 📋 Возможности

- ✅ Регистрация и аутентификация (JWT)
- ✅ Личные сообщения (real-time через WebSocket)
- ✅ Групповые чаты
- ✅ Поиск пользователей
- ✅ Статусы онлайн/офлайн
- ✅ История сообщений
- ✅ Загрузка файлов (изображения, видео, аудио, документы)
- ✅ Редактирование сообщений
- ✅ Удаление сообщений
- ✅ Счётчик непрочитанных сообщений

## 🏗️ Архитектура проекта

```
telegram-clone/
├── cmd/api/main.go              # Точка входа API сервера
├── internal/
│   ├── handlers/                # HTTP обработчики
│   │   ├── auth_handler.go      # Аутентификация
│   │   ├── chat_handler.go      # Чаты
│   │   ├── message_handler.go   # Сообщения
│   │   ├── user_handler.go      # Пользователи
│   │   └── upload_handler.go    # Загрузка файлов
│   ├── services/                # Бизнес-логика
│   │   ├── auth_service.go
│   │   ├── chat_service.go
│   │   └── message_service.go
│   ├── models/                  # Модели данных
│   │   └── models.go
│   ├── repository/              # Слой доступа к БД
│   │   ├── user_repository.go
│   │   ├── chat_repository.go
│   │   ├── message_repository.go
│   │   └── interfaces.go
│   ├── middleware/              # HTTP middleware
│   │   └── auth.go
│   └── websocket/               # WebSocket
│       ├── hub.go
│       └── handler.go
├── pkg/auth/                    # JWT утилиты
├── frontend/                    # Фронтенд (HTML + JS)
│   └── index.html
├── migrations/                  # SQL миграции
├── uploads/                     # Загруженные файлы
├── deploy/Dockerfile            # Docker образ
├── docker-compose.yml           # PostgreSQL + Redis + API + Frontend
└── Makefile                     # Команды для разработки
```

## 🚀 Быстрый старт

### 1. Клонирование и зависимости

```bash
cd telegram-clone
```

### 2. Запуск через Docker Compose

```bash
docker-compose up -d
```

Это запустит:
- **PostgreSQL** на порту 5433
- **Redis** на порту 6379
- **API** на порту 8080
- **Frontend (nginx)** на порту 80

### 3. Применение миграций

```bash
docker cp migrations/00001_init.sql telegram_postgres:/tmp/migration.sql
docker exec telegram_postgres psql -U postgres -d telegram_clone -f /tmp/migration.sql
```

### 4. Открыть приложение

Перейдите на **http://localhost** в браузере

## 📡 API Endpoints

### Аутентификация

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/api/v1/auth/register` | Регистрация нового пользователя |
| POST | `/api/v1/auth/login` | Вход в систему |
| POST | `/api/v1/auth/refresh` | Обновление access токена |
| GET | `/api/v1/auth/me` | Получить текущего пользователя |
| POST | `/api/v1/auth/logout` | Выход из системы |

### Пользователи

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | `/api/v1/users/me` | Мой профиль |
| PUT | `/api/v1/users/me` | Обновить профиль |
| GET | `/api/v1/users/search?q=query` | Поиск пользователей |
| GET | `/api/v1/users/:id` | Профиль пользователя |

### Чаты

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | `/api/v1/chats` | Список всех чатов |
| POST | `/api/v1/chats` | Создать новый чат |
| GET | `/api/v1/chats/:id` | Получить чат |
| GET | `/api/v1/chats/:id/messages` | Сообщения чата |
| GET | `/api/v1/chats/:id/members` | Участники чата |
| POST | `/api/v1/chats/private/:user_id` | Создать/найти личный чат |
| POST | `/api/v1/chats/:id/read` | Пометить как прочитанное |
| GET | `/api/v1/chats/:id/unread` | Количество непрочитанных |

### Сообщения

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/api/v1/messages` | Отправить сообщение |
| GET | `/api/v1/messages/:id` | Получить сообщение |
| PUT | `/api/v1/messages/:id` | Редактировать сообщение |
| DELETE | `/api/v1/messages/:id` | Удалить сообщение |

### Файлы

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/api/v1/upload` | Загрузить файл |
| GET | `/uploads/:filename` | Получить файл |

### WebSocket

| Endpoint | Описание |
|----------|----------|
| `/api/v1/ws` | WebSocket соединение для real-time сообщений |

## 📝 Примеры использования API

### Регистрация

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alex",
    "email": "alex@example.com",
    "password": "123456",
    "first_name": "Alex",
    "last_name": "Johnson"
  }'
```

### Вход

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "alex", "password": "123456"}'
```

### Отправить сообщение

```bash
curl -X POST http://localhost:8080/api/v1/messages \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"chat_id": 1, "content": "Hello!", "type": "text"}'
```

### Загрузить файл

```bash
curl -X POST http://localhost:8080/api/v1/upload \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -F "file=@/path/to/file.jpg"
```

## 🔧 Переменные окружения

```bash
# Server
APP_PORT=8080
APP_ENV=development

# Database
DB_HOST=localhost
DB_PORT=5433
DB_NAME=telegram_clone
DB_USER=postgres
DB_PASSWORD=postgres
DB_SSLMODE=disable

# JWT
JWT_SECRET=your-super-secret-jwt-key
JWT_EXPIRE=24h

# File Storage
UPLOAD_DIR=./uploads
MAX_UPLOAD_SIZE=52428800
```

## 🛠️ Разработка

```bash
# Установка зависимостей
make deps

# Запуск API (локально)
make run-api

# Тесты
make test

# Сборка
make build

# Docker
docker-compose build
docker-compose up -d
docker-compose down
```

## 📦 Технологии

- **Go 1.21+** - бэкенд
- **Gin** - HTTP фреймворк
- **GORM** - ORM
- **PostgreSQL** - база данных
- **Redis** - кэш и pub/sub
- **WebSocket** - real-time сообщения
- **JWT** - аутентификация
- **Nginx** - раздача фронтенда

## 📱 Скриншоты фронтенда

Фронтенд включает:
- Страницу входа/регистрации
- Список чатов с поиском
- Окно переписки с отправкой сообщений
- Модальное окно создания нового чата
- Индикатор онлайн-статуса

## 📄 Лицензия

MIT
