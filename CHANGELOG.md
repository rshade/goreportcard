# Changelog

All notable changes to this project are documented in this file. The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Changed

- Require Go 1.27.5. `mise.toml` is the pin for local development and CI. The Docker image is `golang:1.27.5-alpine`. Renovate keeps those three on one pull request.
- Grade modules with `gofmt`, `go vet`, revive, gocyclo, staticcheck, ineffassign, and misspell directly. gometalinter and the archived golint are no longer used.
- staticcheck now counts toward the grade, with weight 0.15. It runs without its style checks, which revive covers. Grades can drop for code it flags.
- A check whose tool cannot load and compile the module's packages, for example without a `go.mod`, with a dependency that cannot be downloaded, or with a type error in any package, reports an error and is left out of the grade instead of scoring 0%. The CLI prints `error` for it, and `-t` fails when any check errored. The badge already shows `error` for such a module.
- Grading no longer modifies the graded directory. Generated files are not renamed; findings in files that are not graded are dropped instead.
- Directories whose names begin with `.` or `_` are not graded, matching the go command.
- Store cached reports in Badger v4. A Badger v2 directory cannot be opened; start with an empty `GRC_DATABASE_PATH`.
- `tools/db` opens the database at `GRC_DATABASE_PATH`, or the path given with `-db`, instead of always `/usr/local/badger`.
- Install grader binaries, errcheck included, with the Go tool directive (`go install tool`) instead of a vendored copy of each linter.
- The Docker image builds the server binary and runs it directly. It stores the database and downloaded modules under the `/data` volume, with `GRC_DATABASE_PATH=/data/db`.
- `check.Run` takes only the directory to grade.
- The module path is `github.com/rshade/goreportcard`, so the fork installs with `go install github.com/rshade/goreportcard/...`. Code importing `github.com/gojp/goreportcard` must update its imports.
- `-domain` defaults to empty, which builds badge and report links from the request host instead of goreportcard.com.
- `-google_analytics_key` defaults to empty, and no analytics script loads without it. It used to report to the original project's property.
- The report page uses the GA4 tag; the Universal Analytics script it loaded no longer works.
- Site links to GitHub point to `rshade/goreportcard`.

### Fixed

- Grading `-d .`, the CLI default, no longer grades files under `vendor`, `testdata`, `Godeps`, or `third_party`.
- The server grades modules whose zip has no `go.mod` by writing the `go.mod` the module proxy serves.

### Security

- The server runs the go command with `GOPROXY=https://proxy.golang.org`, `GONOPROXY=none`, `GOENV=off`, `GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly`, and `CGO_ENABLED=0` unless they are already set to a non-empty value. A graded module can no longer make the server fetch a dependency from a host its `go.mod` names, such as an internal address or one matching `GOPRIVATE` in the operator's `go env -w` settings, download another Go toolchain, or run the C compiler.
- The server rejects a `repo` that is not a valid module path. The module proxy resolves `../` in a path, so a path such as `evil.example/a/../../../../rsc.io/quote` downloaded a real module while naming a directory outside `_repos`, which grading wrote to, graded, and deleted if it existed. Such paths also got their own cache and high-score entries.
- A grade with an errored check does not change the high-score list: it is not added, and a listed repo keeps its last fully graded entry. Otherwise a module could skip the type-checking checks by failing to load and rank on the remaining ones, and a transient failure could knock a listed repo off.

### Removed

- The checked-in `vendor` directory.
- `check.GoTool`, `check.RenameFiles`, and `check.RevertFiles`.
