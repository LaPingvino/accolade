// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Merge Changes in the window and in the terminal: the same base found,
// a conflict edited and a change taken alike, the same text merged, and
// the drafts kept around it.
func TestTUIMergeChangesBothFrontEnds(t *testing.T) {
	const script = "INT. KITCHEN - NIGHT\n\nAnna loads the revolver.\n\nEXT. YARD - DAY\n\nDogs bark.\n"
	w, path := scriptWindow(t, script)
	saveDraftNow(t, w, "Sent")
	ours := strings.Replace(script, "loads", "hides", 1)
	w.textEditor.SetText(ours)
	if err := os.WriteFile(path, []byte(ours), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "x.fountain")
	theirs := strings.Replace(strings.Replace(script, "loads", "cleans", 1), "Dogs bark.", "Dogs howl.", 1)
	os.WriteFile(p, []byte(theirs), 0o644)
	ds := readDraftsNewest(t, w)
	oc, err := w.readOutside(p)
	if err != nil {
		t.Fatal(err)
	}
	base := w.mergeBase(ds, oc.text, ours, w.mergeOptions(oc.text, oc.lossy))
	const edited = "Anna hides and cleans the revolver."

	// the terminal: the command with the file, the conflict edited, the
	// other change taken, merged
	m, ts := tuiOn(t, w.settings, path)
	if err := ts.runCommand(cmd("file.mergeChanges"), p); err != nil {
		t.Fatal(err)
	}
	if ts.list == nil || !strings.Contains(ts.list.title, "2 changes from x.fountain") {
		t.Fatalf("no merge list: %+v (%s)", ts.list, ts.status)
	}
	if row := ts.list.rows[ts.list.at].text; !strings.Contains(row, "[Leave] Both changed this") {
		t.Fatalf("the cursor on %q", row)
	}
	tuiType(m, "e<C-u>"+edited+"<Enter>")
	if row := ts.list.rows[ts.list.at].text; !strings.Contains(row, "[Leave] They changed:") {
		t.Fatalf("after the edit, on %q", row)
	}
	tuiType(m, "t")
	if !strings.Contains(ts.list.title, "2 taken") {
		t.Fatalf("title %q", ts.list.title)
	}
	tuiType(m, "m")
	got := ts.ed.Text()
	if !strings.Contains(got, edited) || !strings.Contains(got, "Dogs howl.") {
		t.Fatalf("the terminal merged:\n%s (%s)", got, ts.status)
	}
	// what is left is offered still: theirs where the writer edited it
	if ts.list == nil || !strings.Contains(ts.list.title, "1 change from x.fountain") || !strings.Contains(ts.status, "Merged 2 changes") {
		t.Errorf("after the merge: %+v (%s)", ts.list, ts.status)
	}
	tuiType(m, "<Esc>")
	tds, _ := ts.versions()
	if len(tds) < 3 || !strings.HasPrefix(tds[0].Name, "Merged from x.fountain") {
		t.Errorf("the terminal's versions: %v", tds)
	}
	ts.undo()
	if ts.ed.Text() != ours {
		t.Errorf("the terminal's Undo: %q", ts.ed.Text())
	}

	// the window: its Compare tab, from the base it finds
	cv := showMerge(w, ds, base, oc)
	cv.choices[0].SetSelected(choiceEdit)
	cv.merge.edits[0] = edited
	cv.choices[1].SetSelected(choiceTake)
	var merr error
	w.applyMerge(cv.merge, func(e error) { merr = e })
	if merr != nil {
		t.Fatal(merr)
	}
	if w.textEditor.Text() != got {
		t.Errorf("the window merged:\n%s\nthe terminal:\n%s", w.textEditor.Text(), got)
	}
}
