# Subscriptions Service

REST-сервис для учета онлайн-подписок пользователей.

## Запуск

```bash
cp .env.example .env
docker compose up --build
```

Сервис будет доступен на `http://localhost:8081`.

Swagger-файл: `http://localhost:8081/swagger.yaml`.

## Пример создания подписки

```bash
curl -X POST http://localhost:8081/api/v1/subscriptions \\\\
  -H "Content-Type: application/json" \\\\
  -d '{
    "service\\\_name": "Yandex Plus",
    "price": 400,
    "user\\\_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start\\\_date": "07-2025"
  }'
```

## Получение суммы

```bash
curl "http://localhost:8081/api/v1/subscriptions-total?from=01-2025\\\&to=12-2025\\\&user\\\_id=60601fee-2bf1-4721-ae6f-7636e79a0cba\\\&service\\\_name=Yandex%20Plus"
```

