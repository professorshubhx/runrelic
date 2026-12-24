package main

import (
	"database/sql"
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"path/filepath"
	"regexp"
	"runrelic/internal/app"
	"runrelic/internal/store"
)

var version = "0.1.0"

func main() { os.Exit(execute()) }
func execute() int {
	code := 0
	started := false
	var id int64
	var limit int
	var from, to string
	var yes bool
	var machine, capture bool
	handle := func(c *cobra.Command, args []string) error {
		started = true
		code = 1
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		cwd, err = filepath.EvalSymlinks(cwd)
		if err != nil {
			return err
		}
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(dir, "runrelic")
		db, err := store.Open(dir)
		if err != nil {
			return err
		}
		defer db.Close()
		if c.Name() == "init" {
			if err = db.Register(cwd); err != nil {
				return err
			}
			fmt.Printf("Tracking %q in %q\nStores program name, directory, keyed argument digest, runtime versions, dependency fingerprints, Git metadata, declared key presence, timing and outcome. No command output.\n", cwd, dir)
			code = 0
			return nil
		}
		p, err := db.Find(cwd)
		if err == sql.ErrNoRows {
			return fmt.Errorf("run runrelic init in the project root first")
		}
		if err != nil {
			return err
		}
		if c.Name() == "run" {
			code = app.Run(db, p, args, capture)
			return nil
		}
		switch c.Name() {
		case "purge":
			err = db.Purge(p)
			if err == nil {
				fmt.Printf("Cleared history and named snapshots for %q. Registration retained.\n", p.Root)
			}
		case "snapshot":
			err = app.Snapshot(db, p, args[0])
		case "history":
			err = app.History(db, p, limit, machine)
		case "diff":
			err = app.Diff(db, p, from, to, machine)
		default:
			err = app.Why(db, p, id, machine, c.Name() == "fix")
		}
		if err == nil {
			code = 0
		}
		return err
	}
	root := &cobra.Command{Use: "runrelic", Short: "Compare commands with their last successful environment", SilenceUsage: true, SilenceErrors: true, Run: func(c *cobra.Command, a []string) { c.Help() }, Args: cobra.NoArgs}
	root.Version = version
	root.SetVersionTemplate("runrelic v{{.Version}}\n")
	root.Example = "  runrelic init\n  runrelic run -- npm test\n  runrelic why\n  runrelic fix --run 2"
	root.AddCommand(&cobra.Command{Use: "version", Short: "Print the RunRelic version", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) { fmt.Println("runrelic v" + version) }})
	root.CompletionOptions.DisableDefaultCmd = false
	run := &cobra.Command{Use: "run [--capture-errors] -- PROGRAM [ARGS...]", Short: "Record a command and its exit status", Example: "  runrelic run -- node --version", Args: func(c *cobra.Command, a []string) error {
		if c.ArgsLenAtDash() != 0 || len(a) == 0 || a[0] == "" {
			return fmt.Errorf("usage: runrelic run [--capture-errors] -- PROGRAM [ARGS...]")
		}
		return nil
	}, RunE: handle}
	why := &cobra.Command{Use: "why", Short: "Compare the latest completed run with its baseline", Args: cobra.NoArgs, RunE: handle, PreRunE: func(c *cobra.Command, a []string) error {
		if c.Flags().Changed("run") && id < 1 {
			return fmt.Errorf("run ID must be positive")
		}
		return nil
	}}
	why.Flags().Int64Var(&id, "run", 0, "completed run ID")
	why.Flags().BoolVar(&machine, "json", false, "emit JSON")
	snapshot := &cobra.Command{Use: "snapshot NAME", Short: "Save a named observation without running a command", Example: "  runrelic snapshot working", Args: func(c *cobra.Command, a []string) error {
		if len(a) != 1 || !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`).MatchString(a[0]) {
			return fmt.Errorf("use a 1-64 character snapshot name starting with a letter or digit, followed by letters, digits, dots, underscores or hyphens")
		}
		return nil
	}, RunE: handle}
	history := &cobra.Command{Use: "history", Short: "List completed project runs, newest first", Example: "  runrelic history --limit 5", Args: cobra.NoArgs, PreRunE: func(c *cobra.Command, a []string) error {
		if limit < 1 {
			return fmt.Errorf("limit must be positive")
		}
		return nil
	}, RunE: handle}
	history.Flags().IntVar(&limit, "limit", 20, "maximum number of completed runs")
	diff := &cobra.Command{Use: "diff", Short: "Compare stored observations, defaulting to the latest failure and its baseline", Example: "  runrelic diff --from name:working --to 2", Args: cobra.NoArgs, PreRunE: func(c *cobra.Command, a []string) error {
		if (c.Flags().Changed("from") || c.Flags().Changed("to")) && (from == "" || to == "") {
			return fmt.Errorf("supply both --from and --to")
		}
		return nil
	}, RunE: handle}
	diff.Flags().StringVar(&from, "from", "", "earlier run ID or name:NAME")
	diff.Flags().StringVar(&to, "to", "", "later run ID or name:NAME")
	for _, cmd := range []*cobra.Command{history, diff} {
		cmd.Flags().BoolVar(&machine, "json", false, "emit JSON")
	}
	run.Flags().BoolVar(&capture, "capture-errors", false, "classify stderr while forwarding it (changes terminal behavior)")
	fix := &cobra.Command{Use: "fix", Short: "Show recovery steps without executing them", Args: cobra.NoArgs, RunE: handle, PreRunE: why.PreRunE}
	fix.Flags().Int64Var(&id, "run", 0, "completed run ID")
	fix.Flags().BoolVar(&machine, "json", false, "emit JSON")
	purge := &cobra.Command{Use: "purge --yes", Short: "Delete all runs, reports and snapshots for this project", Args: cobra.NoArgs, PreRunE: func(c *cobra.Command, a []string) error {
		if !yes {
			return fmt.Errorf("deleting this project history requires --yes")
		}
		return nil
	}, RunE: handle}
	purge.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
	root.AddCommand(snapshot, history, diff, fix, purge)
	root.AddCommand(&cobra.Command{Use: "init", Short: "Register this directory", Args: cobra.NoArgs, RunE: handle}, run, why)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "runrelic:", err)
		if !started {
			fmt.Fprintln(os.Stderr, "See runrelic --help for usage.")
		}
		if !started {
			return 2
		}
		return code
	}

	return code
}
