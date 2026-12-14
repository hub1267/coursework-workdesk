# Архитектура Workdesk

Браузер получает статический React SPA и обращается к тому же Nginx по /api/v1. Chi направляет запрос обработчику. В пакете server транспорт находится в server.go, учётные записи в auth.go, чтение и статистика в read.go, правила записи, истории и аудита в service.go. Отдельные пакеты tickets, assets и users содержат чистые правила. database.Repo инкапсулирует драйвер и границу транзакции. Конструктор New принимает базу, журнал и режим cookie. Подразделения и категории используют общий код справочников. Это модули одного процесса.

[Контекст](context-diagram.md) · [Контейнеры](container-diagram.md) · [Компоненты](component-diagram.md) · [Сценарии](sequence-diagrams.md) · [Состояния](state.md) · [Развёртывание](deployment.md) · [Связи](../database/schema-diagram.md)

Редактируемые схемы, SVG и PNG находятся в figures. Схемы воспроизводятся командой `python3 scripts/diagrams.py` с установленным Graphviz.
