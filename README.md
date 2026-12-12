# lpcli

[![Go Reference](https://pkg.go.dev/badge/github.com/thorsphere/lpcli.svg)](https://pkg.go.dev/github.com/thorsphere/lpcli)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/thorsphere/lpcli)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/thorsphere/lpcli)
![GitHub Top Language](https://img.shields.io/github/languages/top/thorsphere/lpcli)
[![CodeFactor](https://www.codefactor.io/repository/github/thorsphere/lpcli/badge)](https://www.codefactor.io/repository/github/thorsphere/lpcli)
![OSS Lifecycle](https://img.shields.io/osslifecycle/thorsphere/lpcli)

---

A lightweight Go package for interactive CLI tools. Ask for confirmation, let users pick an option, or open a draft in their editor.

---

## Features

- **Yes/no confirmations**: `Confirm` prompts for a quick yes/no answer, with Enter defaulting to "yes" for low-stakes operations.
- **Choice selection**: `Prompt` presents a set of choices with keys, aliases, labels, and an optional default; unknown input re-prompts with a helpful hint.
- **Inline editing**: `Edit` opens text in the user's editor (`$VISUAL` / `$EDITOR`, with sensible fallbacks) and returns the edited result.
- **Context-aware**: `Confirm` and `Prompt` check for cancellation between reads; `Edit` can stop a running editor subprocess.
- **Testable I/O**: input and output streams can be swapped via `SetIn` / `SetOut` for testing or custom wiring.
- **Lightweight**: no terminal UI frameworks; a single small dependency (`tserr`) for error handling.

---

## Getting Started

Requires Go 1.27.5 or later.

```sh
go get github.com/thorsphere/lpcli
```

To configure `Edit`, set `VISUAL` or `EDITOR` in the environment. `Edit` tries `VISUAL` first, then `EDITOR`. An unset value or an executable that cannot be found falls through to the next option; malformed quoting returns an error. The built-in fallbacks are `nano`, `vim`, `vi`, and `emacs` on Unix-like systems, and Notepad on Windows.

Editor settings can include arguments. Use an option such as `--wait` for editors that would otherwise return before editing is complete. For example, in a POSIX shell:

```sh
export EDITOR="code --wait"
```

---

## Usage

Create one prompter per command and reuse it for sequential calls. A `Prompter` is not safe for concurrent use. Prompts read from `os.Stdin` and write to `os.Stderr` by default, so prompts stay out of piped stdout. Input is trimmed and matched case-insensitively. EOF without a nonblank answer aborts instead of accepting a default.

```go
p := lpcli.NewPrompter("mytool")
```

**Confirm** writes your message as supplied. It accepts `y`/`yes` or Enter as yes and returns an abort error on `n`/`no`. Unrecognized input shows a hint and repeats the question. Use `[Y/n]` in the message to show that yes is the default. To require an explicit answer for a destructive action, use `Prompt` without a default instead.

```go
if err := p.Confirm(ctx, "Stage the changes? [Y/n]: "); err != nil {
    // user said no, the context was cancelled, or prompt I/O failed
}
```

**Prompt** returns the selected choice's `Value`. Users type its `Key` or one of its `Aliases`, or press Enter to pick the choice marked `IsDefault`. With no default, Enter prompts again. `Prompt` lists the keys in brackets and uses any `Label` values in the legend, for example: `What would you like to do? [A/p/q] (A=apply changes, p=show a plan, q=quit):`.

Provide at least one choice and at most one default. Keys and aliases must be nonempty, have no surrounding whitespace, and be unique under Unicode simple case folding; an alias may match its own key. Both `Prompt` and `Confirm` return wrapped errors if reading input or writing the prompt or retry hint fails.

```go
action, err := p.Prompt(ctx, lpcli.SelectOptions{
    Message: "What would you like to do?",
    Choices: []lpcli.Choice{
        {Value: "apply", Key: "a", Aliases: []string{"apply"}, Label: "apply changes", IsDefault: true},
        {Value: "plan", Key: "p", Label: "show a plan"},
        {Value: "quit", Key: "q", Label: "quit"},
    },
})
```

**Edit** opens a temporary file in the user's editor and returns its contents verbatim after the editor exits successfully. It attempts cleanup on success and failure and reports any cleanup error.

```go
content, err := p.Edit(ctx, "draft text")
```

## Example

A small program that previews a commit message without running Git:

```go
package main

import (
    "context"
    "fmt"
    "os"
    "os/signal"
    "syscall"

    "github.com/thorsphere/lpcli"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    p := lpcli.NewPrompter("mytool")

    // 1. Confirm (Enter = yes)
    if err := p.Confirm(ctx, "Stage the changes before committing? [Y/n]: "); err != nil {
        fmt.Fprintln(os.Stderr, "aborted:", err)
        os.Exit(1)
    }

    // 2. Choose an action
    action, err := p.Prompt(ctx, lpcli.SelectOptions{
        Message: "How should the changes be committed?",
        Choices: []lpcli.Choice{
            {Value: "direct", Key: "d", Label: "commit directly", IsDefault: true},
            {Value: "edit", Key: "e", Label: "edit the message first"},
            {Value: "quit", Key: "q", Label: "quit without committing"},
        },
    })
    if err != nil {
        fmt.Fprintln(os.Stderr, "aborted:", err)
        os.Exit(1)
    }
    if action == "quit" {
        fmt.Println("nothing committed")
        return
    }

    message := "commit message"
    if action == "edit" {
        // 3. Optionally edit the message in $VISUAL / $EDITOR
        message, err = p.Edit(ctx, message)
        if err != nil {
            fmt.Fprintln(os.Stderr, "aborted:", err)
            os.Exit(1)
        }
    }

    fmt.Println("commit message:", message)
}
```

---

## Known Limitations

- **Windows support is best-effort**: the code is compile-checked but not regularly tested on Windows.
- **Line-based input only**: prompts have no raw-mode UI (no arrow keys or menus). A nonblank final line at EOF is accepted even without a newline.
- **Cancellation does not interrupt a blocked input read**: `Confirm` and `Prompt` check `ctx` at the start of each attempt and after the read returns, discarding the result if cancelled. If cancellation prevents the editor from starting or kills the editor subprocess, `Edit` returns an abort error without edited text.
- **The editor uses process streams**: `Edit` attaches the subprocess to `os.Stdin`, `os.Stdout`, and `os.Stderr`, not to the prompter's `SetIn`/`SetOut` streams. Terminal-based editors may need a TTY.
- **An editor must be available**: `Edit` returns an error if no usable editor is found via `VISUAL`, `EDITOR`, or the built-in fallbacks.
- **An empty edit is not an error**: `Edit` returns the file's contents verbatim, so a user who deletes everything and saves gets `""` and a `nil` error. Callers that require content must check for it — `strings.TrimSpace(content) == ""` is usually what you want, since editors leave a trailing newline. Compare against the initial text as well if you need to detect "closed without editing".

---

## Documentation & Resources

- [Go Package Documentation](https://pkg.go.dev/github.com/thorsphere/lpcli): Complete API reference
- [Open Source Insights](https://deps.dev/go/github.com%2Fthorsphere%2Flpcli): Dependency analysis

---

## ⚖️ License & Commercial Usage

Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)

This project is publicly available under the [PolyForm Noncommercial License 1.0.0](LICENSE.md) (`PolyForm-Noncommercial-1.0.0`). That license permits noncommercial purposes and certain uses by qualifying organizations. If your intended use is not permitted by the public license, contact thorsphere for a separate license.

### 💼 Commercial Licensing & Inquiries

To purchase a commercial license or discuss custom terms, please reach out directly:

- 📩 **Contact:** business at thorsphere dot com
- 💬 **Response Time:** Usually within a couple of business days.

*Please include your company name and a brief overview of your use case so I can provide the right licensing details.*
