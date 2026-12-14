# Вход

```mermaid
flowchart TB
 n0["Браузер"]
 n1["POST auth/login"]
 n2["Сверка bcrypt"]
 n3["Запись хеша токена"]
 n4["Сессия и аудит"]
 n5["200, HttpOnly cookie"]
 n0 -->|1| n1
 n1 -->|2| n2
 n2 -->|3| n3
 n3 -->|4| n4
 n4 -->|5| n5
```
