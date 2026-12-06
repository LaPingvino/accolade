// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package editor

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// A headless editor edits, moves, undoes and lays out with no Fyne app
// running: run in a process of its own, where none is (the package's
// other tests may have started one).
func TestHeadlessWithoutApp(t *testing.T) {
	if os.Getenv("EDITOR_HEADLESS_CHILD") == "1" {
		e := NewHeadless("INT. BARN - DAY\n\nRain falls on the roof.\n", 12)
		e.SetCursorOffset(3)
		e.TypedRune('x')
		e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
		e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		e.Undo()
		e.SetPageRows(5)
		e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
		v := e.View()
		if len(v.Layout.Rows) < 4 { // wrapped at 12 columns
			os.Stdout.WriteString("rows: too few\n")
		}
		os.Stdout.WriteString("text:" + e.Text())
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHeadlessWithoutApp$")
	cmd.Env = append(os.Environ(), "EDITOR_HEADLESS_CHILD=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("headless editor failed: %v\n%s", err, out)
	}
	if strings.Contains(string(out), "Fyne error") || strings.Contains(string(out), "rows:") {
		t.Errorf("headless editor asked for an app, or laid out nothing:\n%s", out)
	}
	if !strings.Contains(string(out), "text:INTx. BARN") {
		t.Errorf("headless editing went wrong:\n%s", out)
	}
}
