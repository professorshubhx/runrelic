# Contributing

Run gofmt on edited files, go vet ./... and go test ./... with the Go version in go.mod. For installer tests build with go build -o runrelic.exe ./cmd/runrelic then run python scripts/test_install.py. Use temporary projects and synthetic secrets. Include regression tests for changed behavior.

## Release checklist

Confirm the project's license and third-party notices before distribution. Review CI for all three systems and the Linux Compose smoke test. Run goreleaser check. A v0.1.0 tag pushed to GitHub triggers a draft prerelease. Check the six binaries and checksums against the installer filenames. Test a clean install, interrupt handling and migration on disposable databases. Review the draft manually before publication.
