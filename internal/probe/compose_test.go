package probe

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCompose(t *testing.T) {
	row := `{"Service":"db","State":"running","Command":"private","Publishers":[{"Protocol":"tcp","PublishedPort":5432}]}`
	off := `{"Service":"db","State":"exited"}`
	for _, raw := range []string{"[" + row + "," + off + "]", off + "\n" + row} {
		s := parseCompose(raw)
		if s["service.db"] != "running" || s["ports.db"] != "5432" || len(s) != 3 {
			t.Fatal(s)
		}
	}
	if parseCompose(off)["service.db"] != "stopped" || parseCompose("{")["compose"] != "unknown" {
		t.Fatal("bad state")
	}
	root := t.TempDir()
	t.Setenv("PATH", root)
	if e := os.WriteFile(filepath.Join(root, "compose.yaml"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	if compose(context.Background(), root, root)["compose"] != "unknown" {
		t.Fatal("missing docker")
	}
}
