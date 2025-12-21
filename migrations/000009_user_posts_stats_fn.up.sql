CREATE OR REPLACE FUNCTION get_user_posts_stats(target_username VARCHAR)
RETURNS TABLE (
    post_title VARCHAR,
    post_score INT,
    created_at TIMESTAMPTZ
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        p.title,
        p.score,
        p.created_at
    FROM posts p
    JOIN users u ON p.author_id = u.id
    WHERE u.username = target_username
    ORDER BY p.score DESC;
END;
$$ LANGUAGE plpgsql;
