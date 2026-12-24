# plugin-kernel-param — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the verb or its manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/kernel_param.cue`.
- `/charly-check:check` — before a check is written or run.

## A parameter that was not read has no value

*Enforces: C3 (D-ROLE-5, D-VENUE-5).* **When:** you change how the verb looks for a parameter. **Do:** ask core
for `exec`, go to `/proc/sys` first, and call a parameter absent only when no file is there. Answer an error when
`/proc/sys` or the value cannot be read, because a check with `present: false` or `not` would pass on what nobody
saw. **Done when:** `TestThePluginSeesTheKernelsParameters` passes; it reads a parameter that may only be written.
*Detail:* `/charly-internals:plugin`.

## The schema is the one source of the input

*Enforces: C4 (D-SCH-3, D-VERB-3, D-VERB-9).* **When:** you change what a check may write under `kernel_param`.
**Do:** edit `#KernelParamCheck` in `schema/kernel_param.cue` and run `go test ./params -update`, which writes
`params/cue_types_gen.go`. `#KernelParamCheck` describes the value under the word, never the word as a key, and
none of the check's own fields, such as `run_as`, `timeout` and `retry`: they are `spec`'s, the same for
every verb. **Done when:** `TestTheSchemaTakesANameAndItsValue` has a case for the change, and
`go test ./...` passes without `-update`. *Detail:* `/charly-internals:go`, `/charly-check:check`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the verb does and how a check uses it.
- `schema/kernel_param.cue` — the input the verb takes.
