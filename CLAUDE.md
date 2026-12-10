# Go Report Card

Self-hosted report card for Go modules, maintained as the `github.com/rshade/goreportcard` module after the upstream `gojp/goreportcard` was archived. The public site shut down on July 1, 2026. This tree targets Go 1.27.5.

`mise.toml` pins Go. The `go` line in `go.mod` must stay equal to it. CI installs that pin with `jdx/mise-action` and fails if the two differ. `renovate.json` groups updates to the mise pin, the `go` directive, and `golang` in the Dockerfile. Renovate's built-in mise manager reads `mise.toml`; the `go` directive needs the opt-in `rangeStrategy: bump` rule, because Renovate does not bump it by default.

## Checks

`check.Run` grades a directory. Enabled checks are gofmt, go vet, revive, gocyclo, license, misspell, ineffassign, and staticcheck. errcheck is implemented and left disabled.

Each check describes its program with a `tool` value (`check/tool.go`); `runTool` runs it. Package-wide tools (`go vet`, staticcheck, revive, ineffassign, errcheck) run with `./...` inside the module, which already skips `vendor`, `testdata`, and directories starting with `.` or `_`. gofmt, gocyclo, and misspell receive the file list in chunks of 200.

Grading never modifies the graded directory. `GoFiles` decides what is graded; `summarize` drops findings in any other file, which is how `Godeps`, `third_party`, and generated files are excluded. Do not reintroduce renaming or moving files: it broke `//go:embed testdata/...`, left the user's directories moved after Ctrl-C, and leaked directories on the server.

Tools marked `typeChecked` run only when `go list -e -test -export ./...` loads and compiles every package. Otherwise the check returns an error, and `Run` leaves errored checks out of the average. A missing dependency would otherwise show up as an ordinary `file:line:col:` finding from `go vet` and staticcheck. `-export` catches type errors: a type-checking tool prints only the type error for a package that does not compile, and that error is dropped when its file is not graded, so a broken generated file would let the package skip analysis. The gate covers all of `./...`, not only packages with graded files, on purpose: `go vet` stops at any package that fails to load and reports nothing else, so a broken unimported `third_party` package would otherwise disable it.

The server writes the proxy's `go.mod` into a downloaded module that has none (`download.ensureGoMod`). `main.setUntrustedGoEnv` sets `GOPROXY` without `direct`, `GONOPROXY=none`, `GOENV=off`, `GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly`, and `CGO_ENABLED=0` for the server only, unless already set to a non-empty value (the go command treats empty as unset). With `direct`, or with a module path matching `GOPRIVATE`, including one from the `go env -w` file, a graded `go.mod` makes the server fetch from the host it names. The load gate's `-export` compiles the graded code, so cgo would run the C compiler on it, and a C `#include` of a server file can print that file in an error shown on the report. The CLI keeps the user's environment because it grades their own, possibly private, code.

Every `repo` from a request must pass `download.CheckModulePath` before it reaches the cache or the filesystem (`newChecksResp`, `ProxyDownload`). The proxy resolves `../` in a path and clamps at its root, while `filepath.Join` resolves it from `_repos/src`, so `evil.example/a/../../../../rsc.io/quote` downloads `rsc.io/quote` and names a directory outside `_repos`, which grading then reads and deletes.

Errored grades leave the high-score list untouched (`updateHighScores`): not added, and a listed repo keeps its last full grade. Since errored checks leave the average, failing to load would otherwise raise a grade; removing entries on error would let a transient failure delist a repo. Never log the values of `GOPROXY` and similar variables: they can carry credentials.

Tools are declared in the `tool` block of `go.mod`. `make install` runs `go install tool`, which installs into `go env GOBIN` (under mise, the pinned Go's `bin` directory, not `$GOPATH/bin`). Grading runs whatever is first on `PATH`; a stale copy built with an older Go fails with "export data version" errors. `gofmt` and `go vet` come from the Go toolchain.

The check tests run the real tools, so `make install` must come first. `check/testdata/embedmod` and `testrepo@v0.1.0` are modules with their own `go.mod`.

staticcheck runs with `-checks=all,-ST*` so its style checks are not counted twice with revive. revive always gets `-config` with its own defaults (`reviveConfig`): without it, revive reads `revive.toml` from its working directory, the graded module, which could switch every rule off. staticcheck ignores a module's `staticcheck.conf` checks because `-checks` overrides them.

## Runtime

The server listens on `:8000`. Badge and report links use the request host unless `-domain` is set. Analytics load only when `-google_analytics_key` is set; handlers pass the flag's value, not the pointer, so the templates' `[[ if ]]` works. `GRC_DATABASE_PATH` is the Badger v4 directory (default `/usr/local/badger`); `tools/db` reads it too, or `-db`. v2 data is not readable. Downloads come from the module proxy and are unzipped under `_repos/src`.

`make lint` is gofmt, `go vet`, staticcheck, and misspell. `make test` is `go test ./...`.

## Known gaps

Not fixed yet; check before relying on the behavior.

- Files in a nested module (a directory with its own `go.mod`) are graded, but the package-wide tools run on `./...` from the root, which stops at nested modules, so `go vet`, staticcheck, and ineffassign never analyse them and they pass. Fixing it means running those tools once per module.
- ineffassign is skipped on modules with more than 100 graded files and scores 100%, the same size at which the high-score list starts.
- A timed-out tool's own process is killed, but the processes it started keep running; `WaitDelay` only stops the grade from waiting for them. Killing the process group needs per-platform code.
- `handlers/checks.go` registers the cleanup of the extracted module after the `check.Run` error return, so a failed grade leaves its files in `_repos/src`.
- Templates use `text/template`, which escapes nothing. The request `Host` reaches `report.html` only after `net/http` rejects hosts containing `"` or `<`, and only in that request's own response.
- An operator-set `GOFLAGS` replaces the server's `-mod=readonly`.
