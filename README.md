# Shop v2

React и Go API с PostgreSQL. Redis кэширует карточки на две минуты. Оформление заказа работает в деморежиме.

## Локальный запуск

Скопируйте `.env.example` в `.env`, задайте `JWT_SECRET` (`openssl rand -hex 32`) и запустите:

```sh
docker compose up --build -d
cd frontend
npm ci
npm run dev
```

Витрина доступна на `http://localhost:5173`, API на `http://localhost:8080`. PostgreSQL запускается с пустой базой. Для создания демотоваров и двух тестовых аккаунтов задайте `DEMO_ADMIN_PASSWORD` и `DEMO_CLIENT_PASSWORD` в окружении и выполните из корня:

```sh
docker compose exec -e DEMO_ADMIN_PASSWORD -e DEMO_CLIENT_PASSWORD api shop-seed
```

Аккаунты имеют адреса `admin@shop.test` и `client@shop.test`. Повторный запуск команды сохраняет существующие записи и пароли. Оплата учебная, остатки списываются в PostgreSQL, баланс пользователя не используется.

## Логи и тесты

Каждый HTTP-ответ содержит `X-Request-ID`. JSON-логи видны через `docker compose logs api` и сохраняются в томе `shop-logs` в `/app/logs/shop.jsonl`. При локальном запуске Go путь можно задать переменной `LOG_FILE`. `REDIS_URL` можно оставить пустым, чтобы запускать API без кэша.

```sh
TEST_DATABASE_URL='postgres://shop:shop-local@localhost:5432/shop?sslmode=disable' go test ./...
```

Интеграционные тесты создают и удаляют собственные схемы PostgreSQL. Для теста Redis дополнительно задайте `TEST_REDIS_URL` с адресом отдельной тестовой базы Redis.
