package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestMigration(t *testing.T) {
	dir := t.TempDir()
	old, e := sql.Open("sqlite", filepath.Join(dir, "history.db"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = old.Exec(schema); e != nil {
		t.Fatal(e)
	}
	if _, e = old.Exec(`INSERT INTO projects VALUES(1,'test',randomblob(32));
INSERT INTO runs(project,cmd,label,cwd,status,seq,code,duration_ms,node) VALUES(1,X'00','node','.','passed',1,0,7,'v20.0.0')`); e != nil {
		t.Fatal(e)
	}
	old.Close()
	db, e := Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	p := Project{ID: 1, Dir: "."}
	s, e := db.Load(p, "1")
	if e != nil || s["node.version"] != "v20.0.0" || len(s) != 1 {
		t.Fatal(s, e)
	}
	if e = db.Save(p, "old", s); e != nil {
		t.Fatal(e)
	}
	if e = db.Save(p, "old", s); e == nil {
		t.Fatal("overwrote existing snapshot")
	}
	for _, ref := range []string{"1", "name:old"} {
		if _, e = db.Load(Project{ID: 2}, ref); e == nil {
			t.Fatal("project isolation")
		}
	}
}
