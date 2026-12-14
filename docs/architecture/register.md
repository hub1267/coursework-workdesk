# Регистрация

```mermaid
flowchart TB
 n0["Браузер"]
 n1["POST auth/register"]
 n2["Проверка полей и bcrypt"]
 n3["Вставка пользователя"]
 n4["Уникальный email"]
 n5["201, роль employee"]
 n0 -->|1| n1
 n1 -->|2| n2
 n2 -->|3| n3
 n3 -->|4| n4
 n4 -->|5| n5
```
