package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runrelic/internal/store"
	"runtime"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("RUNRELIC_TEST_CHILD") == "1" {
		if strings.HasPrefix(filepath.Base(os.Args[0]), "node") {
			if os.Args[1] == "--version" {
				fmt.Println(os.Getenv("TEST_VERSION"))
				return
			}
			json.NewEncoder(os.Stdout).Encode(os.Args[1:])
			if os.Getenv("FAIL_CHILD") == "yes" {
				os.Exit(17)
			}
			return
		}
		os.Exit(execute())
	}
	os.Exit(m.Run())
}
func TestWorkflow(t *testing.T) {
	root := t.TempDir()
	config := t.TempDir()
	for _, k := range []string{"HOME", "APPDATA", "XDG_CONFIG_HOME"} {
		t.Setenv(k, config)
	}
	t.Setenv("RUNRELIC_TEST_CHILD", "1")
	t.Setenv("PATH", root)
	exe, _ := os.Executable()
	node := filepath.Join(root, "node")
	if runtime.GOOS == "windows" {
		node += ".exe"
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(node, b, 0755); err != nil {
		t.Fatal(err)
	}
	call := func(want int, args ...string) string {
		t.Helper()
		c := exec.Command(exe, args...)
		c.Dir = root
		var logs bytes.Buffer
		c.Stderr = &logs
		out, err := c.Output()
		if c.ProcessState == nil || c.ProcessState.ExitCode() != want {
			t.Fatalf("%v: %v %s", args, err, logs.String())
		}
		return string(out)
	}
	read := func(extra ...string) store.Report {
		var response struct{ Run store.Report }
		if err := json.Unmarshal([]byte(call(0, append([]string{"why", "--json"}, extra...)...)), &response); err != nil {
			t.Fatal(err)
		}
		return response.Run
	}
	args := []string{"run", "--", "node", "fake-secret", "a b", "", "--help", "λ"}
	call(1, args...)
	call(0, "init")
	call(2, "run", "node")
	t.Setenv("TEST_VERSION", "v20.1.0")
	t.Setenv("FAIL_CHILD", "no")
	out := call(0, args...)
	if strings.TrimSpace(out) != `["fake-secret","a b","","--help","λ"]` {
		t.Fatal(out)
	}
	call(0, "init")
	t.Setenv("TEST_VERSION", "v22.1.0")
	t.Setenv("FAIL_CHILD", "yes")
	for range 2 {
		call(17, args...)
		r := read()
		if r.Baseline != 1 || r.Node != "v22.1.0" || r.Previous != "v20.1.0" || r.Code != 17 {
			t.Fatal(r)
		}
	}
	for name, body := range map[string]string{".env.example": "RUNRELIC_CHECK=", ".env": "RUNRELIC_CHECK=fake-secret"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	call(0, "snapshot", "before")
	call(1, "snapshot", "before")
	call(2, "history", "--limit", "0")
	call(2, "diff", "--from", "1")
	if err := os.WriteFile(filepath.Join(root, ".env"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	call(0, "snapshot", "after")
	for _, to := range []string{"name:after", "3"} {
		out := call(0, "diff", "--from", "name:before", "--to", to, "--json")
		if !json.Valid([]byte(out)) || !strings.Contains(out, "dotenv.RUNRELIC_CHECK") || strings.Contains(out, "fake-secret") {
			t.Fatal(out)
		}
	}
	if out := call(0, "diff"); !strings.Contains(out, "node.version: v20.1.0 -> v22.1.0") {
		t.Fatal(out)
	}
	var hist struct{ Runs []store.Entry }
	if e := json.Unmarshal([]byte(call(0, "history", "--limit", "2", "--json")), &hist); e != nil || len(hist.Runs) != 2 || hist.Runs[0].ID != 3 || hist.Runs[1].ID != 2 {
		t.Fatal(hist, e)
	}
	call(17, "run", "--", "node", "other")
	if read().Baseline != 0 {
		t.Fatal("cross-command baseline")
	}
	t.Setenv("FAIL_CHILD", "no")
	call(0, args...)
	if read().Status != "passed" || read("--run", "2").Baseline != 1 {
		t.Fatal("history changed")
	}
	call(127, "run", "--", "runrelic-no-such-executable")
	dir, _ := os.UserConfigDir()
	data, err := os.ReadFile(filepath.Join(dir, "runrelic", "history.db"))
	if err != nil || bytes.Contains(data, []byte("fake-secret")) {
		t.Fatal("database privacy check", err)
	}
}
