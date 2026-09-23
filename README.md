# forum 


## Database ERD

The forum database uses one-to-many and many-to-many relationships for users, posts, comments, categories, sessions, and reactions. Migration bookkeeping is tracked in a standalone `schema_migrations` table.

```mermaid
erDiagram
    USERS {
        INTEGER id PK
        TEXT email
        TEXT username
        TEXT password_hash
    }

    POSTS {
        INTEGER id PK
        INTEGER user_id FK
        TEXT title
        TEXT content
        DATETIME created_at
    }

    COMMENTS {
        INTEGER id PK
        INTEGER user_id FK
        INTEGER post_id FK
        TEXT content
        DATETIME created_at
    }

    CATEGORIES {
        INTEGER id PK
        TEXT name
    }

    SESSIONS {
        TEXT id PK
        INTEGER user_id FK
        DATETIME expires_at
    }

    SCHEMA_MIGRATIONS {
        INTEGER version PK
        TEXT name
        DATETIME applied_at
    }

    POST_CATEGORIES {
        INTEGER post_id FK
        INTEGER category_id FK
    }

    POST_REACTIONS {
        INTEGER post_id FK
        INTEGER user_id FK
        INTEGER value
    }

    COMMENT_REACTIONS {
        INTEGER comment_id FK
        INTEGER user_id FK
        INTEGER value
    }

    USERS ||--o{ POSTS : creates
    USERS ||--o{ COMMENTS : writes
    USERS ||--o{ SESSIONS : has

    POSTS ||--o{ COMMENTS : has

    POSTS ||--o{ POST_CATEGORIES : has
    CATEGORIES ||--o{ POST_CATEGORIES : has

    USERS ||--o{ POST_REACTIONS : reacts
    POSTS ||--o{ POST_REACTIONS : receives

    USERS ||--o{ COMMENT_REACTIONS : reacts
    COMMENTS ||--o{ COMMENT_REACTIONS : receives
```
