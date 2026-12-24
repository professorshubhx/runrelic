package probe

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFiles(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "inner")
	if e := os.Mkdir(sub, 0700); e != nil {
		t.Fatal(e)
	}
	write := func(dir, n, v string) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(dir, n), []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(root, ".nvmrc", "18")
	write(sub, ".nvmrc", "20")
	write(sub, "package.json", `{"engines":{"node":">=20"}}`)
	write(root, ".python-version", "3.11")
	write(root, "requirements.txt", "pkg==1")
	write(root, ".env.example", "export RUNRELIC_TEST_KEY =fake-secret\n# OMIT=1")
	write(root, ".env", "RUNRELIC_TEST_KEY=fake-secret\nUNDECLARED=fake-secret")
	t.Setenv("RUNRELIC_TEST_KEY", "fake-secret")
	a := files(root, sub)
	if a["node.pin"] != "20" || a["node.engines"] != ">=20" || a["python.pin"] != "3.11" || a["dotenv.RUNRELIC_TEST_KEY"] != "present" || a["shell.RUNRELIC_TEST_KEY"] != "present" || strings.Contains(fmt.Sprint(a), "fake-secret") || a["dotenv.UNDECLARED"] != "" {
		t.Fatal(a)
	}
	write(root, "requirements.txt", "pkg==2")
	write(root, ".env", "")
	write(sub, ".nvmrc", "lts/*")
	b := files(root, sub)
	if a["file.requirements.txt"] == b["file.requirements.txt"] || b["dotenv.RUNRELIC_TEST_KEY"] != "absent" || b["node.pin"] != "unknown" {
		t.Fatal(b)
	}
	write(root, ".env", strings.Repeat("X", 256<<10+1))
	if files(root, sub)["dotenv.RUNRELIC_TEST_KEY"] != "unknown" {
		t.Fatal("oversize dotenv must be unknown")
	}
}
func TestGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git unavailable")
	}
	t.Chdir(t.TempDir())
	git := func(args ...string) {
		t.Helper()
		if b, e := exec.Command("git", args...).CombinedOutput(); e != nil {
			t.Fatal(e, string(b))
		}
	}
	git("init", "-q")
	if s := gitState(context.Background()); s["git.head"] != "(initial)" || s["git.dirty"] != "false" {
		t.Fatal(s)
	}
	git("-c", "user.email=test@example.invalid", "-c", "user.name=Test", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-qm", "first")
	git("checkout", "--detach", "-q")
	if e := os.WriteFile("extra.txt", []byte("data"), 0600); e != nil {
		t.Fatal(e)
	}
	s := gitState(context.Background())
	if s["git.branch"] != "detached" || !oid.MatchString(s["git.head"]) || s["git.dirty"] != "true" {
		t.Fatal(s)
	}
}
