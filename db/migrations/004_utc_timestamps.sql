-- This migration removes local-time offsets, because SQLite compares timestamps as text.
-- It deletes old sessions and converts old post times to UTC. 
DELETE FROM sessions;
UPDATE posts SET created_at = datetime(created_at);
