# Развёртывание

```mermaid
flowchart TB
 n0["Браузер"]
 n1["Прокси на сервере"]
 n2["web / Nginx"]
 n3["api / Go"]
 n4["mongodb / rs0"]
 n5["mongo-data"]
 n0 -->|HTTPS| n1
 n1 -->|127.0.0.1 порт 8080| n2
 n2 -->|сеть Compose| n3
 n3 -->|TCP 27017| n4
 n4 -->|том| n5
```
