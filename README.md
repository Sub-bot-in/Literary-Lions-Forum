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

## Database schema and Migrations

Instead of a single schema file that created the tables at startup if they didn't exist, our forum project uses dedicated migrator app that manages migrations. Migrations are numbered SQL files in db/migrations/ that are applied once, in order, by the migrator command.

To initialize an empty database, run the migrator from the directory that holds forum.db (or from the project root), before starting the server:

```bash
go run ./cmd/migrate up
```

On a fresh checkout this creates forum.db with all tables and indexes. Migrator then journals the latest version and the filename of latest migration applied (e.g. 001_init.sql). Running it again is safe - already applied migrations are skipped. To change the schema, add the next-numbered file (e.g. 002_add_x.sql) and run up again; applied files are frozen, so never edit migration file that has already been applied.

Forum also compares versions of latest apllied migration with migrations in db/migrations/, and fails to run if any unapplied migration detected.

_Note_: A forum.db from before the migrations switch (tables present, no schema_migrations journal) can't be upgraded by this command - delete forum.db and run up to rebuild.

### Migration file naming

The migrator app (./cmd/migrate/main.go) reads every file in db/migrations/ and stops with `wrong name format` or `wrong file extension` if one name does not follow this convention:

```plaintext
<version>_<description>.sql
```

- `<version>` is a decimal number, usually consisting of 3 digits. The migrator compares versions as numbers, so `010_x.sql` comes after `009_y.sql`.
- The first underscore separates the version from the description. The description can contain more underscores inside.
- The description accepts only ASCII letters, digits and underscores, and it must contain at least two letters. Hyphens, dots and spaces are rejected.
- The file must end in `.sql`. No other extension is accepted.
- Version of a new migration you about to add must be higher than the latest recorded version in `schema_migrations`, and each version must be unique. A file with a version that is lower is skipped without a message. A duplicate version makes the run fail when the migrator writes the journal row.

Example: `004_add_user_avatar.sql` is version 4 with the description `add_user_avatar`.

### Demo data

To seed an empty database with demo users / posts / comments / reactions data, apply the migrations first, then run the seed command:

```bash
make migrate
make seed
```

which are the same as this:

```bash
go run ./cmd/migrate up
go run ./cmd/migrate seed
```

The seed command refuses to run if the database already has users. Demo data is not a migration, so it never reaches production databases.

All demo users (for example `alice@example.com`) log in with the password `password`.

## Makefile

In our project, `make` simplifies applying migrations and starting the forum app via the Makefile. For example:

```bash
user@pc:~/study/forum$ make
go run ./cmd/migrate up
2026/09/23 23:42:38 All migrations applied successfully!
go run ./cmd/forum
2026/09/23 23:42:39 Database connected successfully
2026/09/23 23:42:39 Server started :8080

```

### How it works

In a Makefile, if you run `make` without specifying a target, it executes the first target defined in the file. In our case, this is `all: migrate run`. When `make` runs the `all` target, it first executes `migrate`, then `run`, as shown in the example above. Run `make seed` to add demo data to an empty database. `.PHONY: all migrate seed run vet` tells `make` that the listed targets are commands, not files.

## Run with Docker

Build the image, apply database migrations, and start the forum:

```bash
docker compose up --build
```

Open <http://localhost:8080>. Press `Ctrl+C` to stop the app, then run:

```bash
docker compose down
```

The SQLite database is stored in the `forum-data` Docker volume, so it remains after the container stops or is removed. To delete the database and all other data in that volume, run `docker compose down -v`.

Docker uses a separate database from a local `forum.db` file. The first Docker start creates a fresh database and applies the migrations automatically.

## Environment variables

- `PORT` sets the server port. If not specified, it defaults to `8080`.
- `APP_URL` sets the address the server listens on. If not specified, it defaults to `0.0.0.0` (all network interfaces).
- `DB_PATH` sets the SQLite database file path. If not specified, it defaults to `forum.db`. Docker sets it to `/data/forum.db`.
- `RATE_LIMIT` turns off the per-IP rate limiter when set to `off`. If not specified, or set to any other value, the limiter is on: 10 requests per second with a burst of 20. Files in `/static/` are never limited.
