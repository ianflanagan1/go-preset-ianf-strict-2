# go-preset-ianf-strict-2

See README.md.

## Checks

Every linter, analyzer and unit test runs from the git pre-commit hook,
`.githooks/pre-commit`, which `task setup` turns on. It runs `task
pre-commit`, the fast local gate, which adds what the fixers changed to the
commit. That task refuses to run while the working tree has unstaged changes
or untracked files, so commit with `git add -A && git commit -m "…"`, and
stage everything before running it by hand. No Claude
Code hook checks this project.

Run each as `devbox run -- task <name>`:

| Task | Runs |
|---|---|
| `fix` | Every auto-fixer, fixes applied: `golangci-lint fmt`, the custom fixers, `golangci-lint run --fix`, `go mod tidy`, and the preset's git hook copied to `.githooks/pre-commit`. Fails only when a tool errors, never on a finding it can't fix |
| `fix:check` | The same fixers without fixing; fails if any would change a file, a missing or changed hook among them |
| `lint` | The project's own guardrails: `guardrail-integrity` (the pinned toolchain and, outside CI, that git runs `.githooks/pre-commit`), no import from `testdata/`, and `coupled` |
| `analyze` | `go vet`, golangci-lint (with exhaustruct, which requires every field in every struct literal, and exhaustive, which requires every constant of an enum in each switch on it), the custom analyzers, govulncheck and deadcode |
| `test:unit` | `go test -race ./...` |
| `test:all` (alias `test`) | `go test -race -tags integration ./...`, the integration tests too |
| `pre-commit` | Refuses unless everything is staged, then `fix`, `lint`, `analyze`, `test:unit`, in that order, then `git add -A`; the hook and `task pool:land` run it |
| `check` | `fix:check`, `lint`, `analyze`, `test:all`; for CI, and changes nothing |

Each task in `Taskfile.yml` runs the one of the same name in
`Taskfile.project.yml`, so this module gets the checks it gives every project.

## Tools and layout

- This module is a preset: it groups other modules and holds no check of its own. It imports other modules for any logic (analyzers, generators, verifiers) and holds as little content of its own as it can. Don't write such logic here; put it in a module of its own and import it. It may hold the programs that wire its analyzers, meant to be generated from its addon's `includes`, and the exemptions it gives them, and no other Go code: `ianfstrict2/` lists each analyzer once, in one function for each way the analyzers that only report load packages and one, `Fixers`, for the analyzers that fix every report they make, and each `cmd/` runs one of those functions. An analyzer goes in `Fixers` only when its own tests check that every report carries a fix, since `fix` runs that program with `-fix`, which drops a report without one unseen. Until a generator exists they are kept in step with `includes` by hand: when an addon that brings an analyzer is added or dropped, change `ianfstrict2/`, and the tasks that run a program if one is added or removed. The checks in `lint` and `analyze` run in any order and rely on each other only to run at some point: none writes a file or reads another's output. Only `fix` writes files, and `pre-commit` runs it first.
- `ianfstrict2/exemptions.go` holds every exemption the preset gives an analyzer. Never add or widen one without the user's agreement, and never to get a project's check to pass.
- What `lint` requires of a project's setup is data in `.config/guardrail-integrity.toml`, not shell in the task, unless it needs to understand Go. A kind of check its format lacks is added, with tests, to guardrail-integrity (`~/projects/go/guardrail-integrity`), and committed to that clone's `main`. Until it is stable, `plugin.json` takes it from there, by an absolute path since devbox expands no `$HOME` in a package, and each `devbox.lock` holds the commit; go back to a release tag on GitHub before a project is used on another machine or in remote CI.
- `Taskfile.project.yml`, `.config/.golangci.yml`, `.config/guardrail-integrity.toml` and `plugin.json` are what projects use; `Taskfile.yml` and `devbox.json` are this repository's own. A change to a project-facing file takes effect in every project on the shared workspace at once, so run `devbox run -- task check` in basicimporter after one.
- Organise what it adds by code-rulebook addon (`rulebook/vocabulary/addons/go.yaml` in code-rulebook), one part per addon id. code-rulebook registers this module as the preset addon `go-preset-ianf-strict-2`, whose `package` is this module and whose `includes` lists every addon it adds; the ianf-strict-2 setup lists only that addon for Go. When this preset adds or drops an addon, change that `includes` list to match. A `library` addon in it has a row in the README's Libraries table and nothing else here: projects import it directly, so never import or re-export it.
- `go.work` (not committed) is a symlink to `../../shared.go.work`, the workspace the Go projects in `~/projects/go` share, which supplies the unpublished modules from their local clones. Create it with `ln -s ../../shared.go.work go.work`. `go.mod` has no `require` for a workspace module, because a `require` needs a published version.

Parallel agent sessions each work in a pool worktree (see
`~/projects/go/pool-worktrees/README.md`), so a path to anything outside the
repository must not be relative. Each pool worktree gets its own `go.work`,
written from the main worktree's with the pool worktree's path in place of the
main worktree's, so a pool worktree's checks run the pool worktree's copy of the
preset. Other projects use the main worktree's copy, so a change made in a pool
worktree reaches them only when it lands.

@~/projects/go/pool-worktrees/AGENT.md
