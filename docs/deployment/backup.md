# Резервирование

В каталоге проекта ограничьте права (umask 077). На время логического дампа остановите изменения через API. Сохраняйте архив за пределами Git, зашифруйте его перед переносом.

```sh
docker compose stop api
docker compose exec -T mongodb mongodump --db workdesk --archive --gzip > ../workdesk.archive.gz
docker compose start api
docker compose exec -T mongodb mongorestore --archive --gzip --nsFrom='workdesk.*' --nsTo='restore_check.*' --nsExclude='workdesk.sessions' < ../workdesk.archive.gz
```

Подставьте фактическое имя базы и новое пустое имя для проверки. Сверьте число пользователей, активов, заявок и последний счётчик. Для переключения задайте восстановленную БД в .env и выполните docker compose up -d --force-recreate api web. Сохраните исходный том до приёмки. Процедура требует проверки на целевом сервере.
