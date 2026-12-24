package store

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"fmt"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"time"
)

//go:embed 001.sql
var schema string

//go:embed 004.sql
var cleanup string

//go:embed 002.sql
var second string

type DB struct{ *sql.DB }

func Open(dir string) (DB, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return DB{}, err
	}
	path := filepath.Join(dir, "history.db")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return DB{}, err
	}
	f.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return DB{}, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("PRAGMA busy_timeout=3000; PRAGMA foreign_keys=ON; BEGIN IMMEDIATE"); err == nil {
		var v int
		err = db.QueryRow("PRAGMA user_version").Scan(&v)
		if err == nil {
			switch v {
			case 0:
				_, err = db.Exec(schema)
				fallthrough
			case 1:
				if err == nil {
					_, err = db.Exec(second)
				}
				fallthrough
			case 2:
				if err == nil {
					_, err = db.Exec("CREATE TABLE reports(run_id INTEGER PRIMARY KEY REFERENCES runs(id) ON DELETE CASCADE, body TEXT NOT NULL); PRAGMA user_version=3")
				}
				fallthrough
			case 3:
				if err == nil {
					_, err = db.Exec(cleanup)
				}
			case 4:
			default:
				err = fmt.Errorf("unsupported database version %d", v)
			}
		}
		if err == nil {
			_, err = db.Exec("COMMIT")
		}
	}
	if err != nil {
		db.Exec("ROLLBACK")
		db.Close()
		return DB{}, err
	}
	return DB{db}, nil
}
func (d DB) Register(root string) error {
	secret := make([]byte, 32)
	rand.Read(secret)
	_, err := d.Exec("INSERT INTO projects(root,secret) VALUES(?,?) ON CONFLICT(root) DO NOTHING", root, secret)
	return err
}

type Project struct {
	ID     int64
	Dir    string
	secret []byte
	Root   string
}

func (d DB) Find(cwd string) (Project, error) {
	var p Project
	for root := cwd; ; root = filepath.Dir(root) {
		err := d.QueryRow("SELECT id,secret FROM projects WHERE root=?", root).Scan(&p.ID, &p.secret)
		if err == nil {
			p.Root = root
			p.Dir, err = filepath.Rel(root, cwd)
			return p, err
		}
		if err != sql.ErrNoRows || root == filepath.Dir(root) {
			return p, err
		}
	}
}

// Reserve the baseline atomically before running any probes.
func (d DB) Start(p Project, args []string) (int64, error) {
	h := hmac.New(sha256.New, p.secret)
	for _, s := range append([]string{p.Dir}, args...) {
		fmt.Fprintf(h, "%d:%s", len(s), s)
	}
	key := h.Sum(nil)
	r, err := d.Exec(`INSERT INTO runs(id,project,cmd,label,cwd,baseline)
VALUES((SELECT n+1 FROM run_counter),?,?,?,?, (SELECT id FROM runs WHERE project=? AND cmd=? AND status='passed' ORDER BY seq DESC LIMIT 1))`, p.ID, key, filepath.Base(args[0]), p.Dir, p.ID, key)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}
func (d DB) Finish(id int64, status string, code int, elapsed time.Duration) error {
	_, err := d.Exec(`UPDATE runs SET status=?,code=?,duration_ms=?,finished=CURRENT_TIMESTAMP,
seq=(SELECT COALESCE(MAX(seq),0)+1 FROM runs),
baseline=CASE WHEN ?='passed' THEN NULL ELSE baseline END WHERE id=? AND status='pending'`, status, code, elapsed.Milliseconds(), status, id)
	return err
}

type Report struct {
	ID       int64  `json:"id"`
	Label    string `json:"program"`
	Status   string `json:"status"`
	Code     int    `json:"exit_code"`
	Node     string `json:"node"`
	Baseline int64  `json:"baseline_id,omitempty"`
	Previous string `json:"previous_node,omitempty"`
}

func (d DB) Read(p Project, id int64) (Report, error) {
	var r Report
	err := d.QueryRow(`SELECT a.id,a.label,a.status,a.code,a.node,COALESCE(b.id,0),COALESCE(b.node,'')
FROM runs a LEFT JOIN runs b ON a.baseline=b.id WHERE a.project=? AND a.seq IS NOT NULL AND (?=0 OR a.id=?) ORDER BY a.seq DESC LIMIT 1`, p.ID, id, id).Scan(&r.ID, &r.Label, &r.Status, &r.Code, &r.Node, &r.Baseline, &r.Previous)
	return r, err
}
