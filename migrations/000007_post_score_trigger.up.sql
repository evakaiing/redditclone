CREATE OR REPLACE FUNCTION update_post_score()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE posts SET score = score + NEW.vote WHERE id = NEW.post_id;
    ELSIF TG_OP = 'DELETE' THEN
        UPDATE posts SET score = score - OLD.vote WHERE id = OLD.post_id;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_update_post_score
AFTER INSERT OR DELETE ON post_votes
FOR EACH ROW EXECUTE FUNCTION update_post_score();

UPDATE posts
SET score = COALESCE(
    (SELECT SUM(vote) FROM post_votes WHERE post_id = posts.id),
    0
);
