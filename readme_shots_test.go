// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/software"
)

// TestReadmeScreenshots writes the README's screenshots (screenshots/)
// with UPDATE_SCREENSHOTS=1: the sample (examples/sample.accolade), and
// for variation a first start, the story as Markdown, and the Russian
// and Arabic samples; redo them each release:
//
//	UPDATE_SCREENSHOTS=1 go test -count=1 -run 'TestReadmeScreenshots$' .
//
// They are drawn at twice the scale, crisp on a high-DPI screen, and
// shrunk losslessly by zopflipng (or optipng) when it is on the PATH:
// zopflipng takes a minute or so a shot, all at once.
func TestReadmeScreenshots(t *testing.T) {
	if os.Getenv("UPDATE_SCREENSHOTS") == "" {
		t.Skip("UPDATE_SCREENSHOTS=1 writes screenshots/")
	}
	dir := "screenshots"
	if d := os.Getenv("SHOT_DIR"); d != "" {
		dir = d
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var written []string
	defer func() { shrinkPNGs(t, written) }()
	desktop := fyne.NewSize(1280, 800)
	shot := func(win fyne.Window, name string) {
		t.Helper()
		c := win.Canvas()
		crisp(c)
		win.Content().Refresh()
		p := filepath.Join(dir, name)
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, c.Capture()); err != nil {
			t.Fatal(err)
		}
		f.Close()
		written = append(written, p)
	}
	fit := func(t *testing.T, w *MainWindow, size fyne.Size) *MainWindow {
		crisp(w.fyneWindow.Canvas())
		keepDockSettings(t, w)
		ribbonOnFor(t, w)
		w.fyneWindow.Resize(size)
		w.onWindowWidth(size.Width)
		return w
	}
	open := func(t *testing.T, size fyne.Size) *MainWindow {
		return fit(t, sampleWindow(t, sampleAccolade), size)
	}

	// at a scene's dialogue: the last timber-yard scene, the dog's owner in doubt
	atScene := func(w *MainWindow) {
		text := w.textEditor.Text()
		w.goToScript(strings.Count(text, "\n")) // from below: the scene's heading at the top
		w.goToScript(strings.Count(text[:strings.Index(text, "EXT. PITCHUGIN'S TIMBER-YARD - DAY #5#")], "\n"))
	}

	// 1: the ribbon, the script and its pages beside it
	t.Run("main", func(t *testing.T) {
		w := open(t, desktop)
		atScene(w)
		v := previewAndWait(t, w)
		w.ribbon.selectTab("Write")
		v.toAnchor(2, 0) // page 2: the scene begins
		v.showInSight()
		waitFor(t, "the page painted", func() bool { return v.image(2) != nil })
		shot(w.fyneWindow, "main.png")
		// 6: the same in the dark
		w.app.setColorScheme("dark")
		shot(w.fyneWindow, "main-dark.png")
		w.app.setColorScheme("light")
	})

	// 2: adapting: the source beside the script, the scene's passages lit
	t.Run("adapting", func(t *testing.T) {
		w := open(t, desktop)
		atScene(w)
		s := sampleSource(w)
		w.sideSplit.SetOffset(0.4)
		s.follow()
		first := -1
		for i := range s.lit {
			if first < 0 || i < first {
				first = i
			}
		}
		s.scrollToTop(first) // the scene's first passage at the top
		shot(w.fyneWindow, "adapting.png")
	})

	// 3: the structure: the cards beside the outline, the sample's scenes
	// put into two sequences with a synopsis each (in the window only)
	t.Run("structure", func(t *testing.T) {
		w := open(t, desktop)
		w.textEditor.SetText(withStructure(w.textEditor.Text()))
		w.togglePane("outline")
		w.toggleCards()
		shot(w.fyneWindow, "structure.png")
	})

	// 4: the Table Read, the cast to pick from beside
	t.Run("tableread", func(t *testing.T) {
		w := open(t, desktop)
		atScene(w)
		cmd("view.tableRead").run(w)
		v := w.tableRead
		v.win.Resize(desktop)
		v.goLine(w.scriptCursorLineNow() + 4)
		v.togglePanel()
		shot(v.win, "tableread.png")
		cmd("tableread.close").run(w)
	})

	// 5: on a phone
	t.Run("phone", func(t *testing.T) {
		w := open(t, fyne.NewSize(380, 800))
		atScene(w)
		shot(w.fyneWindow, "phone.png")
	})

	// 7: the first start, no document opened: New's script, as a new
	// user sees it (the Writer role and the ribbon, where the tests start
	// in Production and Menus: TestMain)
	t.Run("start", func(t *testing.T) {
		holdUI(t)
		w, _ := newDialogTestWindow(t)
		w = fit(t, w, desktop)
		role := w.settings.GetString(rolePref)
		w.workAs(roleWriter)
		// the settings are the process's: the role put back after
		t.Cleanup(func() { w.workAs(role) })
		w.setStatus("") // not the role's "Working as Writer"
		shot(w.fyneWindow, "start.png")
	})

	// 8: prose: the story as Markdown, its outline and pages beside it
	t.Run("markdown", func(t *testing.T) {
		data, err := os.ReadFile(filepath.Join("examples", "a-chameleon.md"))
		if err != nil {
			t.Fatal(err)
		}
		holdUI(t)
		w, _ := newDialogTestWindow(t)
		p := filepath.Join(t.TempDir(), "a-chameleon.md")
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := w.LoadFile(p); err != nil {
			t.Fatal(err)
		}
		w = fit(t, w, desktop)
		w.togglePane("outline")
		w.preview() // the Live Preview, as pages
		shown := make(chan *pageView, 8)
		pagesInto(t, shown)
		w.previewPane.mode.SetSelected(previewPages)
		t.Cleanup(func() { w.settings.SetBoolean(previewPagesPref, false) })
		v := awaitPages(t, shown)
		w.ribbon.selectTab("Write")
		waitFor(t, "the page painted", func() bool { return v.image(0) != nil })
		shot(w.fyneWindow, "markdown.png")
	})

	// 9, 10: scripts in other languages, the Russian sample and the
	// Arabic one right to left, with their pages (the interface itself is
	// in English: it has no translations)
	for _, lang := range []string{"ru", "ar"} {
		t.Run("script-"+lang, func(t *testing.T) {
			holdUI(t)
			w := fit(t, langSampleWindow(t, lang), desktop)
			v := previewAndWait(t, w)
			v.toAnchor(1, 0) // the script's first page
			v.showInSight()
			w.ribbon.selectTab("Write")
			waitFor(t, "the page painted", func() bool { return v.image(1) != nil })
			shot(w.fyneWindow, "script-"+lang+".png")
		})
	}
}

// withStructure is the sample's text with two sequences and a synopsis
// under each scene: what the cards and the outline show of a script on
// its way.
func withStructure(text string) string {
	synopses := []string{
		"Noon. Otchumyelov crosses the square; a shout: someone has been bitten.",
		"A white borzoy puppy slips out of a general's gate.",
		"Hryukin catches the puppy by the leg.",
		"",
		"Otchumyelov turns towards the crowd.",
		"Whose dog is it? With each answer the verdict turns.",
	}
	var b strings.Builder
	scene := 0
	boneyard := false
	for _, line := range strings.SplitAfter(text, "\n") {
		if strings.HasPrefix(line, "/*") {
			boneyard = true
		}
		if boneyard {
			boneyard = !strings.Contains(line, "*/")
			b.WriteString(line)
			continue
		}
		heading := strings.HasPrefix(line, "EXT. ") || strings.HasPrefix(line, "INT. ") || strings.HasPrefix(line, ".OMITTED")
		if heading && scene == 0 {
			b.WriteString("# The bite\n\n")
		}
		if heading && scene == 4 {
			b.WriteString("# The verdict\n\n")
		}
		b.WriteString(line)
		if heading {
			if scene < len(synopses) && synopses[scene] != "" {
				b.WriteString("\n= " + synopses[scene] + "\n")
			}
			scene++
		}
	}
	return b.String()
}

// shrinkPNGs shrinks the PNGs at paths losslessly, at once, with
// zopflipng or else optipng; as they are if neither is on the PATH.
func shrinkPNGs(t *testing.T, paths []string) {
	var tool func(p string) *exec.Cmd
	if z, err := exec.LookPath("zopflipng"); err == nil {
		tool = func(p string) *exec.Cmd { return exec.Command(z, "-y", p, p) }
	} else if o, err := exec.LookPath("optipng"); err == nil {
		tool = func(p string) *exec.Cmd { return exec.Command(o, "-quiet", "-o5", "-strip", "all", p) }
	} else {
		t.Log("neither zopflipng nor optipng on the PATH: the PNGs are not shrunk")
		return
	}
	var wg sync.WaitGroup
	for _, p := range paths {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if out, err := tool(p).CombinedOutput(); err != nil {
				t.Errorf("shrinking %s: %v %s", p, err, out)
			}
		}()
	}
	wg.Wait()
}

// crisp draws c at twice the scale.
func crisp(c fyne.Canvas) {
	if s, ok := c.(software.WindowlessCanvas); ok {
		s.SetScale(2)
	}
}
