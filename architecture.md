## Database schema

PostgreSQL. All timestamps are `timestamptz`.

### ER diagram

```mermaid
erDiagram
    users ||--o{ articles : writes
    users ||--o{ auth_sessions : "logs in with"
    users ||--o{ reading_progress : tracks
    articles ||--o{ reading_progress : "is read in"
    users ||--o{ follows : follows
    users ||--o{ follows : "is followed by"
    users ||--o{ user_topics : "is interested in"
    topics ||--o{ user_topics : interests
    articles ||--o{ article_topics : "is tagged with"
    topics ||--o{ article_topics : tags

    users {
        uuid id PK
        text first_name
        text last_name
        text username UK
        text email UK
        text password_hash
        bool is_premium
        text profile_picture_url
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    articles {
        bigint id PK
        uuid author_id FK
        text title
        text content
        text cover_photo_url
        timestamptz published_at
        text audio_status
        text audio_url
        jsonb audio_word_timings
        int reading_time_seconds
        int listening_time_seconds
        timestamptz created_at
        timestamptz updated_at
    }
    auth_sessions {
        uuid id PK
        uuid user_id FK
        text refresh_token_hash UK
        bool is_revoked
        timestamptz created_at
        timestamptz expires_at
    }
    reading_progress {
        uuid reader_id PK, FK
        bigint article_id PK, FK
        float8 progress
        text last_mode
        timestamptz created_at
        timestamptz last_opened_at
    }
    topics {
        bigint id PK
        text name UK
    }
    user_topics {
        uuid user_id PK, FK
        bigint topic_id PK, FK
    }
    article_topics {
        bigint article_id PK, FK
        bigint topic_id PK, FK
    }
    follows {
        uuid follower_id PK, FK
        uuid following_id PK, FK
        timestamptz created_at
    }
```

### Tables

#### `users`

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | `uuid` | PK | |
| `first_name` | `text` | not null | |
| `last_name` | `text` | | |
| `username` | `text` | not null, unique | |
| `email` | `text` | not null, unique | |
| `password_hash` | `text` | not null | bcrypt |
| `is_premium` | `bool` | not null, default `false` | |
| `profile_picture_url` | `text` | | Storage bucket or CDN URL |
| `created_at` | `timestamptz` | not null, default `now()` | |
| `updated_at` | `timestamptz` | | |
| `deleted_at` | `timestamptz` | | Soft delete. Null means active |

#### `articles`

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | `bigint` | PK, identity | |
| `author_id` | `uuid` | not null, FK to `users.id` | `ON DELETE NO ACTION`; users are soft-deleted |
| `title` | `text` | not null | |
| `content` | `text` | not null | Max 50,000 characters |
| `cover_photo_url` | `text` | | |
| `published_at` | `timestamptz` | | Null means draft |
| `audio_status` | `text` | not null, default `'none'`, check | One of `none`, `processing`, `ready`, `failed` |
| `audio_url` | `text` | | Set when `audio_status` is `ready` |
| `audio_word_timings` | `jsonb` | | Per-word timestamps for the highlight. May move to a file in the bucket |
| `reading_time_seconds` | `int` | | Derived from `content` |
| `listening_time_seconds` | `int` | | Null until audio is ready |
| `created_at` | `timestamptz` | not null, default `now()` | |
| `updated_at` | `timestamptz` | | |

#### `auth_sessions`

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | `uuid` | PK | |
| `user_id` | `uuid` | not null, FK to `users.id` | One row per logged-in device |
| `refresh_token_hash` | `text` | not null, unique | SHA-256 of the token. The raw token is never stored |
| `is_revoked` | `bool` | not null, default `false` | |
| `created_at` | `timestamptz` | not null, default `now()` | |
| `expires_at` | `timestamptz` | not null | |

#### `reading_progress`

One row per reader and article. Written with `INSERT ... ON CONFLICT ... DO UPDATE`.

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `reader_id` | `uuid` | PK, FK to `users.id` | |
| `article_id` | `bigint` | PK, FK to `articles.id` | `ON DELETE CASCADE` |
| `progress` | `double precision` | not null, default `0`, check between 0 and 1 | Fraction of the article. May become a character offset into `content` later, for exact audio resume |
| `last_mode` | `text` | not null, default `'reading'`, check | `reading` or `listening` |
| `created_at` | `timestamptz` | not null, default `now()` | |
| `last_opened_at` | `timestamptz` | not null, default `now()` | Newest row per reader drives the Continue card |

#### `topics`

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | `bigint` | PK, identity | |
| `name` | `text` | not null, unique | Unique on `lower(name)` so case variants can't coexist |

#### `user_topics`

| Column | Type | Constraints |
|---|---|---|
| `user_id` | `uuid` | PK, FK to `users.id` |
| `topic_id` | `bigint` | PK, FK to `topics.id` |

#### `article_topics`

| Column | Type | Constraints |
|---|---|---|
| `article_id` | `bigint` | PK, FK to `articles.id`, `ON DELETE CASCADE` |
| `topic_id` | `bigint` | PK, FK to `topics.id` |

#### `follows`

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `follower_id` | `uuid` | PK, FK to `users.id` | The user doing the following |
| `following_id` | `uuid` | PK, FK to `users.id` | The user being followed |
| `created_at` | `timestamptz` | not null, default `now()` | |

Check: `follower_id <> following_id`.

### Design decisions

- **Users are soft-deleted.** Deleting an account sets `users.deleted_at`. The same Go transaction revokes that user's `auth_sessions`. No rows are removed.
- **Deleted authors' articles are hidden, not deleted.** Reader-facing queries go through a view that excludes articles whose author has `deleted_at` set.
- **Roles are derived.** A writer is a user with at least one article. No `role` column.
- **Mutual follows are derived** from two rows in `follows`. No `mutuals` column.
- **Reading progress is per reader and article**, kept indefinitely. "Not started" is the absence of a row.
- **Audio lives on `articles`** while there is one audio per article. Editing `content` resets `audio_status` and replaces the audio.
- **Refresh tokens are stored hashed** so a leaked table can't be used to impersonate users.