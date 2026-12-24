-- Preserve run identity across purges, including concurrent starts.
CREATE TABLE run_counter(n INTEGER NOT NULL);
INSERT INTO run_counter SELECT COALESCE(MAX(id),0) FROM runs;
CREATE TRIGGER next_run AFTER INSERT ON runs BEGIN
 UPDATE run_counter SET n=MAX(n,NEW.id);
END;
-- Only completed runs age out. Pending and retained failure references pin successes.
CREATE TRIGGER retain_runs AFTER UPDATE OF seq ON runs WHEN NEW.seq IS NOT NULL BEGIN
 DELETE FROM runs WHERE project=NEW.project AND seq IS NOT NULL
 AND seq < (SELECT seq FROM runs WHERE project=NEW.project AND seq IS NOT NULL ORDER BY seq DESC LIMIT 1 OFFSET 99)
 AND id NOT IN (
 SELECT baseline FROM runs WHERE project=NEW.project AND baseline IS NOT NULL AND
 (seq IS NULL OR seq >= (SELECT seq FROM runs WHERE project=NEW.project AND seq IS NOT NULL ORDER BY seq DESC LIMIT 1 OFFSET 99))
 );
END;
PRAGMA user_version=4;
