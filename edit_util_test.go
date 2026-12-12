// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcli_test

// Import packages for testing.
import (
	"context"       // Import the context package for cancellation notifications.
	"fmt"           // fmt
	"os"            // os
	"path/filepath" // filepath
	"runtime"       // runtime
	"testing"       // testing
	"time"          // time

	"github.com/thorsphere/lpcli" // lpcli
	"github.com/thorsphere/tserr" // tserr
)

// The environment variables that control TestHelperEditor when it
// is re-executed as the fake editor subprocess.
const (
	helperGate  = "LPCLI_HELPER_GATE" // set when re-executed as editor
	helperMode  = "LPCLI_HELPER_MODE" // selects the editor behavior
	helperText  = "LPCLI_HELPER_TEXT" // text the editor appends
	writeStdout = "stdout "           // editor writes to stdout
	writeStderr = "stderr"            // editor writes to stderr
)

// wantFor returns the expected words for the platform the tests run
// on: nonWindows on Unix-like systems, windows on Windows. Backslash
// handling in splitEditorCmd is platform-dependent, so the table
// cases that exercise it need per-platform expectations.
func wantFor(nonWindows, windows []string) []string {
	// Check if the system is Windows
	if runtime.GOOS == "windows" {
		// Return the Windows expectation
		return windows
	}
	// Return the non-Windows expectation
	return nonWindows
}

// errFor returns the expected error for the platform the tests run
// on: nonWindows on Unix-like systems, windows on Windows.
func errFor(nonWindows, windows error) error {
	// Check if the system is Windows
	if runtime.GOOS == "windows" {
		// Return the Windows expectation
		return windows
	}
	// Return the non-Windows expectation
	return nonWindows
}

// fakeEditor creates an executable file named name inside dir and
// returns its path, so exec.LookPath can resolve it. On Windows the
// name is given an .exe extension because LookPath there only
// resolves files with a PATHEXT extension; on Unix the file is made
// executable. The file is never executed, only resolved.
func fakeEditor(t *testing.T, dir, name string) string {
	// Mark the function as a test helper
	t.Helper()
	// Check if the system is Windows
	if runtime.GOOS == "windows" {
		// Append the executable extension to the name
		name += ".exe"
	}
	// Join the directory and the name
	path := filepath.Join(dir, name)
	// Write a minimal script to the file
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		// Fail if the file cannot be written
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "WriteFile", Fn: path, Err: err}))
	}
	// Return the path of the fake editor
	return path
}

// setEditorPath restricts executable lookup to dir for the duration of t.
func setEditorPath(t *testing.T, dir string) {
	// Mark lookup setup as a test helper.
	t.Helper()
	// Use only the fixture directory for PATH lookups.
	t.Setenv("PATH", dir)
	// Override Windows lookup defaults that may vary by machine.
	if runtime.GOOS == "windows" {
		// Match the extension used by fakeEditor.
		t.Setenv("PATHEXT", ".EXE")
		// Prevent the current directory from supplying an editor.
		t.Setenv("NoDefaultCurrentDirectoryInExePath", "1")
	}
}

// editTempDir returns an isolated directory for Edit's temporary files.
func editTempDir(t *testing.T) string {
	// Mark temporary directory setup as a test helper.
	t.Helper()
	// Create the directory before changing the environment.
	dir := t.TempDir()
	// Use the directory for Unix temporary files.
	t.Setenv("TMPDIR", dir)
	// Use the directory for Windows temporary files.
	t.Setenv("TMP", dir)
	// Return the directory for cleanup assertions.
	return dir
}

// cancelOnEditorOutput cancels a context when the editor signals readiness.
type cancelOnEditorOutput struct {
	cancel context.CancelFunc // Cancels the context used to run the editor.
}

// Write cancels the editor context and accepts all bytes in p.
func (w cancelOnEditorOutput) Write(p []byte) (int, error) {
	// The helper writes to stdout only once it has started.
	w.cancel()
	// Accept the readiness signal in full.
	return len(p), nil
}

// fallbackCandidates returns the OS-specific fallback candidate
// list getEditor uses, mirroring the selection in edit.go:
// EditorsWindows on Windows, EditorsUnix elsewhere. Tests derive
// their expectations from it so they stay in sync with the
// production lists.
func fallbackCandidates() []string {
	// Check if the system is Windows
	if runtime.GOOS == "windows" {
		// Return the Windows candidates
		return lpcli.EditorsWindows
	}
	// Return the Unix candidates
	return lpcli.EditorsUnix
}

// helperEditorCmd returns a VISUAL value that re-executes the test
// binary as the fake editor. The binary path is wrapped in raw
// double quotes — not %q, which would escape backslashes and break
// Windows paths — so splitEditorCmd keeps it as one word.
func helperEditorCmd() string {
	// Quote the binary path and append the test filter
	return "\"" + os.Args[0] + "\" -test.run=TestHelperEditor --"
}

// TestHelperEditor is not a real test: it is the entry point of the
// fake editor subprocess spawned by the Edit tests. The test binary
// is re-executed with -test.run=TestHelperEditor and behaves like
// an editor according to helperMode; Edit passes the temporary file
// as the last argument. When the suite runs normally the gate is
// unset and the function returns immediately. This is the
// helper-process pattern used by os/exec's own tests.
func TestHelperEditor(t *testing.T) {
	// Return when not spawned as a helper
	if os.Getenv(helperGate) == "" {
		return
	}
	// The temporary file is the last argument
	path := os.Args[len(os.Args)-1]
	// Behave according to the mode
	switch os.Getenv(helperMode) {
	case "append": // append text to the file
		// Open the file for appending
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
		// Exit if the file cannot be opened
		if err != nil {
			// Report the file open failure.
			t.Fatal(tserr.Op(&tserr.OpArgs{Op: "open temp file", Fn: path, Err: err}))
		}
		// Append the text
		_, writeErr := f.WriteString(os.Getenv(helperText))
		// Close the file even if appending failed.
		closeErr := f.Close()
		// Report a write failure without hiding a close failure.
		if writeErr != nil {
			// Mark the helper as failed.
			t.Error(tserr.Op(&tserr.OpArgs{Op: "write temp file", Fn: path, Err: writeErr}))
		}
		// Report a close failure.
		if closeErr != nil {
			// Stop the helper with a failure status.
			t.Fatal(tserr.Op(&tserr.OpArgs{Op: "close temp file", Fn: path, Err: closeErr}))
		}
		// Let the test runner report a failed append.
		if t.Failed() {
			// Do not reach the successful exit below.
			return
		}
	case "truncate": // empty the file, as a user deleting everything would
		// Truncate the file to zero length
		if err := os.Truncate(path, 0); err != nil {
			// Exit if the file cannot be truncated
			t.Fatal(tserr.Op(&tserr.OpArgs{Op: "truncate temp file", Fn: path, Err: err}))
		}
	case "write": // replace the contents, e.g. with whitespace only
		// Write the text over the file, truncating it first
		if err := os.WriteFile(path, []byte(os.Getenv(helperText)), 0o600); err != nil {
			// Exit if the file cannot be written
			t.Fatal(tserr.Op(&tserr.OpArgs{Op: "write temp file", Fn: path, Err: err}))
		}
	case "remove", "block-cleanup": // simulate an editor removing or replacing the file
		// Remove the temporary file.
		if err := os.Remove(path); err != nil {
			// Report the removal failure.
			t.Fatal(tserr.Op(&tserr.OpArgs{Op: "remove temp file", Fn: path, Err: err}))
		}
		// Replace the file with a nonempty directory when testing cleanup failure.
		if os.Getenv(helperMode) == "block-cleanup" {
			// Create a directory with a child so removing only path fails.
			if err := os.MkdirAll(filepath.Join(path, "child"), 0o700); err != nil {
				// Report the fixture creation failure.
				t.Fatal(tserr.Op(&tserr.OpArgs{Op: "create test directory", Fn: path, Err: err}))
			}
		}
	case "echo": // write to the attached streams
		// Write the expected stdout fixture.
		if _, err := fmt.Fprint(os.Stdout, writeStdout); err != nil {
			// Report a stdout failure.
			t.Fatal(tserr.Op(&tserr.OpArgs{Op: "write", Fn: "stdout", Err: err}))
		}
		// Write the expected stderr fixture.
		if _, err := fmt.Fprint(os.Stderr, writeStderr); err != nil {
			// Report a stderr failure.
			t.Fatal(tserr.Op(&tserr.OpArgs{Op: "write", Fn: "stderr", Err: err}))
		}
	case "wait": // signal readiness and wait for cancellation
		// Notify the parent after the editor has started.
		if _, err := fmt.Fprint(os.Stdout, "ready"); err != nil {
			// Report a readiness write failure.
			t.Fatal(tserr.Op(&tserr.OpArgs{Op: "write readiness signal", Fn: "stdout", Err: err}))
		}
		// Keep the editor alive past the parent context's deadline.
		time.Sleep(30 * time.Second)
	case "fail": // exit non-zero by itself
		// Exit with a status distinct from ordinary test failure.
		os.Exit(3)
	}
	// Exit successfully
	os.Exit(0)
}
