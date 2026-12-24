package runner

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

func Run(args []string, stream io.Writer) (int, string) {
	c := exec.Command(args[0], args[1:]...)
	if runtime.GOOS == "windows" {
		switch strings.ToLower(filepath.Ext(c.Path)) {
		case ".cmd", ".bat":
			dir := filepath.Dir(c.Path)
			script := filepath.Join(dir, "node_modules", "npm", "bin", "npm-cli.js")
			node := filepath.Join(dir, "node.exe")
			_, nerr := os.Stat(node)
			_, serr := os.Stat(script)
			if c.Err == nil && strings.EqualFold(filepath.Base(c.Path), "npm.cmd") && nerr == nil && serr == nil {
				c = exec.Command(node, append([]string{script}, args[1:]...)...)
				break
			}
			fmt.Fprintln(os.Stderr, "runrelic: batch shims unsupported. Use node.exe with a script path instead.")
			return 126, "launch-error"
		}
	}
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = stream
	if stream != os.Stderr {
		c.WaitDelay = time.Second
	}
	// Foreground console interrupts reach the child as well as RunRelic.
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)
	if err := c.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "runrelic: cannot launch program")
		if errors.Is(err, exec.ErrNotFound) || os.IsNotExist(err) {
			return 127, "launch-error"
		}
		return 126, "launch-error"
	}
	err := c.Wait()
	select {
	case <-interrupt:
		return 130, "interrupted"
	default:
	}
	if err == nil {
		return 0, "passed"
	}
	if c.ProcessState == nil {
		return 1, "failed"
	}
	code := c.ProcessState.ExitCode()
	if code < 0 && runtime.GOOS != "windows" {
		if ws, ok := c.ProcessState.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal()), "interrupted"
		}
		return 1, "failed"
	}
	return code, "failed"
}
