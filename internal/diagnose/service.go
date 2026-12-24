package diagnose

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var refused = regexp.MustCompile(`(?:econnrefused|connection refused)[ \t]+(?:localhost|127\.0\.0\.1|\[::1\]|::1):([0-9]{1,5})[^0-9]`)

func ports(s string, list []string) []string {
	for _, m := range refused.FindAllStringSubmatch(s, 32) {
		n, _ := strconv.Atoi(m[1])
		v := "refused_port." + m[1]
		if n > 0 && n <= 65535 && len(list) < 32 && !slices.Contains(list, v) {
			list = append(list, v)
		}
	}
	return list
}
func services(a, b map[string]string, has func(string) bool, add func(string, string, string, string, string)) {
	for k, v := range a {
		name, ok := strings.CutPrefix(k, "service.")
		if !ok || v != "running" || b[k] != "stopped" {
			continue
		}
		level := "plausible"
		msg := name + " was running and is now stopped."
		for _, port := range strings.Split(a["ports."+name], ",") {
			if port != "" && has("refused_port."+port) {
				level = "strong"
				msg += " A local connection was refused on its previous TCP port " + port + "."
				break
			}
		}
		add("SERVICE_DOWN", level, msg, "Review docker compose ps --all and the expected port mapping.", "If this service is required, review its logs before running docker compose start "+name+".")
	}
}
