// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"github.com/LaPingvino/quickshare"
)

// TestMain: the tests start in the Rigid style (versions_style.go): the
// revision tests were written for it.
func TestMain(m *testing.M) {
	pickerKinds = false
	llmAutoLookupModels = false   // no network from the tests (the lookup is tested against a local server)
	spellBackgroundNotify = false // no redraw from the scan goroutine: inline under the test driver, it races editor construction
	// the pages not laid out as one types: every edit would lay them out
	// at once (debounceAtOnce); printed_pages_test.go's switch it on
	countPrintedPages = false
	// the interface in English, whatever the machine's language: the
	// goldens and the tests' strings are English (i18n.go)
	systemLanguages = func() []string { return []string{"en"} }
	// ACCOLADE_TEST_LANG=pt-BR: the interface in another language, to
	// look for what breaks there (most tests then fail on their English)
	if l := os.Getenv("ACCOLADE_TEST_LANG"); l != "" {
		setUILanguage(l)
	}
	defaultStyle = styleRigid
	defaultLook = "menus"
	// what Accolade keeps in its data folder (kept sources, the sources
	// links were looked at against: relink.go) never in the real one
	data, err := os.MkdirTemp("", "accolade-data-")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_DATA_HOME", data)
	// nor the settings: a test that saves them (a ribbon toggle, Preferences)
	// with no folder of its own writes here, never the user's settings.json
	realHome, _ = os.UserHomeDir()
	// Go's own folders stay where they are: a test that runs `go list -m`
	// (lexingtonSamples) finds the module cache under the real home
	for _, k := range []string{"GOPATH", "GOMODCACHE", "GOCACHE", "GOENV"} {
		if os.Getenv(k) == "" {
			if v, err := exec.Command("go", "env", k).Output(); err == nil {
				if s := strings.TrimSpace(string(v)); s != "" {
					os.Setenv(k, s)
				}
			}
		}
	}
	home, err := os.MkdirTemp("", "accolade-home-")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", home)
	os.Setenv("USERPROFILE", home) // Windows: os.UserHomeDir reads USERPROFILE
	// the pages OCR read, kept: in the test home, not the user's cache
	ocrCacheDir = func() string { return filepath.Join(home, ".cache", "accolade", "ocr") }
	// the browser that prints PDFs keeps the real home: Chrome on macOS
	// does not start in an empty one (its own profile is a temp folder)
	browserEnv = func() []string {
		env := os.Environ()
		for i, kv := range env {
			if strings.HasPrefix(kv, "HOME=") {
				env[i] = "HOME=" + realHome
			} else if strings.HasPrefix(kv, "USERPROFILE=") {
				env[i] = "USERPROFILE=" + realHome
			}
		}
		return env
	}
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	// Lexington's settings were read before all this, as the program started,
	// from the real home: again, from the empty one (settings_random_test.go)
	reloadLexingtonSettings()
	// no phones looked for or answered (phone_transfer.go): a dialog opened
	// by a test finds nothing and touches nothing until it is closed. The
	// search never comes back on its own: the keyboard audit hides dialogs
	// without their OnClosed, and a search that came back would refresh
	// its list from its own goroutine during later tests (a race).
	phoneDiscover = func(ctx context.Context, wait time.Duration) ([]quickshare.Device, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	phoneServe = func(ctx context.Context, r *quickshare.Receiver) error { <-ctx.Done(); return nil }
	code := m.Run()
	os.RemoveAll(data)
	os.RemoveAll(home)
	os.Exit(code)
}

// realHome is the user's home before TestMain moved it.
var realHome string

// The ribbon replaces the menu bar (no double bar); its ☰ has the same
// menus.
func TestRibbonMenusButton(t *testing.T) {
	w := newTestWindow(t, "INT. BARN - DAY\n\nRain.\n")
	r := ribbonOnFor(t, w)
	if !nativeMenus && w.fyneWindow.MainMenu() != nil {
		t.Error("Ribbon mode keeps the menu bar: a double bar")
	}
	if r.menus == nil || r.menus.AccessibilityLabel() == "" {
		t.Fatal("no ☰ button, or no name for it")
	}
	same := func() {
		t.Helper()
		var got, want strings.Builder
		for _, it := range w.menusMenu().Items {
			got.WriteString("# " + it.Label + "\n")
			dumpMenuItems(&got, it.ChildMenu.Items, 1)
		}
		bar := w.menuBar(w.cmdEnv())
		bar.Items[0].Items = append(bar.Items[0].Items, fyne.NewMenuItemSeparator(), fyne.NewMenuItem("Quit", func() {}))
		for _, m := range bar.Items {
			want.WriteString("# " + m.Label + "\n")
			dumpMenuItems(&want, m.Items, 1)
		}
		if got.String() != want.String() {
			t.Errorf("☰ differs from the menu bar:\n%s", lineDiff(want.String(), got.String()))
		}
	}
	same()
	// the ☰ shows a menu by it, and the keyboard reaches it: a key tip
	w.showMenusAt(r.menus)
	if w.fyneWindow.Canvas().Overlays().Top() == nil {
		t.Error("☰ opened no menu")
	}
	w.fyneWindow.Canvas().Overlays().Remove(w.fyneWindow.Canvas().Overlays().Top())
	w.keyPreview(fyne.KeyF10, 0)
	if r.menus.tip == "" {
		t.Error("☰ has no key tip")
	}
	r.leaveKeyTips(true)
	// Menus mode: the menu bar is back
	w.settings.SetString(lookPref, "menus")
	w.applyEditorSettings()
	if w.fyneWindow.MainMenu() == nil {
		t.Error("Menus mode: no menu bar")
	}
}
