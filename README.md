# RunRelic

**It worked yesterday. What changed?** RunRelic compares a failed command with its last successful run in the same directory. It highlights changes to runtimes, dependencies, environment keys, Git state and Docker Compose services.

RunRelic stores history locally. It only tracks commands you wrap, and `runrelic fix` prints suggestions without executing them.

## Try it in a project

After [installation](#install), open a trusted project with a working test command. This example uses npm.

```sh
runrelic init
runrelic run -- npm test
```

The first successful run establishes a baseline. Run the same command through RunRelic each time you test. If it fails, investigate with these commands.

```sh
runrelic why
runrelic diff
runrelic fix
```

For example, if your project pins Node 20 and your shell switches to Node 22, you might see this finding.

```text
1. [plausible] NODE_PIN  Node 22.4.0 conflicts with node.pin 20.
   Check: Run node --version and verify the project requirement.
```

A mismatch may predate the failure. Check the evidence before changing your environment.

## Install

For the **v0.1.0 beta**, use the [releases page](https://github.com/professorshubhx/runrelic/releases) when the assets are available. You can also [build from source](#build-from-source).

Download **three files** from the same release into one folder. Keep the original names. Choose `amd64` for Intel or AMD x64 and `arm64` for Apple silicon or Windows and Linux on ARM64.

| Platform | Binary (replace ARCH) | Installer | Checksum file |
|---|---|---|---|
| Windows | `runrelic_0.1.0_windows_ARCH.exe` | `install.ps1` | `checksums.txt` |
| macOS | `runrelic_0.1.0_darwin_ARCH` | `install.sh` | `checksums.txt` |
| Linux | `runrelic_0.1.0_linux_ARCH` | `install.sh` | `checksums.txt` |

Review the installer and run it from the download folder. The binaries are unsigned. The installer checks the binary against the supplied SHA-256 checksum, so use a trusted source for both.

**Windows PowerShell**

```powershell
.\install.ps1
& "$HOME\.local\bin\runrelic.exe" --version
```

**macOS and Linux**

```sh
sh ./install.sh
"$HOME/.local/bin/runrelic" --version
```

Expect `runrelic v0.1.0`. Add `$HOME/.local/bin` to your PATH to use the short command. Both installers accept the source and destination directories as positional arguments and replace an existing executable. Removing the executable leaves your history intact.

## Commands

| Command | Behavior |
|---|---|
| `runrelic init` | Register the current directory. Repeating this keeps existing history. |
| `runrelic run -- PROGRAM [ARGS...]` | Capture pre-run state and execute the program once. |
| `runrelic history --limit 5` | List completed runs newest first. The default limit is 20. |
| `runrelic why [--run ID]` | Explain the latest completed run or a selected run. Show up to three findings. |
| `runrelic fix [--run ID]` | Show all suggested checks and recovery steps for that run. |
| `runrelic snapshot NAME` | Save a named observation without changing the successful baseline. |
| `runrelic diff` | Compare the latest non-passing run with its original baseline, even after recovery. |
| `runrelic purge --yes` | Delete the current project's runs, reports and named snapshots. |
| `runrelic completion --help` | Set up Bash, Zsh, Fish or PowerShell completion. |

Use `--json` with `history`, `why`, `fix` or `diff`. Use `runrelic COMMAND --help` for individual options.

### Compare checkpoints

```sh
runrelic snapshot before
# Make a change, then capture the new state.
runrelic snapshot after
runrelic diff --from name:before --to name:after
```

Either side accepts a run ID from history or a snapshot reference such as `name:before`. Snapshot names are unique and case-sensitive within a project. Missing observations appear separately from confirmed changes.

### Collect error evidence

```sh
runrelic run --capture-errors -- npm test
```

Use this option for noninteractive commands. It pipes and forwards stderr, which can change terminal detection. RunRelic saves recognized categories and relevant refused loopback ports. The child may still print sensitive output to your terminal.

**Strong** findings include launch failures and mismatches supported by matching error signals. **Plausible** findings need verification. **Context** includes Git and dependency changes. Verify the cause before applying a change.

## How matching works

The nearest registered ancestor determines the project. A successful baseline must match the relative working directory, program and exact arguments. Changing arguments creates a separate history. Failed runs keep their original baseline. Without one, RunRelic can still check current requirements.

The child inherits the working directory and standard streams by default. RunRelic writes its summary to stderr and preserves normal child exit codes. Missing executables return 127, other launch errors 126 and invalid usage 2. Shell aliases and pipelines require an explicit shell. On Windows, standard npm installations are supported through Node and npm's JavaScript entry point. Custom batch shims are unsupported.

## What RunRelic observes

- **Node and Python** — Runtime versions on PATH, virtual environment presence, version pins and fingerprints of recognized manifests and lockfiles up to 4 MiB each. Numeric Node pins are checked. Complex engine ranges are left unevaluated. Wrappers may select another interpreter.
- **Environment** — The nearest `.env.example` selects key names. Shell and sibling `.env` presence are tracked separately. Empty assignments count as present. Only simple single-line assignments are supported, up to 256 KiB per file. Variable values and dotenv file hashes are excluded.
- **Git** — HEAD, branch fingerprint or detached state, and a dirty flag. Submodules are ignored.
- **Docker Compose** — The nearest standard Compose file triggers a read-only `docker compose -f FILE ps --all --format json` query using your active Docker context. Use a local context for offline operation. RunRelic records service names, aggregate states and published TCP ports. A running replica takes precedence. Missing containers alone do not establish a stopped service.

External probes share a 750 ms deadline. Large Git or Compose output, slow mounted filesystems and unavailable tools can leave observations unknown. Compose overrides and custom file lists are outside the probe. RunRelic never starts services.

## Privacy and cleanup

There is no telemetry. The local SQLite database is **unencrypted**. It stores project paths, executable basenames, keyed argument digests, project keys, timing, outcomes, observations and diagnostic reports. Raw argument lists and command output are excluded. Avoid secrets in paths, snapshot names and executable names.

| Platform | Default database path |
|---|---|
| Windows | `%APPDATA%\runrelic\history.db` |
| macOS | `~/Library/Application Support/runrelic/history.db` |
| Linux | `$XDG_CONFIG_HOME/runrelic/history.db` or `~/.config/runrelic/history.db` |

RunRelic keeps the latest 100 completed runs per project plus referenced successful baselines. Named snapshots and abandoned pending runs remain until purge. Wait for active commands to finish before using `runrelic purge --yes`. It keeps project registration and does not securely erase storage.

## Build from source

Use Go 1.26.1 or a compatible newer version. From the repository root, run the following.

```sh
go mod download
go vet ./...
go test ./...
go build -o runrelic ./cmd/runrelic
./runrelic --version
```

On Windows use `go build -o runrelic.exe ./cmd/runrelic` and `.\runrelic.exe --version`. To benchmark 50 warm pairs with Node.js and Python 3 installed, run `python scripts/benchmark.py ./runrelic` with the appropriate executable path.

## Feedback and license

[Report an issue](https://github.com/professorshubhx/runrelic/issues) with your OS, architecture, version, sanitized reproduction and expected behavior. Review paths, key names and service names before sharing. Never attach a live history database.

[Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md) · [MIT license](LICENSE)
