# Последовательности

## Регистрация

```mermaid
sequenceDiagram
 participant B as Браузер
 participant A as API
 participant D as MongoDB
 B->>A: POST auth/register
 A->>A: Проверка полей и bcrypt
 A->>D: Вставка пользователя
 D-->>A: Уникальный email
 A-->>B: 201, роль employee
```

## Вход

```mermaid
sequenceDiagram
 participant B as Браузер
 participant A as API
 participant D as MongoDB
 B->>A: POST auth/login
 A->>A: Сверка bcrypt
 A->>D: Запись хеша токена
 D-->>A: Сессия и аудит
 A-->>B: 200, HttpOnly cookie
```

## Создание заявки

```mermaid
sequenceDiagram
 participant B as Браузер
 participant A as API
 participant D as MongoDB
 B->>A: POST tickets
 A->>A: Проверка роли и ссылок
 A->>D: Счётчик и заявка
 D-->>A: Фиксация истории и аудита
 A-->>B: 201, номер WD
```