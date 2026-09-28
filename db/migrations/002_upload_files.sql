-- This migration stores metadata of uploaded files (not the files themselves),
-- e.g. so they can be attached to users' posts or used as avatars

CREATE TABLE files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    stored_name TEXT NOT NULL UNIQUE CHECK (length(stored_name) > 0),
    original_name TEXT NOT NULL CHECK (length(original_name) > 0 AND length(original_name) <= 255),
    mime_type TEXT NOT NULL CHECK (length(mime_type) > 0 AND length(mime_type) <= 127),
    size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
    uploaded_at DATETIME DEFAULT CURRENT_TIMESTAMP NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE post_files (
    post_id INTEGER NOT NULL,
    file_id INTEGER NOT NULL,
    PRIMARY KEY (post_id, file_id),
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE
);

ALTER TABLE users ADD COLUMN avatar_file_id INTEGER REFERENCES files(id) ON DELETE SET NULL;

CREATE INDEX idx_files_user ON files(user_id);
CREATE INDEX idx_post_files_file ON post_files(file_id);
