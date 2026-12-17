# Workdesk

Русскоязычное SPA для внутренней службы поддержки и учёта техники. Сотрудник оформляет обращение и следит за ответами. Специалист ведёт очередь и реестр. Администратор управляет правами и справочниками, просматривает журнал.

![Очередь заявок](docs/screenshots/tickets.png)

## Первый запуск

Нужны Docker с Compose v2, Make и OpenSSL. В корне новой копии выполните

```sh
cp .env.example .env
docker compose up -d --build --wait
make seed
cat .demo-password
```

[Workdesk](http://localhost:8080) · [Swagger UI](http://localhost:8080/swagger/) · [Готовность API](http://localhost:8080/readyz)

Выполните seed до регистрации первого пользователя. Пароль для локальной демонстрации генерируется один раз и хранится в исключённом из Git файле .demo-password. Повторный запуск оставляет данные в томе. Файл пароля не следует переносить в репозиторий или отчёт.

| Роль | Почта | Что показать |
|---|---|---|
| Сотрудник | employee1@workdesk.test | Личные заявки, комментарии, выданная техника |
| Специалист | tech1@workdesk.test | Общая очередь, назначение, статусы, выдача техники |
| Администратор | admin@workdesk.test | /admin, роли, блокировка, подразделения, категории, журнал |

Для следующего запуска достаточно `make up`. Для остановки используйте `make down`. Состояние видно через `docker compose ps`, журнал через `make logs`. Скрипт `python3 scripts/smoke.py` проверяет три входа на 127.0.0.1:8080. Заменив демопароль через профиль, учитывайте это при повторном запуске скрипта.

## Устройство

- backend — Go 1.26, Chi, драйвер MongoDB v2, bcrypt. Серверные cookie-сессии, CSRF, аудит и транзакции. Команды /workdesk migrate, admin и seed используют тот же исполняемый файл.
- frontend — React, строгий TypeScript, Router, TanStack Query и Table, React Hook Form, Zod, Tailwind, кнопка на Radix/CVA по модели shadcn/ui, Lucide и Recharts. Nginx отдаёт SPA и проксирует API.
- compose.yaml — web, api и MongoDB 8.0 с одноузловым rs0 и томом. compose.dev.yaml добавляет доступ к БД только с loopback. .github/workflows/check.yml запускает проверки без публикации.
- scripts — генерация контракта, схем, записки, подготовка демо и проверки. docs — документы проекта.

## Проверка и разработка

Для локальных команд установите Go 1.26, Node 24, Python 3 и golangci-lint v2. В frontend выполните npm ci и npx playwright install chromium. Для Vite используйте npm run dev после make up.

| Команда | Назначение |
|---|---|
| make build / make dev | Сборка образов / запуск с доступом к БД на 27028 |
| make lint | Формат, golangci-lint и ESLint |
| make test | Go, vet, Vitest и TypeScript |
| make qa | Чистая БД, сборка, HTTP с MongoDB, измерения и Chromium |
| docker compose -p workdeskqa down | Остановить тестовые контейнеры, сохранив том |

Для make qa нужны свободные порты 18089 и 27028. Стенд запускается отдельным Compose-проектом и обновляет docs/screenshots. В обычном go test без TEST_MONGO_URI интеграционная проверка пропускается. Для удаления тестовых данных используйте только выделенную тестовую БД. [Протокол](docs/testing/test-results.md) и [замеры](docs/testing/performance.md).

Переменные APP_ENV, COOKIE_SECURE, MONGODB_DATABASE, WEB_PORT задаются в .env. MONGODB_URI и TRUST_PROXY передаются API в Compose. HTTP_ADDR по умолчанию :8080. Production требует отдельной БД, HTTPS, процедуры make admin и настройки защиты MongoDB. [Локальная инструкция](docs/deployment/local.md) · [Сервер](docs/deployment/production.md) · [Резервирование](docs/deployment/backup.md).

## Курсовая работа

[Инструкция преподавателя](https://github.com/softboxdev/web_development_course/blob/main/course_project_instructions.md) · [ТЗ](docs/requirements/technical-specification.md) · [Права](docs/requirements/access-matrix.md) · [Архитектура](docs/architecture/overview.md) · [Модель](docs/database/data-model.md) · [Прототипы](docs/design/wireframes/screens.md) · [OpenAPI](docs/api/openapi.yaml) · [Postman](docs/api/postman-collection.json).

[Записка DOCX](docs/report/Workdesk.docx) · [PDF](docs/report/Workdesk.pdf) · [Титульный лист](docs/report/Титульный%20лист.docx) · [Markdown](docs/report/Workdesk.md) · [Презентация](docs/defense/Workdesk.pptx) · [Речь](docs/defense/speech.md) · [Показ](docs/defense/demo.md) · [Вопросы](docs/defense/questions.md).

Перед сдачей сверьте оформление с методичкой и обновите поле содержания в Word. Для повторной генерации из Markdown нужны Python 3.10+, python-docx, Pillow, LibreOffice и pdftotext. Последовательность из корня — python3 scripts/diagrams.py (Graphviz), python3 scripts/api.py и python3 scripts/report.py. Генератор записки заменяет оба файла DOCX и PDF, поэтому изменения исходного текста вносите в Markdown.

Для сдачи отправьте преподавателю [ссылку на репозиторий с кодом и отчётом](https://github.com/hub1267/coursework-workdesk). Формат темы письма — ФИО_НАИМЕНОВАНИЕГРУППЫ_НАИМЕНОВАНИЕРАБОТЫ.
