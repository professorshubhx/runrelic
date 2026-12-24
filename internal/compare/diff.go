package compare

import (
	"maps"
	"slices"
	"strings"
)

type Change struct {
	Key    string `json:"key"`
	Before string `json:"before"`
	After  string `json:"after"`
}
type Result struct {
	Changes []Change `json:"changes"`
	Unknown []Change `json:"unknown"`
}

func Diff(a, b map[string]string) Result {
	keys := maps.Clone(a)
	if keys == nil {
		keys = map[string]string{}
	}
	maps.Copy(keys, b)
	r := Result{[]Change{}, []Change{}}
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		x, y := a[k], b[k]
		if strings.HasPrefix(k, "declared.") {
			if x == "" && (a["env.example"] == "present" || a["env.example"] == "absent") {
				x = "absent"
			}
			if y == "" && (b["env.example"] == "present" || b["env.example"] == "absent") {
				y = "absent"
			}
		}
		if x == "" {
			x = "unobserved"
		}
		if y == "" {
			y = "unobserved"
		}
		c := Change{k, x, y}
		switch {
		case x == "unknown" || y == "unknown" || x == "unobserved" || y == "unobserved" || x == "skipped" || y == "skipped":
			r.Unknown = append(r.Unknown, c)
		case x != y:
			r.Changes = append(r.Changes, c)
		}
	}
	return r
}
