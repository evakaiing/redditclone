INSERT INTO users (username, password_hash, role)
SELECT 
    'user_' || i, 
    '$2a$10$MQxRcfoWhLxO2nLRK58bjOMIUyCtYb533lvhARdsaIB5W..aqvPXq',
    CASE WHEN i % 50 = 0 THEN 'admin' ELSE 'user' END
FROM generate_series(1, 1000) AS i
ON CONFLICT DO NOTHING;

INSERT INTO users (username, password_hash, role)
VALUES ('admin', '$2a$10$MQxRcfoWhLxO2nLRK58bjOMIUyCtYb533lvhARdsaIB5W..aqvPXq', 'admin'), ('moderator', '$2a$10$MQxRcfoWhLxO2nLRK58bjOMIUyCtYb533lvhARdsaIB5W..aqvPXq', 'moderator')
ON CONFLICT DO NOTHING;

INSERT INTO categories (name) VALUES 
('programming'), ('news'), ('memes'), ('music'), ('science')
ON CONFLICT DO NOTHING;

DO $$
DECLARE
    cat_ids uuid[];
BEGIN
    SELECT array_agg(id) INTO cat_ids FROM categories;

    INSERT INTO posts (author_id, category_id, title, type, text, url, views)
    SELECT
        u.id,
        cat_ids[ (i % array_length(cat_ids, 1)) + 1 ],
        'Post by ' || u.username || ' #' || i,
        CASE WHEN i % 2 = 0 THEN 'text' ELSE 'link' END,
        'Content ' || u.username || ' #' || i,
        'http://localhost:8080/post/' || i,
        (random() * 1000)::int
    FROM users u
    CROSS JOIN generate_series(1, 10) AS i
    WHERE u.username LIKE 'user_%';
END $$;

INSERT INTO comments (post_id, author_id, body)
SELECT
    p.id,
    u.id,
    'Comment ' || gs.i || ' on post ' || p.title
FROM posts p
CROSS JOIN LATERAL (
    SELECT id FROM users
    -- abs() чтобы избежать отрицательного offset
    OFFSET (abs(hashtext(p.title)) % 900)
    LIMIT 1
) u
CROSS JOIN generate_series(1, 2) gs(i);

INSERT INTO post_votes (user_id, post_id, vote)
SELECT
    u.id,
    p.id,
    CASE WHEN random() > 0.3 THEN 1 ELSE -1 END
FROM users u
CROSS JOIN LATERAL (
   SELECT id, author_id FROM posts 
   OFFSET (abs(hashtext(u.username)) % 100) * 10
   LIMIT 20
) p
WHERE p.author_id <> u.id -- не голосуем за свои
ON CONFLICT DO NOTHING;


INSERT INTO comment_votes (user_id, comment_id, vote)
SELECT
    u.id,
    c.id,
    CASE WHEN random() > 0.2 THEN 1 ELSE -1 END
FROM users u
CROSS JOIN LATERAL (
   SELECT id FROM comments 
   OFFSET (abs(hashtext(u.username)) % 1000) * 5
   LIMIT 15
) c
ON CONFLICT DO NOTHING;

INSERT INTO saved_posts (user_id, post_id)
SELECT
    u.id,
    p.id
FROM users u
CROSS JOIN LATERAL (
   SELECT id FROM posts 
   OFFSET (abs(hashtext(u.username)) % 500) * 15
   LIMIT 5
) p
ON CONFLICT DO NOTHING;

INSERT INTO sessions (user_id, token, expires_at)
SELECT
    u.id,
    md5(random()::text || clock_timestamp()::text),
    now() + interval '1 day' * (random() * 30)
FROM users u
CROSS JOIN generate_series(1, 5);
