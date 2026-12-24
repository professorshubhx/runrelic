ALTER TABLE runs ADD COLUMN observations TEXT;
CREATE TABLE snapshots(
 project INTEGER NOT NULL REFERENCES projects(id),
 name TEXT NOT NULL, cwd TEXT NOT NULL,
 created TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
 observations TEXT NOT NULL, PRIMARY KEY(project,name)
);
CREATE INDEX completed ON runs(project,seq);
PRAGMA user_version=2;
