package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type State = map[string]string

func (d DB) Capture(id int64, s State) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	_, e = d.Exec("UPDATE runs SET node=?, observations=? WHERE id=?", s["node.version"], string(b), id)
	return e
}
func (d DB) Save(p Project, name string, s State) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	r, e := d.Exec("INSERT INTO snapshots(project,name,cwd,observations) VALUES(?,?,?,?) ON CONFLICT(project,name) DO NOTHING", p.ID, name, p.Dir, string(b))
	if e != nil {
		return e
	}
	n, e := r.RowsAffected()
	if e == nil && n == 0 {
		return errors.New("snapshot already exists, choose another name")
	}
	return e
}
func (d DB) Load(p Project, ref string) (State, error) {
	var raw, node string
	var e error
	if name, ok := strings.CutPrefix(ref, "name:"); ok {
		e = d.QueryRow("SELECT observations FROM snapshots WHERE project=? AND name=?", p.ID, name).Scan(&raw)
	} else {
		id, err := strconv.ParseInt(ref, 10, 64)
		if err != nil || id < 1 {
			return nil, errors.New("expected a positive run ID or name:NAME")
		}
		e = d.QueryRow("SELECT COALESCE(observations,''),node FROM runs WHERE project=? AND id=? AND seq IS NOT NULL", p.ID, id).Scan(&raw, &node)
	}
	if e == sql.ErrNoRows {
		return nil, fmt.Errorf("no completed run or snapshot %q in this project", ref)
	}
	if e != nil {
		return nil, e
	}
	if raw == "" {
		return State{"node.version": node}, nil
	}
	var s State
	e = json.Unmarshal([]byte(raw), &s)
	return s, e
}
func (d DB) LatestFailure(p Project) (int64, int64, error) {
	var base, id int64
	e := d.QueryRow("SELECT COALESCE(baseline,0),id FROM runs WHERE project=? AND seq IS NOT NULL AND status!='passed' ORDER BY seq DESC LIMIT 1", p.ID).Scan(&base, &id)
	if e == sql.ErrNoRows {
		return 0, 0, nil
	}
	return base, id, e
}

type Entry struct {
	ID       int64  `json:"id"`
	Time     string `json:"started_utc"`
	Label    string `json:"program"`
	Dir      string `json:"directory"`
	Duration int64  `json:"duration_ms"`
	Status   string `json:"status"`
	Code     int    `json:"exit_code"`
	Baseline int64  `json:"baseline_id,omitempty"`
}

func (d DB) History(p Project, limit int) ([]Entry, error) {
	rows, e := d.Query("SELECT id,started,label,cwd,duration_ms,status,code,COALESCE(baseline,0) FROM runs WHERE project=? AND seq IS NOT NULL ORDER BY seq DESC LIMIT ?", p.ID, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	list := []Entry{}
	for rows.Next() {
		var v Entry
		if e = rows.Scan(&v.ID, &v.Time, &v.Label, &v.Dir, &v.Duration, &v.Status, &v.Code, &v.Baseline); e != nil {
			return nil, e
		}
		list = append(list, v)
	}
	return list, rows.Err()
}
