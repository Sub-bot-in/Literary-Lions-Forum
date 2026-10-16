-- This migration adds possibility to assign files to comments

CREATE TABLE comment_files (
    comment_id INTEGER NOT NULL,
    file_id    INTEGER NOT NULL,
    PRIMARY KEY (comment_id, file_id),
    FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE,
    FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE
);

CREATE INDEX idx_comment_files_file ON comment_files(file_id);
