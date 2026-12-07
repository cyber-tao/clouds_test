# Clouds Test

Go CLI for measuring IPv4 ICMP latency from the user's computer to published cloud endpoints. Go 1.26+; no C toolchain required. Windows uses the system ICMP API; macOS and Linux use the system `ping`.

- From the project root, run `go vet ./...` and `go build -o dist/clouds-test .` (use `dist/clouds-test.exe` on Windows). Prefer a loopback CSV with `--file` for smoke tests; avoid bulk public probes in CI.
- `cloud_servers.csv` is the only bundled server list. Keep the `cloud,location,endpoint` header and documented regional provenance. The CLI updates the list independently of the binary; HTTP or validation failures fall back to cache or the bundled snapshot.
- `scripts/run-clouds-test.sh` and `scripts/run-clouds-test.ps1` are public launchers. Keep their asset names and checksum format aligned with `scripts/package-release.sh`. The tag workflow checks and publishes all assets before running the public launchers.
- Keep the English and Simplified Chinese READMEs in sync when changing the CLI, endpoint sources, launcher, or release process. Preserve existing user changes and keep machine-local files out of releases.
