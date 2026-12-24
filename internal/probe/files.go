package probe

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var nodeFiles = []string{"package.json", ".nvmrc", "package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml"}
var pythonFiles = []string{"pyproject.toml", "requirements.txt", ".python-version", "Pipfile", "Pipfile.lock", "poetry.lock", "uv.lock"}

func nearest(root, dir string, names []string) string {
	for ; dir != root; dir = filepath.Dir(dir) {
		for _, n := range names {
			if _, e := os.Lstat(filepath.Join(dir, n)); !os.IsNotExist(e) {
				return dir
			}
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	return root
}
func read(dir, name string, max int64) ([]byte, string) {
	path := filepath.Join(dir, name)
	info, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return nil, "absent"
	}
	if e != nil || !info.Mode().IsRegular() || info.Size() > max {
		return nil, "unknown"
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, "unknown"
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if e != nil || int64(len(b)) > max {
		return nil, "unknown"
	}
	return b, "present"
}

var pin = regexp.MustCompile(`^v?[0-9]{1,4}(\.[0-9]{1,4}){0,2}$`)
var engine = regexp.MustCompile(`^[v0-9xX.*~^<>=| -]{1,80}$`)

func files(root, dir string) state {
	s := state{}
	for _, names := range [][]string{nodeFiles, pythonFiles} {
		base := nearest(root, dir, names)
		for _, name := range names {
			b, status := read(base, name, 4<<20)
			key := "file." + name
			s[key] = status
			if status == "present" {
				s[key] = fmt.Sprintf("sha256:%x", sha256.Sum256(b))
			}
			switch name {
			case ".nvmrc", ".python-version":
				k := "node.pin"
				if name == ".python-version" {
					k = "python.pin"
				}
				s[k] = status
				if status == "present" {
					s[k] = "unknown"
					if v := strings.TrimSpace(string(b)); pin.MatchString(v) {
						s[k] = v
					}
				}
			case "package.json":
				s["node.engines"] = status
				if status == "present" {
					var pkg struct{ Engines struct{ Node string } }
					s["node.engines"] = "unknown"
					if json.Unmarshal(b, &pkg) == nil {
						v := pkg.Engines.Node
						if v == "" {
							s["node.engines"] = "absent"
						} else if engine.MatchString(v) {
							s["node.engines"] = v
						}
					}
				}
			}
		}
	}
	envKeys(s, nearest(root, dir, []string{".env.example"}))
	return s
}

var assignment = regexp.MustCompile(`^(?:export[ \t]+)?([A-Za-z_][A-Za-z0-9_]{0,127})[ \t]*=`)

func keys(data []byte) map[string]bool {
	out := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if m := assignment.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			out[m[1]] = true
		}
	}
	return out
}
func envKeys(s state, dir string) {
	example, status := read(dir, ".env.example", 256<<10)
	s["env.example"] = status
	if status != "present" {
		return
	}
	b, local := read(dir, ".env", 256<<10)
	s["env.file"] = local
	found := keys(b)
	for k := range keys(example) {
		s["declared."+k] = "present"
		_, ok := os.LookupEnv(k)
		s["shell."+k] = presence(ok)
		v := presence(found[k])
		if local == "unknown" {
			v = "unknown"
		}
		s["dotenv."+k] = v
	}
}
func presence(b bool) string {
	if b {
		return "present"
	}
	return "absent"
}
