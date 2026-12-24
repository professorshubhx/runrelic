package store

import (
	"path/filepath"
	"testing"
)

func TestOverlappingRuns(t *testing.T) {
	d, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	root := t.TempDir()
	if err = d.Register(root); err != nil {
		t.Fatal(err)
	}
	start := func(dir string) int64 {
		p, e := d.Find(dir)
		if e != nil {
			t.Fatal(e)
		}
		id, e := d.Start(p, []string{"example"})
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	finish := func(id int64, s string) {
		if e := d.Finish(id, s, 0, 0); e != nil {
			t.Fatal(e)
		}
	}
	a, b := start(root), start(root)
	finish(b, "passed")
	c := start(root)
	finish(a, "passed")
	finish(c, "failed")
	sub := start(filepath.Join(root, "sub"))
	finish(sub, "failed")
	last := start(root)
	finish(last, "failed")
	p, _ := d.Find(root)
	for id, want := range map[int64]int64{c: b, sub: 0, last: a} {
		if r, e := d.Read(p, id); e != nil || r.Baseline != want {
			t.Fatal(id, r, e)
		}
	}
}
