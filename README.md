# RunRelic

[![Cross-platform CI](https://github.com/professorshubhx/runrelic/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/professorshubhx/runrelic/actions/workflows/ci.yml)
[![Native ARM64](https://github.com/professorshubhx/runrelic/actions/workflows/arm64.yml/badge.svg?branch=main)](https://github.com/professorshubhx/runrelic/actions/workflows/arm64.yml)
[![macOS quick install](https://github.com/professorshubhx/runrelic/actions/workflows/quick-install.yml/badge.svg?branch=main)](https://github.com/professorshubhx/runrelic/actions/workflows/quick-install.yml)

**It worked yesterday. What changed?** RunRelic remembers your environment when a command succeeds. If that command fails later, `runrelic why` shows what changed and suggests where to look.

[Install](#install) · [Compatibility](#compatibility) · [Watch the demo](#watch-the-demo) · [Try it](#try-it) · [Commands](#commands) · [Privacy](#privacy-and-cleanup)

## Install

Pick the terminal you use. **For Kali or Ubuntu in WSL, use the Linux instructions inside WSL.** You don't need Go, an account or administrator access.

The [shell installer](scripts/quick-install.sh) and [PowerShell installer](scripts/quick-install.ps1) download RunRelic **v0.1.0 beta** for AMD64 or ARM64. They verify the binary against a pinned SHA-256 checksum and replace any existing RunRelic executable in your user bin folder. Review the script before running it. The binaries are unsigned.

### Linux, WSL and macOS

Paste this block into Bash or Zsh. It requires `curl`.

```sh
curl -fsSL https://raw.githubusercontent.com/professorshubhx/runrelic/c77b99c913d4b01ed4593308b684d77ec3e898a3/scripts/quick-install.sh -o quick-install.sh &&
  sh quick-install.sh &&
  export PATH="$HOME/.local/bin:$PATH" &&
  runrelic --version
```

To keep the command available in new terminals, add this line once to `~/.bashrc` for Bash or `~/.zshrc` for Zsh.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

### Windows PowerShell

```powershell
$url = 'https://raw.githubusercontent.com/professorshubhx/runrelic/c77b99c913d4b01ed4593308b684d77ec3e898a3/scripts/quick-install.ps1'
Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile .\quick-install.ps1 -ErrorAction Stop
.\quick-install.ps1
$env:Path = "$HOME\.local\bin;$env:Path"
runrelic --version
```

For future terminals, add `%USERPROFILE%\.local\bin` to your **user** Path in Windows Environment Variables. If your computer blocks scripts, use the manual option below.

**Expected result** — `runrelic v0.1.0`

<details>
<summary>Manual download, troubleshooting and uninstall</summary>

Get the binary and `checksums.txt` from the [v0.1.0 release](https://github.com/professorshubhx/runrelic/releases/tag/v0.1.0). Use `amd64` for Intel or AMD x64 and `arm64` for Apple silicon or ARM64 PCs. Select `linux` for WSL, `darwin` for macOS and `windows` for Windows.

Compare the file's SHA-256 with its entry in `checksums.txt` using `sha256sum` on Linux, `shasum -a 256` on macOS or `Get-FileHash` in PowerShell. Stop if they differ. Rename the verified file to `runrelic` or `runrelic.exe`, move it to a folder on PATH and run `chmod +x runrelic` in that folder on Linux or macOS.

- **Command not found?** Try `~/.local/bin/runrelic --version` or PowerShell's `& "$HOME\.local\bin\runrelic.exe" --version`. If that works, check PATH.
- **Already downloaded the release installers?** The older `install.sh` and `install.ps1` expect the original binary and `checksums.txt` beside the script. The quick installers above fetch the binary for you.
- **Uninstall** by removing the executable. Your history stays on disk. See [privacy and cleanup](#privacy-and-cleanup) to remove project records first.

</details>

## Compatibility

RunRelic **v0.1.0 beta** was installed and run natively on all six targets below. Each check verified the installed version and recorded a successful command.

| Operating system | AMD64 (x86-64) | ARM64 |
|---|---|---|
| Windows | ✅ Verified | ✅ Verified |
| Linux (including Kali WSL on x86-64) | ✅ Verified | ✅ Verified |
| macOS | ✅ Verified (Intel) | ✅ Verified (Apple silicon) |

The badges above track current workflows on `main`. For the recorded test results, see [cross-platform CI](https://github.com/professorshubhx/runrelic/actions/runs/51597151449), [Windows and Linux ARM64](https://github.com/professorshubhx/runrelic/actions/runs/51597151253) and [both macOS installers](https://github.com/professorshubhx/runrelic/actions/runs/51596282565).

## Watch the demo

See a successful run, a missing environment variable and the recovery in Kali WSL. This silent terminal walkthrough shortens the output for readability.

[![RunRelic installation and first diagnosis in Kali WSL](docs/quickstart.gif)](docs/quickstart.mp4)

[Download the MP4](https://raw.githubusercontent.com/professorshubhx/runrelic/main/docs/quickstart.mp4)

## Try it

In a trusted project, register the folder once and wrap a command that normally works. Replace `npm test` with your own command, such as `python -m pytest`.

```sh
runrelic init
runrelic run -- npm test
```

Repeat the same wrapped command after a change. If it fails, use these two commands.

```sh
runrelic why
runrelic fix
```

**RunRelic only observes commands you wrap.** The first success gives it a reference point. `fix` prints a checklist and leaves your system unchanged.

<details>
<summary>Reproduce the video without an existing project (Linux, WSL or macOS)</summary>

Open a fresh terminal with RunRelic on PATH. The first block creates a temporary project and a fictional URL. Only use this example with dummy values because `printenv` prints the value.

```sh
cd "$(mktemp -d)" || exit
runrelic init
echo 'API_URL=' > .env.example
export API_URL=https://example.invalid
runrelic run -- printenv API_URL
```

Now remove the key and repeat the command. This run **should fail**.

```sh
unset API_URL
runrelic run -- printenv API_URL
runrelic why
```

Look for `ENV_MISSING` and `shell.API_URL was present and is now absent.` Restore the key and check again.

```sh
runrelic fix
export API_URL=https://example.invalid
runrelic run -- printenv API_URL
```

The third run should pass. Close the demo terminal to discard the shell changes. The temporary folder and local history remain available for inspection.

</details>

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

## Run CI manually

Maintainers can open [Actions → Go](https://github.com/professorshubhx/runrelic/actions/workflows/ci.yml), choose **Run workflow**, select a branch and start the Windows, Linux and macOS checks. Pushes and pull requests that change only this README skip the full suite. To retry a cancelled runner job, open the original run and use **Re-run jobs**.

## Feedback and license

[Report an issue](https://github.com/professorshubhx/runrelic/issues) with your OS, architecture, version, sanitized reproduction and expected behavior. Review paths, key names and service names before sharing. Never attach a live history database.

[Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md) · [MIT license](LICENSE)
