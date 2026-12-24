package app

import (
	"database/sql"
	"encoding/json"
	"io"
	"path/filepath"
	"runrelic/internal/diagnose"
	"runrelic/internal/probe"
	"runrelic/internal/runner"
	"runrelic/internal/store"
	"strings"

	"fmt"
	"os"
	"time"
)

func Run(d store.DB, p store.Project, args []string, capture bool) int {
	id, err := d.Start(p, args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "runrelic: cannot record run, continuing without tracking")
		code, _ := runner.Run(args, os.Stderr)
		return code
	}
	state := probe.Collect(p.Root, p.Dir, args[0])
	if d.Capture(id, state) != nil {
		fmt.Fprintln(os.Stderr, "runrelic: unable to record environment")
	}
	start := time.Now()
	var stream io.Writer = os.Stderr
	classifier := &diagnose.Classifier{Out: os.Stderr}
	if capture {
		stream = classifier
	}
	code, status := runner.Run(args, stream)
	elapsed := time.Since(start)
	if status != "passed" {
		var baseline int64
		err = d.QueryRow("SELECT COALESCE(baseline,0) FROM runs WHERE id=?", id).Scan(&baseline)
		var old store.State
		if err == nil && baseline != 0 {
			old, err = d.Load(p, fmt.Sprint(baseline))
		}
		if err == nil {
			report := diagnose.Diagnose(filepath.Base(args[0]), status, old, state, classifier.Categories())
			body, _ := json.Marshal(report)
			_, err = d.Exec("INSERT INTO reports VALUES(?,?)", id, string(body))
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "runrelic: unable to save diagnosis")
		}
	}
	if d.Finish(id, status, code, elapsed) != nil {
		fmt.Fprintln(os.Stderr, "runrelic: unable to save outcome")
		return code
	}
	fmt.Fprintf(os.Stderr, "runrelic: run %d %s", id, status)
	if status != "passed" {
		fmt.Fprintf(os.Stderr, " | runrelic why --run %d", id)
	}
	fmt.Fprintln(os.Stderr)
	return code
}
func Why(d store.DB, p store.Project, id int64, machine, fix bool) error {
	r, err := d.Read(p, id)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	var report diagnose.Report
	if err == nil && r.Status != "passed" {
		var body string
		e := d.QueryRow("SELECT body FROM reports WHERE run_id=?", r.ID).Scan(&body)
		if e == sql.ErrNoRows {
			state, e := d.Load(p, fmt.Sprint(r.ID))
			if e != nil {
				return e
			}
			var old store.State
			if r.Baseline != 0 {
				old, e = d.Load(p, fmt.Sprint(r.Baseline))
				if e != nil {
					return e
				}
			}
			report = diagnose.Diagnose(r.Label, r.Status, old, state, nil)
		} else if e != nil {
			return e
		} else if e = json.Unmarshal([]byte(body), &report); e != nil {
			return e
		}
	}
	if machine {
		var data *store.Report
		if err == nil {
			data = &r
		}
		out := map[string]any{"run": data, "guidance_only": fix}
		if report.Version != 0 {
			out["diagnosis"] = report
		}
		if r.Baseline != 0 {
			v, e := runComparison(d, p, r)
			if e != nil {
				return e
			}
			out["diff"] = v
		}
		return emit(out)
	}
	if err == sql.ErrNoRows {
		fmt.Println("No matching completed run.")
		return nil
	}
	fmt.Printf("Run %d %q %s (exit %d). Node: %s\n", r.ID, r.Label, r.Status, r.Code, r.Node)

	if r.Status == "passed" {
		fmt.Println("Working baseline saved. No recovery needed.")
		return nil
	}
	if fix {
		fmt.Println("Recovery checklist. No actions executed.")
	}
	if r.Baseline == 0 {
		fmt.Println("No previous successful run for this command in this directory.")
	} else {
		fmt.Printf("Last successful run: %d\n", r.Baseline)
	}
	if len(report.Signals) > 0 {
		fmt.Println("Error categories:", strings.Join(report.Signals, ", "))
	}
	if len(report.Findings) == 0 || report.Findings[0].Level == "context" {
		fmt.Println("Cause unknown. Review the original error and verify the intended runtime.")
	}
	for i, f := range report.Findings {
		if !fix && i >= 3 {
			fmt.Printf("%d more findings. See runrelic fix --run %d.\n", len(report.Findings)-3, r.ID)
			break
		}
		fmt.Printf("\n%d. [%s] %s  %s\n   Check: %s\n", i+1, f.Level, f.ID, f.Evidence, f.Check)
		if fix {
			fmt.Printf("   Next: %s\n", f.Action)
		}
	}
	if r.Baseline != 0 {
		v, e := runComparison(d, p, r)
		if e != nil {
			return e
		}
		fmt.Printf("\n%d changes, %d unavailable comparisons.\n", len(v.Changes), len(v.Unknown))
		for _, u := range v.Unknown {
			fmt.Println("Unavailable:", u.Key)
		}
		fmt.Printf("Full comparison: runrelic diff --from %d --to %d\n", r.Baseline, r.ID)
	}
	return nil
}
