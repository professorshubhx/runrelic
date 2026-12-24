package probe

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type limited struct{ strings.Builder }

func (b *limited) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 65536 {
		return 0, io.ErrShortWrite
	}
	return b.Builder.Write(p)
}
func command(ctx context.Context, path string, args ...string) (string, error) {
	c := exec.CommandContext(ctx, path, args...)
	c.WaitDelay = 100 * time.Millisecond
	var out limited
	c.Stdout = &out
	err := c.Run()
	return strings.TrimSpace(out.String()), err
}

type state = map[string]string

var version = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+$`)

func runtimeVersion(ctx context.Context, names ...string) string {
	for _, name := range names {
		path, e := exec.LookPath(name)
		if errors.Is(e, exec.ErrNotFound) {
			continue
		}
		if e != nil || strings.Contains(strings.ToLower(path), `\microsoft\windowsapps\`) {
			return "unknown"
		}
		s, e := command(ctx, path, "--version")
		s = strings.TrimPrefix(s, "Python ")
		if e != nil || !version.MatchString(s) {
			return "unknown"
		}
		return s
	}
	return "absent"
}
func Collect(root, dir, program string) state {
	ctx, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
	defer cancel()
	ch := make(chan state, 4)
	go func() { ch <- compose(ctx, root, filepath.Join(root, dir)) }()
	go func() { ch <- state{"node.version": runtimeVersion(ctx, "node")} }()
	go func() {
		names := []string{"python", "python3"}
		if strings.EqualFold(strings.TrimSuffix(filepath.Base(program), ".exe"), "python3") {
			names[0], names[1] = names[1], names[0]
		}
		ch <- state{"python.version": runtimeVersion(ctx, names...), "python.virtual_env": fmt.Sprint(os.Getenv("VIRTUAL_ENV") != "")}
	}()
	go func() { ch <- gitState(ctx) }()
	s := files(root, filepath.Join(root, dir))
	for range 4 {
		maps.Copy(s, <-ch)
	}
	return s
}

var oid = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

func gitState(ctx context.Context) state {
	s := state{"git.head": "unknown", "git.branch": "unknown", "git.dirty": "unknown"}
	path, e := exec.LookPath("git")
	if errors.Is(e, exec.ErrNotFound) {
		return state{"git.tool": "absent"}
	}
	if e != nil {
		return s
	}
	if os.Getenv("GIT_DIR") == "" {
		dir, err := os.Getwd()
		for err == nil {
			_, err = os.Lstat(filepath.Join(dir, ".git"))
			if !os.IsNotExist(err) {
				break
			}
			if dir == filepath.Dir(dir) {
				return state{"git.repository": "absent"}
			}
			dir = filepath.Dir(dir)
			err = nil
		}
	}
	s["git.repository"] = "unknown"
	raw, e := command(ctx, path, "--no-optional-locks", "-c", "core.fsmonitor=false", "status", "--porcelain=v2", "--branch", "--no-ahead-behind", "--ignore-submodules=all", "-unormal")
	if e != nil {
		return s
	}
	s["git.repository"] = "present"
	s["git.dirty"] = "false"
	for _, line := range strings.Split(raw, "\n") {
		if v, ok := strings.CutPrefix(line, "# branch.oid "); ok && (oid.MatchString(v) || v == "(initial)") {
			s["git.head"] = v
		}
		if v, ok := strings.CutPrefix(line, "# branch.head "); ok {
			if v == "(detached)" {
				s["git.branch"] = "detached"
			} else {
				s["git.branch"] = fmt.Sprintf("ref-%x", sha256.Sum256([]byte(v)))
			}
		}
		if line != "" && !strings.HasPrefix(line, "#") {
			s["git.dirty"] = "true"
		}
	}
	return s
}
