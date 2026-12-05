// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import "os"

// The versions' two styles (docs/help/versions.md): one model, two ways
// of working with it, chosen per user (Preferences > Versions &
// Production, the Versions tab's Style).
//
//   - Flexible: write freely; sent-out versions stay strict and
//     comparable. The margin shows the changes since a version of your
//     choice (your last sent-out one unless you choose another); Record
//     as Sent Out keeps what went out.
//   - Rigid: lock pages, issue Blue pages, A-pages, as in Final Draft.
//     The Versions tab has a Rigid group (Lock Pages, Issue Revision…),
//     and the marks are the official line's revision sets.
//
// Flexible is a new user's. A user from before the styles gets the one
// their role said, once (Accolade before 0.24 had a Writer/Production
// switch): Production → Rigid, Writer → Flexible; a user from before the
// role too, Rigid if their settings show they used production.

const (
	revisionStylePref = "revision-style"
	styleFlexible     = "flexible"
	styleRigid        = "rigid"
)

// defaultStyle is a new user's style. The tests start in Rigid, as
// they start in Production (TestMain): the revision tests were written
// for it.
var defaultStyle = styleFlexible

// styleLabels are the styles as Preferences and the Versions tab name
// them; styleLines say what each is, in a line.
var (
	styleLabels = []string{TL("Flexible"), TL("Rigid")}
	styleLines  = []string{
		TL("Flexible: write freely; sent-out versions stay strict and comparable."),
		TL("Rigid: lock pages, issue Blue pages, A-pages, as in Final Draft."),
	}
)

func styleLabel(style string) string {
	if style == styleRigid {
		return styleLabels[1]
	}
	return styleLabels[0]
}

func styleOfLabel(label string) string {
	if label == styleLabels[1] {
		return styleRigid
	}
	return styleFlexible
}

// The settings the role was kept in (before 0.24), read once for the
// style and then taken out (retiredSettings, settings.go).
const (
	oldRolePref        = "role"
	oldScriptRolesPref = "script-roles"
)

// migratedStyle is the style of a user from before the styles, from
// their settings file as it was: Rigid if they worked as Production, or
// (from before the role) their settings show they used production; read
// reads a recent script (nil: none looked at).
func migratedStyle(data map[string]any, read func(path string) ([]byte, error)) string {
	if role, ok := data[oldRolePref].(string); ok {
		if role == "production" {
			return styleRigid
		}
		return styleFlexible
	}
	if usedProduction(data, read) {
		return styleRigid
	}
	return styleFlexible
}

// productionDefaults are the production preferences as they start: one
// changed means production was worked on.
var productionDefaults = map[string]any{
	sceneNumberStylePref:  "10A",
	revisionMarksPref:     "last",
	revisionHeaderPref:    "{set} Revision – {date}",
	revisionDatePref:      "02/01/06",
	"export-revisions":    true,
	"export-page-colours": false,
	continuedsPref:        false,
	"report-kind":         "scenes",
	breakdownHiddenPref:   false,
}

// maxRoleScan is how many recent scripts are looked at, and how much of
// each (bytes), for a lock or an issue.
const (
	maxRoleScan     = 20
	maxRoleScanSize = 4 << 20
)

// usedProduction tells whether the settings show production was used: a
// production folder kept for a script, a production preference changed,
// a recent script locked or issued.
func usedProduction(data map[string]any, read func(path string) ([]byte, error)) bool {
	if list, ok := data["production-files"].([]any); ok && len(list) > 0 {
		return true
	}
	for k, def := range productionDefaults {
		if v, ok := data[k]; ok && v != def {
			return true
		}
	}
	if read == nil {
		return false
	}
	recent, _ := data["recent-files"].([]any)
	for i, p := range recent {
		path, ok := p.(string)
		if !ok || i >= maxRoleScan || bundleKindOf(path) != notBundle || isMarkdownFile(path) {
			continue
		}
		b, err := read(path)
		if err != nil || len(b) > maxRoleScanSize {
			continue
		}
		text, _ := decodeScript(b)
		if _, ok := productionBlock(text); ok && (sceneLockOf(text).locked || pageLockOf(text) != nil || currentRevisionOf(text) != "") {
			return true
		}
	}
	return false
}

// readSmall reads a file, if it is not larger than maxRoleScanSize.
func readSmall(path string) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.Size() > maxRoleScanSize {
		return nil, os.ErrInvalid
	}
	return os.ReadFile(path)
}

// rigid tells whether the user works in the Rigid style.
func (w *MainWindow) rigid() bool {
	return w.settings != nil && w.settings.GetString(revisionStylePref) == styleRigid
}

// setStyle sets the user's style, and what follows it: the margin's
// marks, the Versions tab, Preferences if open.
func (w *MainWindow) setStyle(style string) {
	if w.settings == nil || w.settings.GetString(revisionStylePref) == style {
		return
	}
	w.settings.SetString(revisionStylePref, style)
	_ = w.settings.Save()
	w.styleChanged()
}
