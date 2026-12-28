// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// Copy and Cut with several selections take them all, in the text's
// order, a line each (an empty one an empty line); Cut removes them all
// as one undo step.
func TestClipboardSeveralSelections(t *testing.T) {
	e := newEditor(t, "abcd\nef\nghij", 40)
	clip := test.NewClipboard()
	e.Navigate(func(b *buffer.Buffer) {
		b.SetSpans([]buffer.Span{{Anchor: 9, Cursor: 11}, {Anchor: 1, Cursor: 3}, {Anchor: 7, Cursor: 7}})
	})
	e.TypedShortcut(&fyne.ShortcutCopy{Clipboard: clip})
	if got := clip.Content(); got != "bc\n\nhi" {
		t.Errorf("copy: %q", got)
	}
	e.TypedShortcut(&fyne.ShortcutCut{Clipboard: clip})
	if got := e.Text(); got != "ad\nef\ngj" {
		t.Errorf("cut: %q", got)
	}
	e.Undo()
	if got := e.Text(); got != "abcd\nef\nghij" {
		t.Errorf("one undo: %q", got)
	}
	// carets alone: nothing to copy
	clip.SetContent("kept")
	e.Navigate(func(b *buffer.Buffer) { b.SetSpans([]buffer.Span{{Anchor: 1, Cursor: 1}, {Anchor: 6, Cursor: 6}}) })
	e.TypedShortcut(&fyne.ShortcutCopy{Clipboard: clip})
	if clip.Content() != "kept" {
		t.Errorf("carets copied %q", clip.Content())
	}
}
