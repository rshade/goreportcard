# Go Report Card

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://github.com/rshade/goreportcard/blob/main/LICENSE)

A web application that generates a report on the quality of an open source Go project. It grades a module with `gofmt`, `go vet`, [revive](https://github.com/mgechev/revive), [gocyclo](https://github.com/fzipp/gocyclo), [staticcheck](https://staticcheck.io), [ineffassign](https://github.com/gordonklaus/ineffassign), [misspell](https://github.com/client9/misspell), and a license-file check.

The hosted site at goreportcard.com shut down on July 1, 2026. This tree runs on Go 1.27.5 for anyone who wants to grade repositories locally or self-host the service.

## Origin

This is a fork of [gojp/goreportcard](https://github.com/gojp/goreportcard), created by Herman Schaaf and Shawn Smith. The original project's sponsors and supporters are listed in its README.

## Installation

Go is pinned in `mise.toml`. That pin matches the `go` line in `go.mod`. `make install` installs the grader tools with `go install tool`, into `go env GOBIN`, or `$(go env GOPATH)/bin` when `GOBIN` is unset. Under mise, `GOBIN` is the `bin` directory of the pinned Go. That directory must come first on `PATH`, because grading runs whichever `staticcheck`, `revive`, and so on it finds there. A copy built with an older Go cannot read code that needs a newer one. `gofmt` and `go vet` come with the Go toolchain.

```bash
git clone https://github.com/rshade/goreportcard.git
cd goreportcard
mise install
make install
```

The cache is Badger v4. A database written by Badger v2 cannot be opened. Point `GRC_DATABASE_PATH` at an empty directory.

```bash
GRC_DATABASE_PATH=./db make start
```

The process listens on `:8000`. Open `http://localhost:8000`. Badge and report links use the host of each request; behind a proxy, set `-domain` to the public domain, which is served over https. Google Analytics is off unless `-google_analytics_key` is set.

The server runs the go command on untrusted modules, so it sets `GOPROXY=https://proxy.golang.org` (no `direct`), `GONOPROXY=none`, `GOENV=off` (the `go env -w` settings file is not read), `GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly`, and `CGO_ENABLED=0` unless those are already set. An operator-set `GOFLAGS` replaces `-mod=readonly`. Run it in a container or another sandbox: grading reads files that `replace` directives in a graded `go.mod` point to.

The Docker image is `golang:1.27.5-alpine`. It listens on port 8000 and stores the database and downloaded modules under `/data`.

## Command Line Interface

There is also a CLI available for grading applications on your local machine.

Example usage:

```bash
make install
go install ./cmd/goreportcard-cli
goreportcard-cli
```

The CLI also installs by module path, `go install github.com/rshade/goreportcard/cmd/goreportcard-cli@latest`. The grader tools still come from `make install` in a clone.

```text
Grade ........... A+ 97.7%
Files ................. 43
Issues ................ 11
gofmt ............... 100%
go_vet .............. 100%
staticcheck ......... 100%
gocyclo ............. 100%
ineffassign ......... 100%
revive ............... 74%
license ............. 100%
misspell ............ 100%
```

`goreportcard-cli -v` prints each finding under its check. `-d` sets the module directory. `-j` prints JSON. `-t 90` exits with status 1 when the grade is below 90 or any check could not run.

Grading never modifies the directory. It grades the `.go` files outside `vendor`, `testdata`, `Godeps`, `third_party`, and directories whose names begin with `.` or `_`, and it leaves out generated files. Findings that tools report in those files are dropped.

`go vet`, staticcheck, and ineffassign need every package under the module to load and compile, including `third_party` code and generated files. When one does not, for example without a `go.mod`, with a dependency that cannot be downloaded, or with a type error, those checks print `error` and are left out of the grade. The server sets `CGO_ENABLED=0`, so there a cgo package without a pure Go fallback does not compile.

## Contributing

Go Report Card is an open source project run by volunteers, and contributions are welcome! Check out the [Issues](https://github.com/rshade/goreportcard/issues) page to see if your idea has already been mentioned. Feel free to raise an issue or submit a pull request.

## Academic Citation

If you use Go Report Card for academic purposes, please use the following citation:

```text
@Misc{schaaf-smith-goreportcard,
    author = {Schaaf, Herman and Smith, Shawn},
    title  = {Go Report Card: A report card for your Go application},
    year   = {2015--},
    url    = {https://www.goreportcard.com/},
    note   = {[Online; accessed <today>]}
}
```

## License

The code is licensed under the permissive Apache v2.0 license. [Read this](https://tldrlegal.com/license/apache-license-2.0-(apache-2.0)) for a summary.
