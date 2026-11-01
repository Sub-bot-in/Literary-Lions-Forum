INSERT INTO users (id, email, username, password_hash) VALUES
	(1, 'alice@example.com', 'Alice', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(2, 'mark@example.com', 'Mark', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(3, 'sophie@example.com', 'Sophie', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(4, 'daniel@example.com', 'Daniel', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(5, 'emma@example.com', 'Emma', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(6, 'michael@example.com', 'Michael', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(7, 'anna@example.com', 'Anna', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS');

INSERT INTO posts (id, user_id, title, content, created_at) VALUES
	(1, 1, 'What did you think about the ending?', 'I have just finished the final chapter and I''m not sure how I feel about the ending. Was the protagonist actually free, or was it another form of imprisonment?', datetime('now', '-2 hours')),
	(2, 4, 'Books similar to The Name of the Rose?', 'I''m looking for historical mysteries with strong philosophical or literary elements. Any recommendations?', datetime('now', '-5 hours')),
	(3, 6, 'The role of unreliable narrators', 'Which books do you think use unreliable narration particularly well?', datetime('now', '-24 hours'));

INSERT INTO post_categories (post_id, category_id) VALUES
	(1, (SELECT id FROM categories WHERE name = 'Literary Analysis')),
	(2, (SELECT id FROM categories WHERE name = 'Recommendations')),
	(3, (SELECT id FROM categories WHERE name = 'Literary Analysis'));

INSERT INTO comments (id, user_id, post_id, content, created_at) VALUES
	(1, 2, 1, 'I think the ending is deliberately ambiguous. The author gives us enough evidence for both interpretations.', datetime('now', '-90 minutes')),
	(2, 3, 1, 'I interpreted it as freedom. The final scene mirrors the first chapter but with an important difference.', datetime('now', '-60 minutes')),
	(3, 5, 2, 'Try Umberto Eco''s other novels. Foucault''s Pendulum might be a good next choice.', datetime('now', '-4 hours')),
	(4, 7, 3, 'The Murder of Roger Ackroyd is an obvious classic example.', datetime('now', '-20 hours'));

INSERT INTO post_reactions (post_id, user_id, value) VALUES
	(1, 2, 1), (1, 3, 1), (1, 4, 1), (1, 5, 1), (1, 6, -1),
	(2, 1, 1), (2, 2, 1), (2, 5, 1),
	(3, 1, 1), (3, 2, 1), (3, 3, 1), (3, 4, 1), (3, 5, 1), (3, 7, -1);

INSERT INTO comment_reactions (comment_id, user_id, value) VALUES
	(1, 1, 1), (1, 3, 1), (1, 4, 1),
	(2, 1, 1), (2, 2, 1), (2, 5, 1), (2, 7, 1), (2, 4, -1),
	(3, 4, 1), (3, 6, 1),
	(4, 1, 1), (4, 2, 1), (4, 3, 1), (4, 5, 1), (4, 6, 1);
