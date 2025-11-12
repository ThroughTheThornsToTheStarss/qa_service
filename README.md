# QA Service — сервис вопросов и ответов

Сервер HTTP API для вопросов и ответов
Стек
Go
GORM
PostgreSQL

Запуск с Docker

```bash
# Собрать и запустить контейнеры 
docker-compose up --build
```

По умолчанию сервис слушает порт 8080.

Эндпоинты

- GET /questions — список всех вопросов
- POST /questions — создать новый вопрос
  - тело: { "text": "..." }
- GET /questions/{id} — получить вопрос и все ответы на него
- DELETE /questions/{id} — удалить вопрос и все его ответы

- POST /questions/{id}/answers — добавить ответ к вопросу
  - тело: { "user_id": "<uuid>", "text": "..." }
- GET /answers/{id} — получить конкретный ответ
- DELETE /answers/{id} — удалить ответ


