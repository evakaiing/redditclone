DROP TRIGGER audit_comments ON comments;
DROP TRIGGER audit_posts ON posts;
DROP TRIGGER audit_users ON users;
DROP FUNCTION log_audit_event;
DROP TABLE audit_logs;
