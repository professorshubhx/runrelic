CREATE TABLE projects(id INTEGER PRIMARY KEY, root TEXT UNIQUE NOT NULL, secret BLOB NOT NULL);
CREATE TABLE runs(
 id INTEGER PRIMARY KEY, project INTEGER NOT NULL REFERENCES projects(id),
 cmd BLOB NOT NULL, label TEXT NOT NULL, cwd TEXT NOT NULL,
 started TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, finished TEXT, seq INTEGER UNIQUE,
 status TEXT NOT NULL DEFAULT 'pending', code INTEGER, duration_ms INTEGER,
 node TEXT NOT NULL DEFAULT 'unknown', baseline INTEGER REFERENCES runs(id)
);
CREATE INDEX successes ON runs(project, cmd, status, seq);
PRAGMA user_version=1;
