package diagnose

import (
	"bytes"
	"reflect"
	"testing"
)

func TestClassify(t *testing.T) {
	var out bytes.Buffer
	c := Classifier{Out: &out}
	c.Write([]byte("secret EBAD"))
	c.Write([]byte("ENGINE EBADENGINE"))
	if out.String() != "secret EBADENGINE EBADENGINE" || !reflect.DeepEqual(c.Categories(), []string{"unsupported_engine"}) {
		t.Fatal(out.String(), c.Categories())
	}
}
func TestRank(t *testing.T) {
	a := map[string]string{"git.head": "x", "shell.KEY": "present", "python.version": "3.11"}
	b := map[string]string{"git.head": "y", "shell.KEY": "absent", "node.version": "v22.1.0", "node.pin": "20", "python.version": "3.12"}
	r := Diagnose("npm", "failed", a, b, []string{"unsupported_engine"})
	if len(r.Findings) != 3 || r.Findings[0].Level != "strong" || r.Findings[1].ID != "ENV_MISSING" || r.Findings[2].Level != "context" {
		t.Fatal(r)
	}
	if Diagnose("npm", "failed", nil, b, []string{"connection_refused"}).Findings[0].Level != "plausible" {
		t.Fatal("unrelated evidence")
	}
	b["node.pin"] = "22"
	if len(Diagnose("npm", "failed", nil, b, nil).Findings) != 0 {
		t.Fatal("matching major")
	}
	if Diagnose("pytest", "failed", a, b, []string{"missing_python_module"}).Findings[0].ID != "PY_ENV" {
		t.Fatal("python")
	}
}
