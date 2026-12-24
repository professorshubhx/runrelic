package store

import "testing"

func TestRetention(t *testing.T) {
	d, e := Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	project := func() Project {
		r := t.TempDir()
		if e := d.Register(r); e != nil {
			t.Fatal(e)
		}
		p, e := d.Find(r)
		if e != nil {
			t.Fatal(e)
		}
		if e = d.Save(p, "keep", State{}); e != nil {
			t.Fatal(e)
		}
		return p
	}
	p, q := project(), project()
	run := func(p Project, status string) int64 {
		id, e := d.Start(p, []string{"node"})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = d.Exec("INSERT INTO reports VALUES(?, '{}')", id); e != nil {
			t.Fatal(e)
		}
		if e = d.Finish(id, status, 0, 0); e != nil {
			t.Fatal(e)
		}
		return id
	}
	other := run(q, "passed")
	base := run(p, "passed")
	for range 105 {
		run(p, "failed")
	}
	list, e := d.History(p, 500)
	if e != nil || len(list) != 101 || list[0].Baseline != base {
		t.Fatal(len(list), e)
	}
	for range 100 {
		run(p, "passed")
	}
	list, e = d.History(p, 500)
	if e != nil || len(list) != 100 {
		t.Fatal(len(list), e)
	}
	if _, e = d.Load(p, "name:keep"); e != nil {
		t.Fatal(e)
	}
	if e = d.Purge(p); e != nil {
		t.Fatal(e)
	}
	if _, e = d.Load(p, "name:keep"); e == nil {
		t.Fatal("snapshot survived")
	}
	var n int
	if e = d.QueryRow("SELECT count(*) FROM reports").Scan(&n); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	if _, e = d.Read(q, other); e != nil {
		t.Fatal(e)
	}
	if run(p, "passed") <= list[0].ID {
		t.Fatal("reused id")
	}
}
