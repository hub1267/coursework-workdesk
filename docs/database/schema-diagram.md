# Логические ссылки MongoDB
```mermaid
erDiagram
 departments |o--o{ users : department_id
 departments |o--o{ assets : department_id
 users ||--o{ sessions : user_id
 users |o--o{ assets : assigned_user_id
 users ||--o{ tickets : author_id
 users |o--o{ tickets : assignee_id
 categories ||--o{ tickets : category_id
 assets |o--o{ tickets : asset_id
 tickets ||--o{ ticket_comments : ticket_id
 tickets ||--o{ ticket_history : ticket_id
 users ||--o{ audit_logs : actor_id
```
Ссылки проверяет приложение. Счётчики и версии миграции самостоятельны.
