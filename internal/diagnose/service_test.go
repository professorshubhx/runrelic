package diagnose

import (
	"io"
	"testing"
)

func TestService(t *testing.T) {
	a := map[string]string{"service.db": "running", "ports.db": "5432"}
	b := map[string]string{"service.db": "stopped"}
	for s, want := range map[string]string{"ECONNREFUSED 127.0.0.1:5432": "strong", "ECONNREFUSED localhost:54321": "plausible", "connection refused": "plausible"} {
		c := Classifier{Out: io.Discard}
		c.Write([]byte(s))
		r := Diagnose("node", "failed", a, b, c.Categories())
		if len(r.Findings) != 1 || r.Findings[0].Level != want {
			t.Fatal(r)
		}
	}
	if len(Diagnose("node", "failed", a, map[string]string{"compose": "unknown"}, nil).Findings) != 0 {
		t.Fatal("false positive")
	}
}
