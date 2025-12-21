CREATE OR REPLACE FUNCTION get_post_upvote_percentage(p_post_id uuid)
RETURNS integer
LANGUAGE sql
STABLE
AS $$
    SELECT CASE
        WHEN (up_cnt + down_cnt) = 0 THEN 0
        ELSE floor((up_cnt::numeric / (up_cnt + down_cnt)) * 100)::int
    END
    FROM (
        SELECT
            COALESCE(SUM(CASE WHEN vote = 1 THEN 1 ELSE 0 END), 0) AS up_cnt,
            COALESCE(SUM(CASE WHEN vote = -1 THEN 1 ELSE 0 END), 0) AS down_cnt
        FROM post_votes
        WHERE post_id = p_post_id
    ) t;
$$;
