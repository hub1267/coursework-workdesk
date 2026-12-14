# Локальная демонстрация

Установите Docker с Compose v2, Make и OpenSSL. В корне свежего проекта выполните

```sh
cp .env.example .env
docker compose up -d --build
docker compose up -d --wait
make seed
cat .demo-password
```

Перейдите на http://localhost:8080 и выберите admin@workdesk.test, tech1@workdesk.test или employee1@workdesk.test. Пароль общий только для демонстрационной базы. Seed выполните до первой регистрации. Повторный запуск оставляет записи и пароль в базе без изменений. Сохраните локальный файл до удаления тома.

Для редактирования UI с горячим обновлением запустите make up, в frontend выполните npm ci и npm run dev. В режиме разработки Vite направляет /api к Nginx на 8080. Для запуска Go на хосте используйте make dev, MONGODB_URI=mongodb://127.0.0.1:27028/?directConnection=true и HTTP_ADDR=127.0.0.1:8081. Укажите адрес отдельного API в vite.config.ts при таком режиме. Перед make qa освободите порт 27028, остановив dev через make down. Приложение хранит данные в томе mongo-data.
