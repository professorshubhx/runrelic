package app

import (
	"encoding/json"
	"fmt"
	"os"
	"runrelic/internal/compare"
	"runrelic/internal/probe"
	"runrelic/internal/store"
	"strconv"
	"strings"
	"text/tabwriter"
)

func emit(m map[string]any) error {
	m["schema_version"] = 1
	return json.NewEncoder(os.Stdout).Encode(m)
}
func Snapshot(d store.DB, p store.Project, name string) error {
	s := probe.Collect(p.Root, p.Dir, "")
	if e := d.Save(p, name, s); e != nil {
		return e
	}
	fmt.Printf("Saved name:%s in %q (%d observations).\n", name, p.Dir, len(s))
	return nil
}
func History(d store.DB, p store.Project, limit int, machine bool) error {
	list, e := d.History(p, limit)
	if e != nil {
		return e
	}
	if machine {
		return emit(map[string]any{"runs": list})
	}
	if len(list) == 0 {
		fmt.Println("No completed runs.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tSTARTED UTC\tPROGRAM\tDIRECTORY\tTIME\tOUTCOME\tEXIT\tBASELINE")
	for _, v := range list {
		base := "-"
		if v.Baseline != 0 {
			base = fmt.Sprint(v.Baseline)
		}
		fmt.Fprintf(w, "%d\t%s\t%q\t%q\t%dms\t%s\t%d\t%s\n", v.ID, v.Time, v.Label, v.Dir, v.Duration, v.Status, v.Code, base)
	}
	return w.Flush()
}
func short(s string) string {
	if (strings.HasPrefix(s, "sha256:") || strings.HasPrefix(s, "ref-")) && len(s) > 20 {
		return s[:20] + "..."
	}
	return s
}
func printDiff(r compare.Result) {
	if len(r.Changes) == 0 {
		fmt.Println("No confirmed changes.")
	}
	for _, v := range r.Changes {
		fmt.Printf("  %s: %s -> %s\n", v.Key, short(v.Before), short(v.After))
	}
	if len(r.Unknown) > 0 {
		fmt.Println("Unavailable comparisons:")
	}
	for _, v := range r.Unknown {
		fmt.Printf("  %s: %s -> %s\n", v.Key, short(v.Before), short(v.After))
	}
}
func Diff(d store.DB, p store.Project, from, to string, machine bool) error {
	reason := ""
	if from == "" {
		a, b, e := d.LatestFailure(p)
		if e != nil {
			return e
		}
		if b == 0 {
			reason = "No completed failure."
		} else {
			to = fmt.Sprint(b)
			if a == 0 {
				reason = "Latest failure has no successful baseline."
			} else {
				from = fmt.Sprint(a)
			}
		}
	}
	r := compare.Diff(nil, nil)
	if reason == "" {
		a, e := d.Load(p, from)
		if e != nil {
			return e
		}
		b, e := d.Load(p, to)
		if e != nil {
			return e
		}
		r = compare.Diff(a, b)
	}
	if machine {
		return emit(map[string]any{"from": from, "to": to, "changes": r.Changes, "unknown": r.Unknown, "message": reason})
	}
	if reason != "" {
		fmt.Println(reason)
		return nil
	}
	fmt.Printf("%s -> %s\n", from, to)
	printDiff(r)
	return nil
}
func runComparison(d store.DB, p store.Project, r store.Report) (compare.Result, error) {
	a, e := d.Load(p, strconv.FormatInt(r.Baseline, 10))
	if e != nil {
		return compare.Result{}, e
	}
	b, e := d.Load(p, strconv.FormatInt(r.ID, 10))
	if e != nil {
		return compare.Result{}, e
	}
	return compare.Diff(a, b), nil
}
