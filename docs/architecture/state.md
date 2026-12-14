# Состояния заявки

```mermaid
stateDiagram-v2
 [*] --> new
 new --> in_progress
 new --> rejected
 in_progress --> waiting
 waiting --> in_progress
 in_progress --> resolved
 resolved --> in_progress
 resolved --> closed
 closed --> [*]
 rejected --> [*]
```
