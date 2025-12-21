CREATE OR REPLACE VIEW v_user_activity AS
SELECT 
    u.id,
    u.username,
    COUNT(DISTINCT p.id) AS posts_count,
    COUNT(DISTINCT c.id) AS comments_count,
    (COUNT(DISTINCT p.id) * 5 + COUNT(DISTINCT c.id)) AS total_rating
FROM users u
LEFT JOIN posts p ON u.id = p.author_id
LEFT JOIN comments c ON u.id = c.author_id
GROUP BY u.id, u.username;

CREATE OR REPLACE VIEW v_post_analytics AS
SELECT
    p.id,
    p.title,
    p.created_at,
    cat.name AS category_name,
    u.username AS author_name,
    p.views,
    COUNT(DISTINCT c.id) AS comments_count,
    COALESCE(SUM(CASE WHEN pv.vote = 1  THEN 1 ELSE 0 END), 0) AS upvotes,
    COALESCE(SUM(CASE WHEN pv.vote = -1 THEN 1 ELSE 0 END), 0) AS downvotes
FROM posts p
JOIN users u ON p.author_id = u.id
LEFT JOIN categories cat ON p.category_id = cat.id
LEFT JOIN comments c ON c.post_id = p.id
LEFT JOIN post_votes pv ON pv.post_id = p.id
GROUP BY p.id, p.title, p.created_at, cat.name, u.username, p.views;


CREATE OR REPLACE VIEW v_posts_feed AS
SELECT 
    p.id,
    p.title,
    p.type,
    p.text,
    p.url,
    p.views,
    p.created_at,
    p.score,
    p.author_id,
    u.username AS author_name,
    u.role AS author_role,
    u.created_at AS author_created_at,
    c.id AS category_id,
    c.name AS category_name,
    (SELECT COUNT(*) FROM post_votes pv WHERE pv.post_id = p.id AND pv.vote = 1) AS upvotes,
    (SELECT COUNT(*) FROM post_votes pv WHERE pv.post_id = p.id AND pv.vote = -1) AS downvotes,
    (SELECT COUNT(*) FROM comments cm WHERE cm.post_id = p.id) AS comment_count,
    get_post_upvote_percentage(p.id) AS upvote_percentage
FROM posts p
JOIN users u ON p.author_id = u.id
LEFT JOIN categories c ON p.category_id = c.id;
