# RunRelic v0.1.0 · Public beta

**It worked yesterday. What changed?** RunRelic compares a failed command with the last successful execution of the same arguments in the same project directory. It stores local observations in SQLite and suggests checks. You decide what to change.

## Install

Choose Windows, Linux or macOS (darwin) and AMD64 or ARM64. Download the matching runrelic_0.1.0 binary, checksums.txt and the installer for your platform from the same trusted release. Keep the original filenames together. Review the script before running it. The checksum detects corruption, not a compromised release.

| Platform | Run in the download folder |
|---|---|
| Windows PowerShell | `./install.ps1` |
| Linux or macOS | `sh ./install.sh` |

Both scripts verify the binary, check its version and replace RunRelic under ~/.local/bin. They accept the source folder and destination folder as optional positional arguments. Add the destination to PATH or invoke the installed executable by path. Remove that executable to uninstall. Project data is retained separately. Binaries are unsigned. Build from source if local execution policies require it.

## First project

~~~sh
runrelic --version
runrelic init
runrelic run -- npm test
runrelic history
runrelic why
runrelic fix
~~~

Run init once in a trusted project. Repeat the wrapped command after a change. A first failure may have no baseline. A later success becomes the new baseline. Use runrelic why --run ID to revisit a specific failure. RunRelic only observes commands you wrap. Use runrelic completion --help for Bash, Zsh, Fish and PowerShell setup.

| Command | Purpose |
|---|---|
| init | Register the current directory |
| run -- PROGRAM | Record state and preserve the child exit status |
| snapshot NAME | Save a manual checkpoint |
| history | Show recent completed commands |
| diff | Compare stored states |
| why | Rank possible explanations |
| fix | Read suggested recovery steps |
| purge --yes | Delete this project's history and snapshots |

For bugs, include the version, OS, architecture, sanitized reproduction and expected result. Review reports for paths, service names and environment key names before sharing. Never attach a live history database. See [contributing](CONTRIBUTING.md) and [release notes](CHANGELOG.md).

## Try the Windows build

Open PowerShell in the folder containing runrelic.exe. This demo uses Node.js and a temporary project. The same command passes once and then exits with code 17.

```powershell
$runrelic = (Resolve-Path .\runrelic.exe).Path
$demo = New-Item -ItemType Directory -Path (Join-Path $env:TEMP ([guid]::NewGuid()))
Push-Location $demo.FullName
try {
  & $runrelic init
  Set-Content demo.js 'process.exit(0)'
  & $runrelic run -- node demo.js
  Set-Content demo.js 'process.exit(17)'
  & $runrelic run -- node demo.js
  $LASTEXITCODE
  & $runrelic why
  & $runrelic why --json
} finally { Pop-Location }
```

Expect the second run to refer to the first. The Node version is unchanged in this example, so RunRelic reports that the cause is unknown. To see a version difference, switch active Node installations between runs. The demo leaves its temporary project and local records available for inspection.

## Build from source

Use Go 1.26.1 or compatible newer Go. Run these commands from the module root.

```sh
go mod download
go test ./...
go vet ./...
go build -o runrelic.exe ./cmd/runrelic
```

On Linux or macOS use -o runrelic and invoke ./runrelic. Build the executable before testing exit codes because go run wraps the child's status.

## Usage

Run runrelic init in a trusted project. It registers the project without writing into the source tree. Registering it again keeps history. The nearest registered ancestor wins.

- runrelic run -- PROGRAM [ARGS...] inherits stdin, stdout, stderr and the working directory. RunRelic prints its own summary to stderr. Shell aliases and pipelines are not interpreted.
- runrelic why selects the most recently completed run in this project. Use runrelic why --run 2 to revisit a particular completed run. Add --json for machine-readable output.
- A baseline matches the project, relative directory and exact command arguments. A later success never rewrites an earlier failure's comparison. An interrupted or abandoned run cannot establish a baseline.
- Missing programs return 127, launch errors 126 and usage errors 2. Database errors before registration lookup can prevent launch. Once the child starts, recording errors do not replace its result.

## Phase 2 workflow

Run the following from a registered project. Replace runrelic with the path to the executable if needed.

~~~sh
runrelic snapshot working
runrelic run -- npm test
runrelic history --limit 5
runrelic snapshot current
runrelic diff --from name:working --to name:current
runrelic diff --from name:working --to 1 --json
runrelic diff
~~~

Use an actual run ID from history in place of 1. Either side accepts a run ID or name:NAME. Names are case-sensitive and unique per project. A snapshot records the state at invocation. It cannot replace a successful command baseline. A run records the state immediately before execution.

With no arguments, diff selects the most recent completed non-passing run and its pinned success, even after a later recovery. If either is missing, RunRelic explains why the comparison is unavailable. In contrast, why always opens the latest completed run by default. History lists up to 20 completed runs in reverse completion order and excludes manual snapshots. Add --json to diff, history or why for structured output. Full fingerprints appear in JSON.

### Collected metadata

- Each language uses the nearest directory with one of its recognized project files, stopping at the registered root. RunRelic fingerprints Node and Python manifests, pins and lockfiles up to 4 MiB each. It records numeric .nvmrc and .python-version pins and simple package.json engines.node expressions. It does not evaluate range compatibility.
- RunRelic checks Node and Python on PATH and records whether VIRTUAL_ENV is set to a nonempty value. The Python probe prefers python3 when that is the requested program. An explicit interpreter path or wrapper may select a different runtime.
- Git reports HEAD, a branch fingerprint or detached state, and a dirty flag. Submodules are ignored. Large status output, timeouts and inaccessible repositories can leave comparisons unavailable.
- The nearest .env.example selects keys for separate shell and sibling .env presence checks. Only simple single-line NAME= and export NAME= syntax is supported. An empty assignment counts as present. Values and dotenv file hashes are never recorded. The size limit is 256 KiB per dotenv file.
- RunRelic skips reading symlinked project files. Unknown and unobserved fields appear separately from confirmed changes. An unobserved field may belong to an older schema or an undeclared key.

## Storage and limits

RunRelic uses a single local SQLite database under the Go user configuration directory, normally %APPDATA%\runrelic\history.db on Windows. It stores project paths, relative directories, executable basenames, keyed argument digests, project keys, run times, outcomes and environment observations. It does not store raw argument lists or command output. The database is unencrypted. Avoid secrets in paths or executable names. Automatic retention applies after each completed run. No telemetry.

Migrations preserve existing runs until retention applies. Legacy comparisons can only compare Node versions. External probes share a 750 ms deadline. PATH can differ from the runtime used by a particular script. On Windows standard npm.cmd layouts use adjacent node.exe and node_modules/npm/bin/npm-cli.js directly. Custom batch shims are unsupported. Console interrupts rely on a shared foreground console. Direct signals to the wrapper alone are not forwarded.

The comparison engine reports observed changes without inferring causes. Recovery is guidance only. No background monitoring or automated repair runs.

## Platform checks

CI runs the helper-process workflow, storage tests, vet, build and npm smoke test on Windows, Linux and macOS. Before publishing, manually run a long-lived foreground child, press Ctrl+C, then check that it stopped and runrelic why does not report a success. Repeat in a path containing spaces.



## Phase 3 diagnosis

~~~sh
runrelic run --capture-errors -- npm test
runrelic why
runrelic fix
runrelic fix --run 2 --json
~~~

Capture is optional. Use it with noninteractive commands because piping stderr can affect terminal detection. RunRelic forwards stderr and saves recognized categories only. The child may print secrets to your terminal. Categories include unsupported engines, missing Python modules, connection refusal and missing environment variables.

Strong evidence requires corroboration for runtime mismatches. Explicit launch failures are also strong. Plausible findings need verification. Git and dependency changes provide context. Numeric Node pins and simple numeric engines are checked. Complex ranges are left unevaluated. A reported mismatch may predate the failure. Connection refusal alone cannot identify a stopped service.

The v3 migration adds versioned reports. Earlier runs are evaluated from stored observations without error categories. Both why and fix default to the latest completed run. Use --run ID to revisit an earlier failure. Why shows up to three findings. Fix lists all checks and suggested steps without executing them.


## Phase 4

When a standard compose.yaml, compose.yml, docker-compose.yaml or docker-compose.yml is found between the current directory and registered root, RunRelic queries the nearest file with docker compose -f FILE ps --all --format json. It uses your active Docker context. Only use trusted projects and a local Docker context for offline operation. Custom file lists and override files are outside this probe. The probe shares the external probe deadline and a 64 KiB output cap. Missing Docker, timeouts and invalid responses produce unknown status.

The snapshot stores service names, aggregated running or stopped state and published TCP ports. A running replica takes precedence. A stopped service previously running is plausible evidence. With --capture-errors a matching refused loopback port can raise it to strong. Missing containers alone do not count as stopped. RunRelic never starts services.

After each completion the project retains its newest 100 completed runs plus success records referenced by those runs or pending runs. Named snapshots survive automatic cleanup. Abandoned pending rows remain until purge. Reports are deleted with their runs. SQLite can reuse freed pages. Cleanup does not securely erase data or guarantee smaller files.

Run runrelic purge --yes only when ready to remove all runs (including pending runs), reports and named snapshots for the nearest registered project. Wait for active commands to finish first. Registration remains intact.

### Benchmark

From this source directory run python scripts/benchmark.py ../runrelic.exe with Node and Python 3 installed. The script uses temporary project and configuration directories, measures the first invocation separately and alternates execution order for 50 warm pairs. Added latency uses per-pair differences and nearest-rank p95.

Windows AMD64, Node v26.15.1, empty package.json and a successful test.js, no Compose or Git repository. First direct and wrapped invocations took 67.6 and 239.5 ms respectively.

| Warm time in ms | Median | p95 |
|---|---:|---:|
| Direct | 68.1 | 74.4 |
| Wrapped | 238.3 | 261.8 |
| Added | 169.7 | 191.6 |


## License

[MIT](LICENSE)
