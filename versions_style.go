// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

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
// their role says, once: Production → Rigid, Writer → Flexible.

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

// migratedStyle is the style of a user from before the styles: Rigid if
// they worked as Production, else Flexible.
func migratedStyle(role string) string {
	if role == roleProduction {
		return styleRigid
	}
	return styleFlexible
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
	w.followInPreferences(revisionStylePref)
	w.refreshMenu()
	w.updateRevisionMarks()
	w.setStatus(T(styleLines[map[bool]int{false: 0, true: 1}[style == styleRigid]]))
}
