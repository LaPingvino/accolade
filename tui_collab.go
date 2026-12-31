// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"strings"

	"github.com/LaPingvino/accolade/internal/collab"
)

// Editing together in a terminal (Joop, 2026-12-06: "it would be really
// cool if the collab option works over TUI"): the same sharing as the
// window's (collab_session.go) — :edit-together shares the script and
// shows its link, :join-shared-script joins one by its link, the others'
// cursors and selections are marked in the text with their names, the
// info row says who is here and on which line, the status line who came
// and who left. Everything is plain text, for a screen reader too. What
// only the window shares besides (the source, the Table Read) stays the
// window's: a source shared by a peer is left as it is.

// The terminal's turn: the network's messages and the timers come on
// goroutines of their own; uiRun queues them and wakes the terminal's
// loop, which runs them between keys (tuiTerm.run).

// uiRun queues f for the terminal's loop.
func (t *tuiSession) uiRun(f func()) {
	t.jobsMu.Lock()
	t.jobs = append(t.jobs, f)
	wake := t.wake
	t.jobsMu.Unlock()
	if wake != nil {
		wake()
	}
}

// runJobs runs what was queued (uiRun), in order; it reports whether it
// ran any.
func (t *tuiSession) runJobs() bool {
	ran := false
	for {
		t.jobsMu.Lock()
		jobs := t.jobs
		t.jobs = nil
		t.jobsMu.Unlock()
		if len(jobs) == 0 {
			return ran
		}
		for _, f := range jobs {
			f()
		}
		ran = true
	}
}

// The terminal as a sharer (collab_session.go).

func (t *tuiSession) uiTimerSet() *uiTimers { return &t.timers }

// sharingShown: the info row says it as it is drawn (sharingInfo).
func (t *tuiSession) sharingShown() {}

// hereShown says who came and who left on the status line; a
// follow-only viewer follows the first one here who leads.
func (t *tuiSession) hereShown(came string) {
	if came != "" {
		t.setStatus(came)
	}
	s := t.shared
	if s == nil || !s.followOnly || s.follow != "" {
		return
	}
	for _, p := range s.session.Here() {
		if !p.View {
			follow(t, p.Replica)
			return
		}
	}
}

func (t *tuiSession) peersShown() {}

// takeShared takes a setting of the script from the peers.
func (t *tuiSession) takeShared(key, value string) {
	switch key {
	case "language":
		if value != t.language {
			t.language = t.languageFor(t.lex(), value)
			t.languageSaid = true
			t.applyFormat()
		}
	case "markdown":
		if on := value == "true"; on != t.markdown {
			t.markdown = on
			t.applyFormat()
		}
	case "format":
		if value != t.scriptFormatKey() {
			t.setScriptFormat(value)
			if t.settings != nil {
				_ = t.settings.Save()
			}
			t.applyFormat()
		}
	}
}

func (t *tuiSession) remoteEdited(string, string, []collab.Edit) {}

// storeShared writes the shared breakdown or schedule where the script's
// extras are.
func (t *tuiSession) storeShared(name string) {
	var err error
	switch name {
	case breakdownMap:
		_, err = t.keepBreakdown(t.writeExtraJSON)
	case scheduleMap:
		err = t.keepSchedule(t.writeExtraJSON)
	}
	if err != nil {
		t.setStatus(err.Error())
	}
}

func (t *tuiSession) hereLine() int { return editorCursorLine(t.ed) }

func (t *tuiSession) followTo(line int) { t.goToLine(line) }

func (t *tuiSession) sharingStarted(bool) {
	if k, ok := sideKindOf("chat"); ok { // chat beside the script from the start, as the window's pane;
		_ = t.openSide(k, false) // a narrow terminal keeps it out of sight until it widens
	}
	if s := t.shared; s != nil && s.followOnly {
		t.setStatus(T("Following only: your cursor goes where the others write, and nothing here is sent to them"))
		t.hereShown("")
	}
}

func (t *tuiSession) sharedDocChanged(string) {}
func (t *tuiSession) keepingSharedState()     {}
func (t *tuiSession) sharingStopped(bool)     {}

func (t *tuiSession) peerSaved(ho *peerHandOff) {
	if ho == nil {
		return
	}
	switch ho.kind {
	case handOffPeerLeft:
		hint := T(":record-as-sent-out to mark it as sent out to %s", ho.who)
		if t.status != "" {
			t.setStatus(t.status + " · " + hint)
		} else {
			t.setStatus(T("%s left the shared session", ho.who) + " · " + hint)
		}
	case handOffSessionEnd:
		t.setStatus(T("You left the shared script: :record-as-sent-out to mark it as sent out to %s", ho.who))
	default:
		t.setStatus(T("%s saved this version: :record-as-sent-out to mark it as sent out to %s", ho.who, ho.who))
	}
}

// sharingInfo is the info row's word on sharing: how many are here, and
// who, on which line ("" not shared).
func (t *tuiSession) sharingInfo() string {
	s := t.shared
	if s == nil {
		return ""
	}
	out := t.sharingStatus()
	var names []string
	for _, p := range s.session.Here() {
		n := T("%s on line %d", p.Name, p.Line+1)
		switch {
		case p.Replica == s.follow:
			n = T("%s on line %d, followed", p.Name, p.Line+1)
		case p.View:
			n = T("%s, following only", p.Name)
		}
		names = append(names, n)
	}
	if len(names) > 0 {
		out += ": " + strings.Join(names, "; ")
	}
	return out
}

// The commands (tui_marks.go).

// shareCmd is Edit Together…: on a script not shared yet, what sharing
// means and Share or Cancel; then (or on one shared already) its link.
func (t *tuiSession) shareCmd() error {
	if t.shared != nil {
		t.showShareLink()
		return nil
	}
	title := strings.TrimSuffix(cmd("file.share").labelIn(t.cmdEnv()), "…")
	l := &tuiList{title: title}
	text := T("Share this script to write it together? Its link comes next, to send to whoever you write with.") + "\n\n" + shareExplained()
	for _, ln := range wrapRows(text, tuiWrap) {
		l.rows = append(l.rows, tuiRow{text: ln})
	}
	share := tuiRow{text: T("Share"), act: func() {
		if _, err := newSharedKey(t); err != nil {
			t.setStatus(err.Error())
			return
		}
		t.showShareLink()
	}}
	shareRecord := tuiRow{text: T("Share and record as sent out"), act: func() {
		recordShareStartIn(t, func(hash string, err error) {
			if err != nil {
				t.setStatus(err.Error())
				return
			}
			if _, err := newSharedKey(t); err != nil {
				t.setStatus(err.Error())
				return
			}
			if t.shared != nil && hash != "" {
				t.shared.recordedHash = hash
			}
			t.showShareLink()
		})
	}}
	l.rows = append(l.rows, tuiRow{}, share, shareRecord, tuiRow{text: T("Cancel"), act: func() {}})
	l.at = len(l.rows) - 3 // on Share
	t.showList(l)
	return nil
}

// tuiWrap is the width a list's paragraphs are wrapped to.
const tuiWrap = 72

// showShareLink shows the shared script's link to send (on the
// terminal's clipboard too, and the system's where the terminal passes
// it on), and Stop sharing.
func (t *tuiSession) showShareLink() {
	s := t.shared
	if s == nil {
		return
	}
	link := shareLink(s.key)
	t.copyText(link)
	l := &tuiList{title: T("Edit Together")}
	for _, ln := range wrapRows(shareExplained(), tuiWrap) {
		l.rows = append(l.rows, tuiRow{text: ln})
	}
	// the web link, which opens anywhere, and Accolade's own (join_link.go)
	for _, p := range [][2]string{{T("The web link, for any browser"), link}, {T("Open in Accolade"), appLink(s.key)}} {
		l.rows = append(l.rows, tuiRow{}, tuiRow{text: p[0] + ":"})
		for _, ln := range wrapRows(p[1], tuiWrap) {
			l.rows = append(l.rows, tuiRow{text: ln})
		}
	}
	l.rows = append(l.rows, tuiRow{},
		tuiRow{text: T("Copy the link"), act: func() { t.copyLink() }},
		tuiRow{text: T("Copy the Accolade link"), act: func() { t.copyText(appLink(s.key)); t.setStatus(T("Link copied")) }},
		tuiRow{text: T("Stop sharing"), act: func() { t.leaveShared() }})
	l.at = len(l.rows) - 3
	t.showList(l)
	t.setStatus(T("Link copied"))
}

// copyText puts text on the terminal's clipboard (:paste) and, through
// the terminal, on the system's (copyOut: OSC 52, where the terminal
// takes it).
func (t *tuiSession) copyText(text string) {
	t.clip = text
	if t.copyOut != nil {
		t.copyOut(text)
	}
}

// copyLink is Copy the Link.
func (t *tuiSession) copyLink() {
	if t.shared == nil {
		return
	}
	t.copyText(shareLink(t.shared.key))
	t.setStatus(T("Link copied: whoever has it can read and edit the script with you"))
}

// joinArg joins the shared script arg links to (its link or key), or
// asks for it: in place of the document, asking first if it has changes
// not saved.
func (t *tuiSession) joinArg(arg string) error {
	if arg = strings.TrimSpace(arg); arg == "" {
		t.ask(T("Link or key")+":", "", nil, func(a string) {
			if strings.TrimSpace(a) == "" {
				return
			}
			if err := t.joinArg(a); err != nil {
				t.setStatus(err.Error())
			}
		})
		return nil
	}
	key, follow, err := parseJoin(arg) // the web link, Accolade's or the key (join_link.go)
	if err != nil {
		return err
	}
	if t.shared != nil && t.shared.key == key {
		return errors.New(T("You are editing this script together already"))
	}
	return t.replacing(func() error {
		t.newDoc(false, "") // nothing of this document's goes to the shared one's
		startSharing(t, key, true, follow)
		if !t.shared.followOnly {
			t.setStatus(T("Joining the shared script…"))
		}
		return nil
	})
}

// leaveShared is Leave: the script stays here, as it is.
func (t *tuiSession) leaveShared() {
	if t.shared == nil {
		return
	}
	ho := prepareSessionEndHandOff(t, handOffSessionEnd)
	leaveSharing(t)
	if ho != nil {
		t.peerSaved(ho)
		return
	}
	t.setStatus(T("You left the shared script: it stays here as it is"))
}

// followArg follows the one here arg names, or lists who is here (Enter
// follows; the one followed: Enter stops).
func (t *tuiSession) followArg(arg string) error {
	s := t.shared
	if s == nil {
		return nil
	}
	here := s.session.Here()
	if arg = strings.TrimSpace(arg); arg != "" {
		for _, p := range here {
			if strings.EqualFold(p.Name, arg) {
				follow(t, p.Replica)
				return nil
			}
		}
		for _, p := range here {
			if strings.HasPrefix(strings.ToLower(p.Name), strings.ToLower(arg)) {
				follow(t, p.Replica)
				return nil
			}
		}
		return errors.New(T("They are not here any more"))
	}
	l := &tuiList{title: T("Follow"), keys: T("Enter follows them: your cursor goes where theirs is, until you type")}
	for _, p := range here {
		text := T("%s on line %d", p.Name, p.Line+1)
		if p.Replica == s.follow {
			text = T("%s on line %d, followed", p.Name, p.Line+1)
		}
		l.rows = append(l.rows, tuiRow{text: text, act: func() { follow(t, p.Replica) }})
	}
	if len(l.rows) == 0 {
		l.rows = append(l.rows, tuiRow{text: T("Nobody else is here yet")})
	}
	t.showList(l)
	return nil
}

// wrapRows is text in rows of at most width runes, broken between words
// (a word longer than a row, a link, broken where it must); its lines
// break where it has them.
func wrapRows(text string, width int) []string {
	var out []string
	for _, para := range strings.Split(text, "\n") {
		var row []rune
		for _, word := range strings.Fields(para) {
			w := []rune(word)
			if len(row) > 0 && len(row)+1+len(w) > width {
				out = append(out, string(row))
				row = nil
			}
			for len(w) > width {
				if len(row) > 0 {
					out = append(out, string(row))
					row = nil
				}
				out = append(out, string(w[:width]))
				w = w[width:]
			}
			if len(row) > 0 {
				row = append(row, ' ')
			}
			row = append(row, w...)
		}
		out = append(out, string(row))
	}
	return out
}
