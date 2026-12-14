# C4. Контейнеры

```mermaid
flowchart TB
 n0["Браузер с React SPA"]
 n1["Nginx"]
 n2["Go API"]
 n3["MongoDB rs0"]
 n0 -->|HTTP| n1
 n1 -->|JSON| n2
 n2 -->|BSON| n3
```
