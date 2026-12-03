// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Export's "open the containing folder?" opens it in the file manager,
// at a file:// address that holds any name.
func TestExportOpensTheFolder(t *testing.T) {
	w, _ := newDialogTestWindow(t)
	var opened string
	old := openFolder
	openFolder = func(dir string) { opened = dir }
	t.Cleanup(func() { openFolder = old })
	ed := NewExportDialog(w)
	out := filepath.Join(t.TempDir(), "my film #2", "film.pdf")
	ed.finishExport(nil, out)
	tapDialogButton(t, w, "Yes")
	if opened != filepath.Dir(out) {
		t.Errorf("opened %q", opened)
	}
	for path, want := range map[string]string{
		"/home/a/my film #2/50% done": "file:///home/a/my%20film%20%232/50%25%20done",
		`C:\Users\a\film`:             "file:///C:/Users/a/film",
	} {
		if filepath.Separator != '\\' && strings.Contains(path, `\`) {
			path = strings.ReplaceAll(path, `\`, "/") // (as Windows' ToSlash makes it)
		}
		if got := fileAddress(path).String(); got != want {
			t.Errorf("%s: %s, want %s", path, got, want)
		}
	}
}
