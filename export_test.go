// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcli

// Import packages
import (
	"slices" // Import the slices package to copy editor fallback lists.
)

// These test-only exports expose package internals to lpcli_test without
// adding to the public API.
var (
	GetReader        = (*Prompter).getReader        // Returns the buffered reader for prompt input.
	SetEditorStreams = (*Prompter).setEditorStreams // Overrides the editor subprocess streams.
	EditorStreams    = (*Prompter).editorStreams    // Returns the effective editor subprocess streams.
	Validate         = SelectOptions.validate       // Returns the default choice or a validation error.
	Matches          = Choice.matches               // Reports whether input matches the choice key or an alias.
	PromptParts      = SelectOptions.promptParts    // Returns the rendered prompt and its display keys.
	SplitEditorCmd   = splitEditorCmd               // Splits an editor command into arguments.
	GetEditor        = getEditor                    // Resolves the editor command and its arguments.
	EditorsWindows   = slices.Clone(editorsWindows) // Copies the Windows fallback list for tests.
	EditorsUnix      = slices.Clone(editorsUnix)    // Copies the Unix-like fallback list for tests.
)

// ReadLine returns one trimmed prompt input line for tests. It accepts
// nonblank input at EOF and returns an abort error if EOF leaves no input.
func (p *Prompter) ReadLine() (string, error) {
	// Delegate to the same line reader used by the prompts.
	return p.readLine()
}
