// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

// Package lpcli provides lightweight building blocks for interactive
// command-line tools: yes/no confirmations, single-choice selection, and
// inline editing of text in the user's editor.
//
// A Prompter is the entry point. Create one with NewPrompter and reuse it
// for the lifetime of the command:
//
//	p := lpcli.NewPrompter("mytool")
//
// Prompts read from os.Stdin and write to os.Stderr by default, so they do
// not interfere with piped program output. Both streams can be replaced
// with SetIn and SetOut, which makes prompts straightforward to test.
//
// # Confirmations
//
// Confirm asks a yes/no question. It accepts "y", "yes", "n" and "no",
// case-insensitively; pressing Enter is treated as "yes". It returns
// tserr.Aborted when the user answers "no" or when ctx is cancelled:
//
//	if err := p.Confirm(ctx, "Stage the changes? [Y/n]: "); err != nil {
//	    // user said no, ctx was cancelled, or prompt I/O failed
//	}
//
// Because Enter confirms, callers guarding destructive actions should use
// Prompt and require an explicit key instead.
//
// # Choices
//
// Prompt asks the user to pick one of several choices and returns the Value
// of the selected one. Each Choice has a Key (what the user types), optional
// Aliases, an optional Label shown in the legend, and an optional IsDefault
// marking the choice selected by pressing Enter:
//
//	action, err := p.Prompt(ctx, lpcli.SelectOptions{
//	    Message: "What would you like to do?",
//	    Choices: []lpcli.Choice{
//	        {Value: "apply", Key: "a", Label: "apply changes", IsDefault: true},
//	        {Value: "plan", Key: "p", Label: "show a plan"},
//	        {Value: "quit", Key: "q", Label: "quit"},
//	    },
//	})
//
// Unrecognized input is rejected and the question is asked again. Options
// are validated before the first prompt: empty, duplicate, or
// whitespace-padded keys and aliases, and more than one default, all return
// an error.
//
// # Editing
//
// Edit writes text to a temporary file, opens it in the user's editor, and
// returns the edited contents. The editor is taken from the VISUAL
// environment variable, then EDITOR, then a list of common editors; values
// may include arguments, as in "code --wait". The temporary file is always
// removed, including when ctx is cancelled:
//
//	content, err := p.Edit(ctx, "draft text")
//
// The editor subprocess is attached to the process's standard streams rather
// than the prompter's, because editors need a real terminal to render their
// interface.
//
// Edit returns the file's contents verbatim and does not treat an
// empty result as an error: a user who deletes everything and saves
// gets an empty string and a nil error. Callers that require content
// must check for it, and should compare against the initial text if
// they also want to detect "closed without editing":
//
//	content, err := p.Edit(ctx, draft)
//	if err != nil {
//	    return err
//	}
//	if strings.TrimSpace(content) == "" || content == draft {
//	    return tserr.Empty("commit message")
//	}
//
// # Cancellation
//
// Every prompt takes a context.Context. Confirm and Prompt check it at the
// start of each attempt and after a read, discarding the result if cancelled.
// They cannot interrupt a blocked read. Edit kills the editor subprocess
// immediately on cancellation.
//
// Windows is supported on a best-effort basis: the package is
// compile-checked but not regularly tested there.
package lpcli

// Import packages
import (
	"bufio"   // bufio
	"context" // context
	"errors"  // errors
	"fmt"     // fmt
	"io"      // io
	"os"      // os
	"strings" // strings

	"github.com/thorsphere/tserr" // tserr
)

// tmpFilePattern is the name pattern for temporary files created by Edit.
const tmpFilePattern = "lpcli-edit-*.txt"

// Prompter provides interactive confirmations, choices, and editing for a
// command. Its zero value uses the process's default streams and an empty
// name. A Prompter is not safe for concurrent use.
type Prompter struct {
	Name   string        // The command name used in abort errors.
	in     io.Reader     // The configured prompt input, or nil to use os.Stdin.
	out    io.Writer     // The configured prompt output, or nil to use os.Stderr.
	reader *bufio.Reader // The cached reader that preserves unread prompt input.

	// Streams attached to the editor subprocess spawned by Edit.
	// Editors need a real TTY, so these default to the process's
	// standard streams rather than p.in/p.out. They are unexported
	// hooks: tests may substitute them via setEditorStreams.
	editorStdin  io.Reader // The editor input override, or nil to use os.Stdin.
	editorStdout io.Writer // The editor output override, or nil to use os.Stdout.
	editorStderr io.Writer // The editor error output override, or nil to use os.Stderr.
}

// NewPrompter creates a new prompter. Its input and output are set
// to os.Stdin and os.Stderr, respectively.
func NewPrompter(name string) *Prompter {
	// Create a new prompter
	return &Prompter{
		Name: name,      // Set the name
		in:   os.Stdin,  // Set the input to os.Stdin
		out:  os.Stderr, // Set the output to os.Stderr
	}
}

// getReader returns the non-nil buffered reader for the configured input,
// preserving unread buffered data between calls.
func (p *Prompter) getReader() *bufio.Reader {
	// Resolve the input only when a new reader is needed.
	if p.reader == nil {
		// Get the configured input source.
		in := p.in
		// Fall back to process stdin if no source is configured.
		if in == nil {
			// Use the current process stdin.
			in = os.Stdin
		}
		// Cache the reader so buffered input survives subsequent calls.
		p.reader = bufio.NewReader(in)
	}
	// Return the reader
	return p.reader
}

// In returns the configured prompt input, or nil if p is nil or no source
// is configured. Reads fall back to os.Stdin when the source is unset.
func (p *Prompter) In() io.Reader {
	// Check if the prompter is nil
	if p == nil {
		// If the prompter is nil, return nil
		return nil
	}
	// Return the input source
	return p.in
}

// SetIn changes the input source and discards any buffered reader, so
// subsequent reads come from r. Use this rather than assigning p.in
// directly once the prompter has been used, since a cached reader would
// otherwise keep reading from the previous source. Passing nil unsets the
// source: In then reports nil, and reads fall back to os.Stdin at read
// time. Returns tserr.NilPtr() without changing anything if p is nil.
func (p *Prompter) SetIn(r io.Reader) error {
	// If the prompter is nil, return an error
	if p == nil {
		return tserr.NilPtr()
	}
	// Set the input source
	p.in = r
	// Discard the cached reader so the next read comes from the new source
	p.reader = nil
	// Return nil, to indicate success
	return nil
}

// Out returns the writer used for prompt output, falling back to
// os.Stderr when unset. Unlike In, Out applies the fallback itself,
// because it is used directly for writing and must always return a
// usable writer; a nil Prompter likewise yields os.Stderr.
func (p *Prompter) Out() io.Writer {
	// Check if the prompter is nil
	if p == nil {
		// If the prompter is nil, use os.Stderr
		return os.Stderr
	}
	// If the output is not set, use os.Stderr
	if p.out == nil {
		return os.Stderr
	}
	// Return the output writer
	return p.out
}

// SetOut changes the writer used for prompt output. Passing nil restores
// the default os.Stderr fallback, which Out applies itself. Returns
// tserr.NilPtr() without changing anything if p is nil.
func (p *Prompter) SetOut(w io.Writer) error {
	// If the prompter is nil, return an error
	if p == nil {
		return tserr.NilPtr()
	}
	// Set the output writer
	p.out = w
	// Return nil, to indicate success
	return nil
}

// Confirm prompts the user for a yes/no confirmation. Pressing Enter
// (empty input) is treated as "yes"; callers guarding destructive actions
// should use Prompt without a default choice to require an explicit answer.
// Confirm returns tserr.Aborted on "n"/"no" or when ctx is cancelled, and
// wraps read and write failures. Cancellation does not interrupt a blocked read.
func (p *Prompter) Confirm(ctx context.Context, message string) error {
	// If the prompter is nil, return an error
	if p == nil {
		return tserr.NilPtr()
	}
	// Iterate over the prompts
	for {
		// Check if context was cancelled
		if err := ctx.Err(); err != nil {
			// Prompt was cancelled by context, return an error
			return tserr.Aborted(p.Name)
		}
		// Write the prompt before consuming input.
		if _, err := fmt.Fprint(p.Out(), message); err != nil {
			// Return the write failure instead of waiting for unseen input.
			return tserr.Op(&tserr.OpArgs{Op: "write prompt", Fn: "prompter", Err: err})
		}
		// Read a line of input
		choice, err := p.readLine()
		// Check for cancellation while the read was in progress.
		if ctx.Err() != nil {
			// Do not accept the answer or retry after cancellation.
			return tserr.Aborted(p.Name)
		}
		// Check if an error occurred
		if err != nil {
			// If an error occurred, return it
			return tserr.Op(&tserr.OpArgs{Op: "readLine", Fn: "prompter", Err: err})
		}
		// Handle the choice
		switch strings.ToLower(choice) {
		case "y", "yes", "": // Yes, or empty input (default)
			// Accept the confirmation.
			return nil
		case "n", "no": // No
			// Abort on an explicit decline.
			return tserr.Aborted(p.Name)
		default: // Unknown option
			// Explain the valid answers before asking again.
			if _, err := fmt.Fprintf(p.Out(), "Unknown option %q. Please choose [y/n].\n", choice); err != nil {
				// Return the write failure instead of retrying without feedback.
				return tserr.Op(&tserr.OpArgs{Op: "write retry", Fn: "prompter", Err: err})
			}
		}
	}
}

// readLine returns one trimmed input line, accepting nonblank input at EOF.
// It returns an abort error at EOF without nonblank input and propagates
// other read errors.
func (p *Prompter) readLine() (string, error) {
	// Read one line without losing any input buffered for later calls.
	input, err := p.getReader().ReadString('\n')
	// Reject partial input on read errors other than EOF.
	if err != nil && !errors.Is(err, io.EOF) {
		// Propagate the read failure unchanged.
		return "", err
	}
	// Trim whitespace before deciding whether EOF ended a usable line.
	input = strings.TrimSpace(input)
	// Unlike a blank line terminated by Enter, blank input at EOF aborts.
	if err != nil && input == "" {
		// Report an empty EOF as an abort.
		return "", tserr.Aborted(p.Name)
	}
	// Return the complete line or nonblank final input at EOF.
	return input, nil
}

// setEditorStreams overrides the streams attached to the editor
// subprocess spawned by Edit. Intended for tests; passing nil for
// any argument restores the corresponding os.Std* stream.
func (p *Prompter) setEditorStreams(stdin io.Reader, stdout, stderr io.Writer) {
	// Store the editor input override.
	p.editorStdin = stdin
	// Store the editor output override.
	p.editorStdout = stdout
	// Store the editor error output override.
	p.editorStderr = stderr
}

// editorStreams returns the streams to attach to the editor subprocess,
// falling back to the process's standard streams when unset.
// Returns the streams, or the process's standard streams if the fields
// are not set.
func (p *Prompter) editorStreams() (io.Reader, io.Writer, io.Writer) {
	// If the editorStdin field is not set, use the process's stdin
	stdin := io.Reader(os.Stdin)
	// If the editorStdin field is set, use it
	if p.editorStdin != nil {
		stdin = p.editorStdin
	}
	// If the editorStdout field is not set, use the process's stdout
	stdout := io.Writer(os.Stdout)
	// If the editorStdout field is set, use it
	if p.editorStdout != nil {
		stdout = p.editorStdout
	}
	// If the editorStderr field is not set, use the process's stderr
	stderr := io.Writer(os.Stderr)
	// If the editorStderr field is set, use it
	if p.editorStderr != nil {
		stderr = p.editorStderr
	}
	// Return the streams
	return stdin, stdout, stderr
}
