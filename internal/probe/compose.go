package probe

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var serviceName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

type container struct {
	Service, State string
	Publishers     []struct {
		PublishedPort int
		Protocol      string
	}
}

func compose(ctx context.Context, root, dir string) state {
	names := []string{"compose.yaml", "compose.yml", "docker-compose.yaml", "docker-compose.yml"}
	base := nearest(root, dir, names)
	for _, n := range names {
		p := filepath.Join(base, n)
		info, e := os.Lstat(p)
		if os.IsNotExist(e) {
			continue
		}
		unknown := state{"compose": "unknown"}
		if e != nil || !info.Mode().IsRegular() {
			return unknown
		}
		path, e := exec.LookPath("docker")
		if e != nil {
			return unknown
		}
		raw, e := command(ctx, path, "compose", "-f", p, "ps", "--all", "--format", "json")
		if e != nil {
			return unknown
		}
		return parseCompose(raw)
	}
	return state{"compose": "absent"}
}
func parseCompose(raw string) state {
	bad := state{"compose": "unknown"}
	var rows []container
	if strings.HasPrefix(strings.TrimSpace(raw), "[") {
		if json.Unmarshal([]byte(raw), &rows) != nil {
			return bad
		}
	} else {
		dec := json.NewDecoder(strings.NewReader(raw))
		for {
			var row container
			e := dec.Decode(&row)
			if e == io.EOF {
				break
			}
			if e != nil {
				return bad
			}
			rows = append(rows, row)
		}
	}
	s := state{"compose": "available"}
	for _, r := range rows {
		if !serviceName.MatchString(r.Service) {
			return bad
		}
		k := "service." + r.Service
		v := "unknown"
		switch r.State {
		case "running":
			v = "running"
		case "exited", "dead", "stopped":
			v = "stopped"
		}
		if s[k] == "running" || s[k] == "unknown" && v != "running" {
			continue
		}
		s[k] = v
		if v != "running" {
			continue
		}
		pk := "ports." + r.Service
		var list []string
		if s[pk] != "" {
			list = strings.Split(s[pk], ",")
		}
		for _, p := range r.Publishers {
			if p.Protocol == "tcp" && p.PublishedPort > 0 && p.PublishedPort <= 65535 {
				list = append(list, strconv.Itoa(p.PublishedPort))
			}
		}
		if len(list) > 0 {
			slices.Sort(list)
			s[pk] = strings.Join(slices.Compact(list), ",")
		}
	}
	return s
}
