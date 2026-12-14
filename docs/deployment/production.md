# Развёртывание на сервере

Используйте отдельный сервер с Docker Compose, доменом и действующим сертификатом. Откройте на вход только нужные порты внешнего прокси. Задайте APP_ENV=production, COOKIE_SECURE=true и отдельное имя MONGODB_DATABASE в .env. Не подключайте compose.dev.yaml. Запустите make up и проверьте curl -f http://127.0.0.1:8080/readyz. На пустой базе в Bash выполните

```bash
read -r -p "Почта: " ADMIN_EMAIL
read -rs -p "Пароль: " ADMIN_PASSWORD
export ADMIN_EMAIL ADMIN_PASSWORD
make admin
unset ADMIN_PASSWORD ADMIN_EMAIL
```

Добавьте категории в панели администратора до создания заявок. Не используйте seed. Для Nginx на хосте замените домен и пути, проверьте nginx -t и перезагрузите конфигурацию.

```nginx
server {
  listen 80;
  server_name desk.example.org;
  return 301 https://desk.example.org$request_uri;
}
server {
  listen 443 ssl;
  server_name desk.example.org;
  ssl_certificate /etc/letsencrypt/live/desk.example.org/fullchain.pem;
  ssl_certificate_key /etc/letsencrypt/live/desk.example.org/privkey.pem;
  add_header Strict-Transport-Security "max-age=31536000" always;
  location / {
    proxy_set_header Host $host;
    proxy_pass http://127.0.0.1:8080;
  }
}
```

Проверьте HTTPS, Secure на cookie, вход, прямое открытие карточки и отказ employee в /api/v1/admin. Настройте продление сертификата, резервирование и мониторинг. В данной схеме за дополнительным прокси лимит может объединять клиентов по IP прокси. Учебная MongoDB изолирована сетью Compose, без аутентификации внутри неё. Перед обработкой реальных данных настройте отдельного пользователя MongoDB, keyfile для rs0 и ограничьте доступ к сети. Один узел не даёт отказоустойчивости. Проверка выполнялась локально. Публичный сервер и сертификат не предоставлялись.
