package diagnose

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
)

type Classifier struct {
	mu      sync.Mutex
	Out     io.Writer
	tail    string
	Signals []string
}

func (c *Classifier) Write(p []byte) (int, error) {
	c.mu.Lock()
	s := c.tail + strings.ToLower(string(p))
	for token, category := range map[string]string{"ebadengine": "unsupported_engine", "unsupported engine": "unsupported_engine", "modulenotfounderror": "missing_python_module", "econnrefused": "connection_refused", "connection refused": "connection_refused", "missing environment variable": "missing_environment"} {
		if strings.Contains(s, token) && !slices.Contains(c.Signals, category) {
			c.Signals = append(c.Signals, category)
		}
	}
	c.Signals = ports(s, c.Signals)
	c.tail = strings.Clone(s[max(0, len(s)-64):])
	c.mu.Unlock()
	return c.Out.Write(p)
}

type Finding struct {
	ID       string `json:"rule_id"`
	Level    string `json:"confidence"`
	Evidence string `json:"evidence"`
	Check    string `json:"check"`
	Action   string `json:"action"`
}
type Report struct {
	Version  int       `json:"rule_version"`
	Signals  []string  `json:"signals"`
	Findings []Finding `json:"findings"`
}

var simple = regexp.MustCompile(`^v?[0-9]+(\.[0-9]+){0,2}$`)

func known(v string) bool { return v != "" && v != "absent" && v != "unknown" && v != "skipped" }
func Diagnose(label, status string, a, b map[string]string, signals []string) Report {
	r := Report{2, append([]string{}, signals...), []Finding{}}
	sort.Strings(r.Signals)
	add := func(id, l, e, c, f string) { r.Findings = append(r.Findings, Finding{id, l, e, c, f}) }
	if status == "launch-error" {
		add("LAUNCH", "strong", "The program could not start.", "Check the executable path and permissions.", "Select an installed native executable and retry.")
	}
	if status != "failed" {
		return r
	}
	has := func(s string) bool { return slices.Contains(signals, s) }
	cmd := strings.Split(strings.ToLower(label), ".")[0]
	py := slices.Contains([]string{"python", "python3", "pytest", "pip", "uv", "poetry"}, cmd)
	node := slices.Contains([]string{"node", "npm", "pnpm", "yarn", "npx", "bun"}, cmd)
	changed := func(k string) bool { return known(a[k]) && known(b[k]) && a[k] != b[k] }
	if !py && (node || known(b["file.package.json"]) || known(b["node.pin"])) {
		v := strings.TrimPrefix(b["node.version"], "v")
		for _, key := range []string{"node.pin", "node.engines"} {
			pin := strings.TrimPrefix(b[key], "v")
			if simple.MatchString(pin) && simple.MatchString(v) && v != pin && !strings.HasPrefix(v, pin+".") {
				level := "plausible"
				if has("unsupported_engine") {
					level = "strong"
				}
				add("NODE_PIN", level, fmt.Sprintf("Node %s conflicts with %s %s.", v, key, pin), "Run node --version and verify the project requirement.", "Select Node "+pin+" with your version manager and rerun the command.")
				break
			}
		}
	}
	if !node && (py || known(b["file.pyproject.toml"]) || known(b["file.requirements.txt"])) {
		lost := a["python.virtual_env"] == "true" && b["python.virtual_env"] == "false"
		if lost || changed("python.version") {
			l := "plausible"
			if has("missing_python_module") {
				l = "strong"
			}
			k := "python.version"
			if lost {
				k = "python.virtual_env"
			}
			add("PY_ENV", l, k+" changed from "+a[k]+" to "+b[k]+".", "Check python --version and the selected virtual environment.", "Reactivate the project's intended Python environment and retry.")
		}
	}
	for k, v := range a {
		if strings.HasPrefix(k, "shell.") && v == "present" && b[k] == "absent" {
			add("ENV_MISSING", "plausible", k+" was present and is now absent.", "Verify the key in the launching shell without printing its value.", "Restore the declared key from your trusted configuration and retry.")
		}
		if strings.HasPrefix(k, "file.") && changed(k) {
			name := strings.TrimPrefix(k, "file.")
			isPy := slices.Contains([]string{"requirements.txt", "uv.lock", "poetry.lock", "Pipfile.lock"}, name)
			isJS := slices.Contains([]string{"package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml"}, name)
			if isPy && !node || isJS && !py {
				add("LOCK_CHANGED", "context", name+" changed.", "Review the dependency diff.", "Confirm intended dependency versions before reinstalling.")
			}
		}
	}
	if changed("git.head") || changed("git.dirty") || changed("git.branch") {
		add("CODE_CHANGED", "context", "Git revision, branch or working tree state changed.", "Review git status and git log.", "Check source changes before changing the environment.")
	}
	services(a, b, has, add)
	rank := map[string]int{"strong": 0, "plausible": 1, "context": 2}
	sort.Slice(r.Findings, func(i, j int) bool {
		x, y := r.Findings[i], r.Findings[j]
		if x.Level != y.Level {
			return rank[x.Level] < rank[y.Level]
		}
		if x.ID != y.ID {
			return x.ID < y.ID
		}
		return x.Evidence < y.Evidence
	})
	return r
}

func (c *Classifier) Categories() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return ports(c.tail+"\n", slices.Clone(c.Signals))
}
