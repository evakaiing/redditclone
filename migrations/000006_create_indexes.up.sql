CREATE INDEX idx_posts_category_id ON posts(category_id);
CREATE INDEX idx_posts_author_id ON posts(author_id);
CREATE INDEX idx_posts_created_at ON posts(created_at DESC);

CREATE INDEX idx_comments_post_id ON comments(post_id);
CREATE INDEX idx_sessions_token ON sessions(token);
CREATE INDEX idx_post_votes_user_post ON post_votes(user_id, post_id);

CREATE INDEX idx_posts_category_created ON posts(category_id, created_at DESC);

CREATE INDEX idx_post_votes_post_id ON post_votes(post_id);
CREATE INDEX idx_post_votes_post_id_vote ON post_votes(post_id, vote);
