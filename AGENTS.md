# Engineering & AI Collaboration Guidelines

## Architecture and scope

`lpcli` is a Go library for interactive command-line tools. Reuse one
`Prompter` per command for yes/no confirmations, single-choice selection, and
text editing in the user's editor. See the [package comment](cli.go#L7) and
[README](README.md) for usage and the public contract.

| File | Responsibility |
| --- | --- |
| [`cli.go`](cli.go) | `Prompter`, prompt I/O, buffered line reading, `Confirm`, and separate editor I/O overrides. |
| [`prompt.go`](prompt.go) | `Choice`, `SelectOptions`, and the validation, matching, and rendering behind `Prompt`. |
| [`edit.go`](edit.go) | Editor lookup and argument parsing, temporary-file handling, and context-bound editor execution for `Edit`. |
| [`export_test.go`](export_test.go) | Test-only bridge from `lpcli_test` to package internals. |
| [`edit_util_test.go`](edit_util_test.go) | Editor lookup fixtures and the helper subprocess for `Edit` tests. |

## Quality and coding style

- **Errors:** Check every returned error and do not panic. Use the appropriate
  `tserr` constructor and wrap errors with context where appropriate.
- **Formatting:** Format Go code with `gofmt`.
- **File header:** Start every `.go` file with the thorsphere copyright notice
  and `SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0`. Follow the
  header in [`cli.go`](cli.go#L1), including its reference to [`LICENSE.md`](LICENSE.md).
- **Imports:** Precede the import block with `// Import packages` and annotate
  every import inline, e.g. `"strings" // Import the strings package for string manipulation.`
- **Comments:** Doc comment on every declaration, functions (exported
  and unexported), types, and package-level vars/consts. Narrate defensive
  steps inline: `// If the token is blank, return an error.`,
  `// Return no error to indicate success.`
- **Atomic lines:** Comment every code line that carries behavior of its
  own (a call, assignment, branch, or return). Scaffolding lines (braces,
  bare closures) may go without; const-block members each carry their own
  trailing comment.
- **Structs:** Doc comment above every struct declaration, and a purpose
  comment appended to every field line, e.g.
  `ReadTimeout time.Duration // The maximum duration for reading the entire request body.`
- **Consts, vars, and types:** Doc comments open with a complete sentence
  naming the symbol. A type's doc comment states what each instance
  represents or provides; document the zero value's meaning when it is
  not obvious. Grouped consts or vars carry one doc comment for the
  group plus a short end-of-line comment per member; ungrouped
  declarations carry a full doc comment. Typed constants may lean on the
  type's doc comment instead of a group comment. Vars follow the const
  conventions.
- **Function doc comments:** Begin with the function name and state the
  contract, not the implementation: what the function returns, or — for
  functions called for side effects — what it does. Refer to named
  parameters and results directly by name, without backquotes. Name
  results in the signature only when the comment must distinguish
  multiple results; otherwise omit them. Use idiomatic openers:
  "returns" for value-plus-error functions, "reports whether" for
  booleans. A comment that merely restates the function name or narrates
  implementation steps does not satisfy this rule — narration belongs on
  the atomic lines inside the body.

## Tests

- Add table-driven unit tests for every new feature or package function in
  the external test package `lpcli_test`. Use `tserr.NilFailed`,
  `tserr.NilExpected`, and `tserr.Empty` as appropriate for error assertions;
  use `tserr.EqualStr` for string mismatches and `t.Errorf` for composite values.
  Access unexported behavior through `export_test.go` rather than expanding
  the public API for tests.
- Use `SetIn` with a synthetic reader and `SetOut` with a buffer for prompt
  tests. For editor I/O, use the `SetEditorStreams` bridge; prompt and editor
  streams are separate.
- For editor tests, isolate lookup with `t.Setenv` and `t.TempDir`. Do not
  parallelize tests that modify process environment variables. To test editor
  execution, use the `TestHelperEditor` pattern in `edit_util_test.go`, which
  re-runs the Go test binary instead of launching an installed editor.
- Unit tests must not require installed editors or other external binaries,
  open real network sockets, or call remote services.

## Validation

Use a Go toolchain that meets the minimum in [`go.mod`](go.mod). For Go changes,
run the relevant checks:

- Build: `go build ./...`
- Test and measure coverage against the >85% target: `go test -cover ./...`
- Vet: `go vet ./...`
- Format: `gofmt -l .` (must produce no output)

## Changes, commits, and review

- Preserve exported signatures and observable behavior by default. In reviews,
  recommend a breaking change only when the benefit justifies the migration
  cost. Label it clearly, explain why, and give consumers migration steps.
- Update affected definitions, tests, fixtures, Go documentation, and
  [README examples](README.md) together.
- Commits in this repository follow strict Conventional Commits:
  `<type>(<scope>)[!]: <imperative description>` with a header ≤72 characters,
  a mandatory parenthesized scope, a description of at least 3 characters,
  a body wrapped at 72 characters explaining what changed and why, and a
  `BREAKING CHANGE:` footer when consumers must adapt.
- When a format or contract is defined in multiple places, update all of them
  in the same commit.
- AI-generated code requires human review, hardening, and an optimization pass
  before submission. This is the internal review process; external feedback
  and contributions are governed by [`CONTRIBUTING.md`](CONTRIBUTING.md).