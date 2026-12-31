# go-preset-ianf-strict-2

The dependencies and settings that Go projects on the ianf-strict-2 setup share.
It replaces go-ianf-strict-baseline.

## What it is

A preset: it groups other modules and holds no check of its own. It names and
pins the tools, analyzers and settings a project gets, and holds as little of its
own as it can: analyzers, generators and verifiers
live in their own modules. Its only Go code is the programs that run those
analyzers: one for each way the analyzers that only report load packages, with
test files or without, and one for the fixers, the analyzers that fix every
report they make, so that each analyzer runs once however many addons require
it, and the analyzers that share a library analyzer, such as struct-roles,
share one instance of it. Its tasks run the program without test files with
`go run`, and build the program with test files and run it as `go vet`'s
vettool, so that the build cache keeps what it finds in each dependency between
runs. `fix` runs the fixers with `-fix`, which writes their fixes and prints
nothing, and `fix:check` runs them without it, to report what a fix would
change. They have a program of their own because `-fix` drops a report without a fix unseen; each fixer's own tests
check that every report it makes carries one. While the analyzers are
unpublished Go finds them only in the shared workspace (see Local
development): this module's `go.mod` doesn't require them yet, so nothing pins
their versions. What it adds is organised by
addon, as [code-rulebook](https://github.com/ianflanagan1/code-rulebook)'s
vocabulary defines them in `rulebook/vocabulary/addons/go.yaml`, so that the
ianf-strict-2 setup's list of Go addons and this preset's contents name the
same things, and code-rulebook could later generate them.

## What a project gets

| File | What it holds | How a project uses it |
|---|---|---|
| `plugin.json` | The devbox packages (Go, golangci-lint, go-task, coupled, guardrail-integrity) and environment | `"include": ["path:<preset>/plugin.json"]` in its `devbox.json` |
| `Taskfile.project.yml` | `setup`, `pre-commit`, `check`, `fix`, `fix:check`, `lint`, `analyze`, `test:unit`, `test:all` (alias `test`), `purity-report` and `throw-report`, each run in the project's directory | Each task in its `Taskfile.yml` runs `task -t <preset>/Taskfile.project.yml <task>` |
| `.config/.golangci.yml` | The linters and their settings | The preset's tasks pass it to golangci-lint with `--config` |
| `.config/guardrail-integrity.toml` | What must hold in a project for the preset's checks to apply to it, with the message for each failure | `lint` passes it to [guardrail-integrity](https://github.com/ianflanagan1/guardrail-integrity) |
| `.github/workflows/check.yml` | CI: `devbox run -- task check` on each push and pull request, each action pinned by commit SHA | A reusable workflow: a project's workflow job `uses: ianflanagan1/go-preset-ianf-strict-2/.github/workflows/check.yml@<commit SHA>`. It can't pass until the analyzers are published, since CI has no shared workspace |
| `cmd/go-preset-ianf-strict-2-without-test-files`, `cmd/go-preset-ianf-strict-2-with-test-files`, `cmd/go-preset-ianf-strict-2-fixers` | The programs that run the custom analyzers, wired in `ianfstrict2/` | The preset's `analyze` task runs the first with `go run` and the second as `go vet -vettool`, in any order; `fix` runs the third with `-fix`, and `fix:check` without it |

A project finds the preset's directory with
`go list -m -f '{{.Dir}}' github.com/ianflanagan1/go-preset-ianf-strict-2`, which
gives the local clone in the workspace and the module cache's copy once the
preset is published and pinned. basicimporter's `Taskfile.yml` is the example
to copy.

`plugin.json` also pins the exact Go release, `GOTOOLCHAIN`, beside the Go
package whose minor version it must match, so a project's `devbox.json` holds
only the `include`.

A project can't add its own golangci-lint settings, since golangci-lint reads
one config file.

| Task | Runs |
|---|---|
| `fix` | Every auto-fixer, fixes applied: `golangci-lint fmt`, the custom fixers with `-fix`, `golangci-lint run --fix` (keeping only its fixes: a finding neither prints nor fails) `go mod tidy`, and the preset's own `.githooks/pre-commit` copied to the project's, made executable. The hook only runs `task pre-commit`, so every project commits it byte for byte. It fails only when a tool errors, never on a finding it can't fix |
| `fix:check` | The same fixers without fixing: the custom fixers reporting, `golangci-lint fmt --diff`, `go mod tidy -diff`, and a comparison of `.githooks/pre-commit` with the preset's. It fails if any would change a file |
| `lint` | `guardrail-integrity`, which fails with how to include `plugin.json` where it isn't installed, makes the pinned-toolchain check and, unless `CI=true`, checks that git looks for hooks in `.githooks`, which `task setup` sets in each clone: without it every commit skips `pre-commit`; the check that nothing imports a package under `testdata/`; and `coupled`, over the whole repository, which the project may be a directory of |
| `analyze` | `go vet`, `golangci-lint run`, the custom analyzers that only report, govulncheck, and deadcode (in a module with a program in `cmd/`, every function under `cmd/` and `internal/` must be reachable from one) |
| `test:unit` | `go test -race ./...` |
| `test:all` (alias `test`) | `go test -race -tags integration ./...`: every test, including those behind the `integration` build tag, which need real outside services. golangci-lint lints those files in `analyze` too |
| `pre-commit` | `fix`, `lint`, `analyze`, `test:unit`, in that order: the fast local gate a project's git pre-commit hook runs |
| `check` | `fix:check`, `lint`, `analyze`, `test:all`: for CI, and changes nothing |

In `fix`, `golangci-lint fmt` runs first because it alone works on code that
doesn't type-check, and goimports adds a missing import (one a rebase
dropped, say) that the custom fixers and the linters need to type-check the
package; `golangci-lint run --fix` applies the formatters again, so they tidy
what the custom fixers wrote. Both tidy steps are skipped, with a
notice, while the project is in the shared workspace: `go mod tidy` ignores
`go.work`, so it looks for every unpublished module and fails.

## Libraries

Libraries that do a job most projects would otherwise write by hand, or that
make complying with the checks easier. No check requires one. A project imports
a library directly, as a dependency in its own `go.mod`; the preset never
re-exports one.

| Library | What it's for | When to use it |
|---|---|---|
| [closeresourceafteruse](https://github.com/ianflanagan1/closeresourceafteruse) | Closes a resource once after using it, and returns the error of the close, which `defer file.Close()` drops and go-analyzer-no-unused-errors reports | In a function that opens an `io.Closer`, such as a file or an HTTP response's body, and closes it before returning: `Use` when it returns a value and an error, `Do` when it returns only an error. Not for a resource that outlives the function, or for other clean-up, such as removing a temporary directory |
| [tomlconfig](https://github.com/ianflanagan1/tomlconfig) | Turns the text of a TOML config file into the project's own config type, with a parse function the project supplies, and rejects any key that function never read | In every project with a TOML config file, to write its parse function. Alone, without appconfig, when the text doesn't come from a file that appconfig would find |
| [appconfig](https://github.com/ianflanagan1/appconfig) | Finds the program's TOML config file, by a `--config` flag or else at `./<name>.toml` or `./.config/<name>.toml`, reads it, and parses it with tomlconfig | In the `main` of a program that reads its config from a TOML file |
| [clikit](https://github.com/ianflanagan1/clikit) | Runs a command-line program made of subcommands: global flags, each subcommand's own flags, and usage that lists them all | In a program with subcommands. A program with none needs only the standard library's `flag` |

While a library is unpublished, a project gets it from the shared workspace
(see [Local development](#local-development)), with no `require` in its
`go.mod`.

## Exemptions

A custom analyzer that needs exemptions takes a list of them as an argument, in
the one form [go-analyzer-exemptions](https://github.com/ianflanagan1/go-analyzer-exemptions)
gives every analyzer. `ianfstrict2/exemptions.go` holds every list. Each entry
names one declaration and the reason, and holds only in the tests of the package
that declares it. A project has no way to add one of its own: an entry is a
commit here.

## Tools considered

Decisions on the common Go analysis tools, carried over from
go-ianf-strict-baseline's record of 28 October 2026 and rechecked for this
preset. golangci-lint's `standard` set is errcheck, govet, ineffassign,
staticcheck and unused, of which this preset turns errcheck off.

### In use

| Tool | How |
|---|---|
| `go vet` | Its own step in `analyze`, and as golangci-lint's govet |
| staticcheck, unused, ineffassign | golangci-lint's `standard` set |
| exhaustive, gochecksumtype | golangci-lint, both with `default-signifies-exhaustive: false` |
| exhaustruct | golangci-lint's `exhaustruct_v5` |
| gochecknoinits | golangci-lint |
| errorlint | golangci-lint, with `errorf`, `asserts` and `comparison` |
| revive | golangci-lint, its default rules with `exported` and `modifies-parameter`, at confidence 0.5. `modifies-parameter` skips a type switch, `switch n := n.(type)`, which declares a new variable rather than assigning to the parameter |
| gocognit | Cognitive complexity at most 10, everywhere but `cmd/` and tests |
| testpackage | golangci-lint |
| depguard | golangci-lint, only to ban dependency-injection containers |
| modernize | golangci-lint; Go is pinned, so newer idioms are always available |
| nilness | govet analyzer, which golangci-lint leaves off by default |
| gofumpt, goimports | golangci-lint formatters |
| `go mod tidy` | `fix`, and with `-diff` in `fix:check`, once the modules it uses are published |
| govulncheck | `analyze`, with `go run golang.org/x/vuln/cmd/govulncheck@<version>`, which pins it |
| deadcode | `analyze`, with `go run golang.org/x/tools/cmd/deadcode@<version>`. U1000 can't see that an exported function is unused |
| `go test -race` | `test:unit`, and with `-tags integration` in `test:all` |
| coupled | `lint`; pinned in `plugin.json` |
| guardrail-integrity | `lint`, with `.config/guardrail-integrity.toml`; pinned in `plugin.json` |
| The custom analyzers | `analyze`, through this preset's programs, without the test files behind the `integration` build tag, which only no-package-level-variables and no-unused-errors read; the fixers in `fix` with `-fix`, and in `fix:check` without it |

### Not adopted yet

| Tool | Why |
|---|---|
| wrapcheck | Its exemption for the module's own packages, `ignore-package-globs`, names the module's path, which one shared config can't |
| funlen | go-ianf-strict-baseline applied it to adapters and `cmd/` by directory; a role isn't decided by directory, so it waits for a check that knows each declaration's role |
| gosec | go-ianf-strict-baseline excluded `G204`, `G304` and `G703` in adapters by directory, for the same reason |
| forbidigo | It banned the clock, printing and the global loggers outside adapters and `cmd/` by directory, for the same reason |
| depguard's role rules | They gave each role's imports by directory, for the same reason |

### Not adopted

| Tool | Why |
|---|---|
| gofmt | Replaced by gofumpt, a strict superset |
| golint | Deprecated; revive replaces it |
| errcheck | go-analyzer-no-unused-errors does its work, and also reports an error assigned to `_`, one unused on some path, and an unused error parameter. errcheck alone reports an error dropped where every path after it ends the program, such as in a `main` that always ends in `os.Exit` |
| gochecknoglobals | go-analyzer-no-package-level-variables does its work, and reports what it exempts: errors, a variable named `version`, and exported regular expressions and embedded files |
| gocyclo, cyclop | Count each `case`, so an exhaustive switch over a large enum or sum type fails them however simple it is. gocognit counts a switch once |
| revive's function-length rule | Duplicates funlen |
| gomodguard | depguard covers the one ban this preset needs |
| gopls modernize | Covered by golangci-lint's modernize |

### Open

| Tool | Question |
|---|---|
| nilaway | Runs outside golangci-lint and reports false positives, which the ban on `//nolint` would force code to work around |
| dupl | Whether duplicated code is worth a threshold, given table-driven tests |
| goleak | Needs `goleak.VerifyTestMain` in each package, which a check would have to enforce |
| Semgrep or CodeQL | Whether deeper security analysis is wanted beyond gosec, and as a separate workflow |

## Local development

Nothing it uses is published yet. The Go projects in `~/projects/go` share one
workspace, `~/projects/go/shared.go.work`, which lists each module's local
clone, so a change to one takes effect in every project at once. Each project
opts in with an uncommitted symlink:

```sh
ln -s ../shared.go.work go.work  # from a project in ~/projects/go
```

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
`Taskfile.project.yml` gives them to every project, and adds the fixers'
changes to the commit. Stage everything first (`git add -A`): the hook refuses
a commit that leaves changes unstaged or files untracked. `devbox run -- task
check` is CI's version: it changes nothing, fails where a fixer would change a
file, and runs the integration tests too. `devbox run -- task --list` lists
the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task pool:start` from the repository root. That needs the pool-worktrees
repository cloned at `~/projects/go/pool-worktrees`; the other tasks work
without it.
