// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"hash/fnv"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/LaPingvino/accolade/internal/collab"
	"github.com/LaPingvino/accolade/internal/editor"
	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// Editing together, whatever shows the script: a script shared with a
// key (collab), its peers found through WebTorrent trackers and
// connected over WebRTC. The editor's changes become the document's ops;
// the peers' ops change the editor's text where they apply, keeping the
// cursor, and outside the undo history. docs/COLLAB.md has the design.
//
// Everything here works on a sharer — the window (collab_window.go) or a
// terminal (tui_collab.go) — through the session's editor and docFile,
// and asks the front end only to show what changed and to do what only
// it has (the window's source and Table Read). Both front ends share,
// join, send and take edits, see who is here and leave through this code.

// webVersion is the published web version, the link's page from the desktop.
const webVersion = "https://lapingvino.github.io/accolade/web/"

// shareLink is the link for a key: the web version's page (in the
// browser this page itself, wherever it is served); the desktop app
// takes it too.
func shareLink(k collab.Key) string {
	base := webVersion
	if p := pageBase(); p != "" {
		base = p
	}
	return base + "#k=" + k.String()
}

// keptSharedDir is where a shared script's state is kept, one file per
// room: beside the kept sources (the data folder; the browser's kept
// settings folder).
func keptSharedDir() string { return filepath.Join(filepath.Dir(keptSourcesDir()), "shared") }

func keptSharedPath(k collab.Key) string {
	r := k.Room()
	return filepath.Join(keptSharedDir(), hex.EncodeToString(r[:8])+".json")
}

// ownMarkPath marks a room whose script is this writer's own (they
// shared it): the browser keeps it as their script too (keepsOwnDraft),
// also after a reload, which comes back through joining.
func ownMarkPath(k collab.Key) string { return strings.TrimSuffix(keptSharedPath(k), ".json") + ".own" }

// keepsOwnDraft: the browser keeps the window's script as the writer's
// own (draft.json) when it is not shared, or shared by them. A script
// joined is kept only as the session's state, so joining never
// overwrites the script kept before.
func keepsOwnDraft(s *shared) bool { return s == nil || s.own }

// maxKeptState is the most the browser keeps of a shared script's state:
// its local storage is a few megabytes for everything (web/memfs.js).
const maxKeptState = 1 << 20

// sharedStatePause is how long editing pauses before the shared script's
// state is kept.
const sharedStatePause = time.Second

// shared is a script shared with peers: the window's, or a terminal's.
type shared struct {
	session *collab.Session
	network *collab.Network
	key     collab.Key
	stop    context.CancelFunc
	peers   int
	other   bool // a peer runs another version of Accolade
	// otherApp, otherOlder: that peer's Accolade version ("" if it did
	// not say), and whether its protocol is older than ours
	otherApp   string
	otherOlder bool
	stateTimer *uiTimer // keeping the state (keepSharedState)
	own        bool     // shared by this writer: their script too (keepsOwnDraft)
	// synced: the script's language and format are the peers' (joining,
	// once they sent them), so changes here go to them
	synced bool
	paused bool // let go of the peers while the page is hidden
	// followOnly: joined with the follow link, a viewer that edits
	// nothing (tableread_follow.go)
	followOnly bool
	// madeSource is the source Doc this side made (its source shared, or
	// picked while shared), to tell it so if another peer's wins
	madeSource string
	// who is here (session_tab.go): this side's replica; the line said
	// last; the beat saying it is still here; the one followed ("":
	// nobody), their name and line as last followed
	replica            string
	said               hereSaid // this side's place as said last (collab_cursors.go)
	saidHere           bool
	sayTimer           *uiTimer // a selection said once it rests
	beat               *uiTimer
	follow, followName string
	followLine         int
	// seen is who was here when it was last looked (replica: name), for
	// the word on who came and who left (hereChanged)
	seen map[string]string
	// formal hand-off tracking (collab_handoff.go): when this session
	// started (to ignore old saves replayed via hello), this side's save
	// sequence/hash, every peer seen during the session, each peer's last
	// offered save hash, the hash already recorded as sent out, and the
	// hash last offered on session end
	startedAt      time.Time
	saveSeq        int
	lastSavedHash  string
	everSeen       map[string]string
	peerSavedHash  map[string]string
	chatSeq        int
	chatUnread     int
	chatSeen       map[string]bool
	recordedHash   string
	endOfferedHash string
}

func newReplica() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// sharer is a front end that edits a script together with others: the
// window, or a terminal. The shared state is its docFile's (shared); the
// methods are what only the front end does.
type sharer interface {
	session
	// uiRun runs f in the front end's turn, from another goroutine (the
	// network's): the window's UI goroutine, a terminal's loop
	uiRun(f func())
	// uiTimerSet are the front end's timers (their functions run as
	// uiRun runs them)
	uiTimerSet() *uiTimers
	// sharingShown shows the sharing as it is now: the window's status
	// bar and Session tab, the terminal's info row
	sharingShown()
	// hereShown shows who is here as it is now (and the window's Table
	// Read follows them); came is who came and who left since, in words
	// ("" nobody): the terminal's status line says it, the window's
	// Session tab shows them
	hereShown(came string)
	// peersShown: the others' places moved (the window's outline and
	// cards show them as dots)
	peersShown()
	// takeShared takes a setting of the script from the peers: its
	// language, its format, Markdown or not, its source
	takeShared(key, value string)
	// remoteEdited: a peer's edits (by replica by) went into the text,
	// which was old (the window's history of changes)
	remoteEdited(by, old string, edits []collab.Edit)
	// storeShared writes the shared extra name (breakdownMap,
	// scheduleMap) as the docFile now holds it, and shows it
	storeShared(name string)
	// chatChanged: the chat changed (collab_chat.go)
	chatChanged()
	// hereLine is the line the others see this side on
	hereLine() int
	// followTo puts the script's cursor on line, as followed
	followTo(line int)
	// what the window shares besides the script (its source, the Table
	// Read): sharing started (joining or not), a Doc other than the
	// script changed, the state is being kept, sharing stopped (left:
	// for good), a peer explicitly saved or exported a copy (collab_handoff.go)
	sharingStarted(joining bool)
	sharedDocChanged(name string)
	keepingSharedState()
	sharingStopped(left bool)
	peerSaved(ho *peerHandOff)
}

// startSharing shares h's script with the peers that have key; joining,
// the script comes from them (the editor's text is replaced), or from
// the state kept when this window or page was in it before. follow:
// joined with the follow link, a viewer.
func startSharing(h sharer, key collab.Key, joining, follow bool) {
	d := h.doc()
	stopSharing(h)
	var session *collab.Session
	if joining {
		if b, err := os.ReadFile(keptSharedPath(key)); err == nil {
			session, _ = collab.Restore(key, newReplica(), b) // unreadable: from the peers
		}
	}
	restored := session != nil
	if session == nil {
		doc := collab.New(newReplica())
		if !joining {
			doc.SetText(h.scriptEditor().Text())
		}
		session = collab.NewSession(key, doc)
	}
	s := &shared{session: session, key: key, own: !joining, followOnly: joining && follow, startedAt: time.Now(), everSeen: map[string]string{}, peerSavedHash: map[string]string{}}
	if joining {
		_, err := os.Stat(ownMarkPath(key))
		s.own = err == nil
	}
	if inBrowser { // room for one shared script's state: this one
		if es, err := os.ReadDir(keptSharedDir()); err == nil {
			keep := strings.TrimSuffix(filepath.Base(keptSharedPath(key)), ".json")
			for _, e := range es {
				if strings.TrimSuffix(strings.TrimSuffix(e.Name(), ".json"), ".own") != keep {
					_ = os.Remove(filepath.Join(keptSharedDir(), e.Name()))
				}
			}
		}
	}
	if s.own && os.MkdirAll(keptSharedDir(), 0o755) == nil {
		_ = os.WriteFile(ownMarkPath(key), nil, 0o644)
	}
	s.session.App = appVersion()
	s.session.Run = h.uiRun // the document changes in the front end's turn only
	s.session.OnRemote = func(doc, by string) {
		if d.shared != s {
			return
		}
		s.synced = true
		if doc == collab.Script {
			applyRemote(h, by)
			return
		}
		h.sharedDocChanged(doc) // the source, in a Doc of its own (collab_source.go)
	}
	var replica string
	s.session.Do(func(d *collab.Doc) { replica = d.Replica() })
	// who this is, for the others' history of changes (changes.go)
	s.session.SetMeta(nameKey(replica), d.yourName())
	s.replica = replica
	s.session.OnHere = func() {
		if d.shared == s {
			hereChanged(h)
		}
	}
	s.session.OnMeta = func(key, value string) {
		if d.shared == s {
			if handleSavedMeta(h, key, value) {
				keepSharedState(h)
				return
			}
			s.synced = true
			h.takeShared(key, value)
			keepSharedState(h)
		}
	}
	s.session.OnMap = func(name string) {
		if d.shared != s {
			return
		}
		switch name { // a peer's change (collab_extras.go)
		case breakdownMap:
			takeSharedBreakdown(h)
		case scheduleMap:
			takeSharedSchedule(h)
		case chatMap:
			chatArrived(h)
		}
		keepSharedState(h)
	}
	s.session.OnLost = func(key, value string) {
		if d.shared == s && key == sourceMeta && value != "" && value != s.session.Meta(sourceMeta) {
			s.session.Drop(value) // a source picked here and there at once: the other's (collab_source.go)
			keepSharedState(h)
		}
	}
	s.session.OnMismatch = func(theirs int, app string) {
		if d.shared == s {
			s.other, s.otherApp, s.otherOlder = true, app, theirs < collab.Protocol
			h.sharingShown()
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.stop = cancel
	d.shared = s
	noteOutput() // a peer has the script: an issue made before may have gone out (issue_undo.go)
	if joining {
		var text string
		s.session.Do(func(d *collab.Doc) { text = d.Text() })
		h.scriptEditor().SetText(text)
		d.hasChanges = text != ""
	}
	if restored { // the peers' settings, as they were
		s.synced = true
		for _, k := range []string{"markdown", "language", "format", sourceMeta} {
			if v := s.session.Meta(k); v != "" {
				h.takeShared(k, v)
			}
		}
	}
	if joining {
		joinExtras(h) // the breakdown and schedule: the peers' (collab_extras.go)
	}
	if !joining {
		s.synced = true
		d.shareMeta("language", d.language)
		d.shareMeta("format", d.scriptFormatKey())
		d.shareMeta("markdown", strconv.FormatBool(d.markdown))
	}
	if !joining {
		d.shareBreakdownAnew() // the breakdown's tags (collab_extras.go)
		d.shareScheduleAnew()  // and the schedule
	}
	setPageKey(s.pageKey()) // a reload of the page comes back to it (a viewer's as one)
	keepSharedState(h)
	if s.followOnly { // the follow link's: a viewer, whose presence says so
		s.session.Viewer = true
	}
	chatBaseline(h)   // a kept chat history is not unread (collab_chat.go)
	sayPlace(h, true) // who is here (session_tab.go)
	hereBeat(h, s)
	connectShared(h, ctx, s)
	h.sharingShown()
	h.sharingStarted(joining) // the window's source and Table Read (collab_source.go, tableread_follow.go)
}

// connectShared finds the script's peers until ctx ends.
func connectShared(h sharer, ctx context.Context, s *shared) {
	s.network = collab.Join(ctx, s.session, s.key, collab.Trackers, func(n int) {
		h.uiRun(func() {
			s.peers = n
			h.sharingShown()
		})
	})
}

// pauseSharing lets go of the peers while nobody looks (a hidden page),
// keeping the script shared; resumeSharing finds them again, and each side
// gets what the other changed meanwhile (the hello's catch-up).
func pauseSharing(h sharer) {
	if s := h.doc().shared; s != nil && !s.paused {
		s.stop()
		s.paused, s.peers = true, 0
		h.sharingShown()
	}
}

func resumeSharing(h sharer) {
	if s := h.doc().shared; s != nil && s.paused {
		ctx, cancel := context.WithCancel(context.Background())
		s.stop, s.paused = cancel, false
		sayPlace(h, true)
		connectShared(h, ctx, s)
		h.sharingShown()
	}
}

// stopSharing leaves the peers (the script stays as it is); the state
// kept for a reload is kept too, as for a window that is closed or a
// terminal quit.
func stopSharing(h sharer) {
	d := h.doc()
	s := d.shared
	if s == nil {
		return
	}
	s.session.Leave() // off the others' list at once (session_tab.go)
	s.stop()
	s.stateTimer.Stop()
	s.beat.Stop()
	s.sayTimer.Stop()
	d.shared = nil
	showPeers(h) // the others' places go (collab_cursors.go)
	setPageKey("")
	h.sharingStopped(false)
	h.sharingShown()
}

// leaveSharing leaves the peers for good (Leave, Stop sharing, or
// another document): the kept state goes too, and the script stays with
// the others.
func leaveSharing(h sharer) {
	s := h.doc().shared
	if s == nil {
		return
	}
	stopSharing(h)
	_ = os.Remove(keptSharedPath(s.key))
	_ = os.Remove(ownMarkPath(s.key))
	if s.own {
		h.sharingStopped(true) // the browser keeps it as the writer's script again, at once
	}
}

// shareEdit sends the editor's change (its text now) to the peers.
func shareEdit(h sharer, text string) {
	s := h.doc().shared
	if s == nil {
		return
	}
	if s.followOnly { // a viewer edits nothing: the edit is put back
		putBackFollowerEdit(h)
		return
	}
	var ops []collab.Op
	s.session.Do(func(d *collab.Doc) { ops = d.SetText(text) })
	s.session.Local(ops)
	if len(ops) > 0 { // this side's own edit (a peer's makes none here)
		typedWhileFollowing(h)
		sayPlace(h, false) // a line made or joined: the place said now that the Doc has the key (collab_cursors.go)
	}
	keepSharedState(h)
}

// putBackFollowerEdit takes an edit typed by a follow-only viewer back:
// the editor made the shared script's again, outside the undo history.
func putBackFollowerEdit(h sharer) {
	d := h.doc()
	s := d.shared
	h.uiTimerSet().after(0, func() {
		e := h.scriptEditor()
		if d.shared != s || e == nil {
			return
		}
		var text string
		s.session.Do(func(d *collab.Doc) { text = d.Text() })
		if remoteEdits(e, text) == nil {
			return
		}
		h.setStatus(T("Following only: this window does not edit the script"))
	})
}

// remoteEdits makes e's text text, edit by edit, outside its undo
// history (the cursor and selection stay with their text); it returns
// the edits (nil: none).
func remoteEdits(e *editor.ScriptEditor, text string) []collab.Edit {
	edits := collab.Edits(e.Text(), text)
	if len(edits) == 0 {
		return nil
	}
	e.Edit(func(b *buffer.Buffer) {
		for i := len(edits) - 1; i >= 0; i-- { // from the end: the positions before stay
			x := edits[i]
			b.Remote(x.Pos, x.Pos+x.Del, x.Text)
		}
	})
	return edits
}

// keepSharedState keeps the shared script's state when editing pauses:
// a reload (or Join with the same link) starts from it, with nobody else
// there too, and nothing is doubled when the peers come.
func keepSharedState(h sharer) {
	d := h.doc()
	s := d.shared
	if s == nil {
		return
	}
	h.uiTimerSet().debounce(&s.stateTimer, sharedStatePause, func() {
		if d.shared == s {
			keepSharedStateNow(h)
		}
	})
}

// keepSharedStateNow keeps the shared script's state at once (a terminal
// quitting: no pause to wait for).
func keepSharedStateNow(h sharer) {
	s := h.doc().shared
	if s == nil {
		return
	}
	s.stateTimer.Stop()
	h.keepingSharedState() // the room's copy of the source, as the Doc is (collab_source.go)
	b, err := s.session.State()
	if err == nil && inBrowser && len(b) > maxKeptState { // a novel for a source: the script's alone
		b, err = s.session.StateOf(collab.Script)
	}
	if err != nil || inBrowser && len(b) > maxKeptState {
		return
	}
	if os.MkdirAll(keptSharedDir(), 0o755) == nil {
		_ = os.WriteFile(keptSharedPath(s.key), b, 0o644)
	}
}

// applyRemote puts the peers' changes in the editor: edit by edit
// (collab.Edits), outside the undo history, so the cursor and selection
// stay with their text and Undo undoes only this side's own edits.
func applyRemote(h sharer, by string) {
	s := h.doc().shared
	e := h.scriptEditor()
	if s == nil || e == nil {
		return
	}
	var text string
	s.session.Do(func(d *collab.Doc) { text = d.Text() })
	old := e.Text()
	edits := remoteEdits(e, text)
	if edits == nil {
		return
	}
	h.remoteEdited(by, old, edits)
	showPeers(h) // the others' places, in the text as it is now (collab_cursors.go)
}

// shareMeta sends a setting of the script (its language, its format) to
// the peers, if it is shared and has theirs.
func (w *docFile) shareMeta(key, value string) {
	if w.shared != nil && w.shared.synced && !w.shared.followOnly { // a viewer's settings stay its own
		w.shared.session.SetMeta(key, value)
	}
}

// newSharedKey is the key the script is shared with, sharing it first.
func newSharedKey(h sharer) (collab.Key, error) {
	if s := h.doc().shared; s != nil {
		return s.key, nil
	}
	key, err := collab.NewKey()
	if err != nil {
		return key, err
	}
	startSharing(h, key, false, false)
	return key, nil
}

// shareExplained is who can read a shared script, and how it travels.
func shareExplained() string {
	return T("Whoever has this link can read and edit the script with you, in the web version or in Accolade (Collaboration > Join a Shared Script…).\nThe peers connect directly; trackers only help them find each other and see nothing of the script.")
}

// sharingStatus is the status bar's word on sharing ("" when not shared).
func (w *docFile) sharingStatus() string {
	s := w.shared
	if s == nil {
		return ""
	}
	if s.paused {
		return T("Shared · paused while away")
	}
	if s.other {
		who := T("another peer's Accolade")
		if s.otherApp != "" {
			who = T("another peer's Accolade (%s)", s.otherApp)
		}
		if s.otherOlder {
			return T("Shared · %s is older than yours: it needs updating", who)
		}
		return T("Shared · %s is newer than yours: update yours", who)
	}
	// connected, or here through one connected (a chain: session_tab.go)
	switch n := max(s.peers, len(s.session.Here())); n {
	case 0:
		return T("Shared · looking for others")
	case 1:
		return T("Shared · 1 other")
	default:
		return T("Shared · %d others", n)
	}
}

// yourName is the name the others see: the preferences', else the
// login's, else Someone.
func (w *docFile) yourName() string {
	if w.settings != nil {
		if n := strings.TrimSpace(w.settings.GetString("your-name")); n != "" {
			return n
		}
	}
	if n := os.Getenv("USER"); n != "" {
		return n
	}
	return T("Someone")
}

// The others' places (docs/COLLAB.md, presence): each co-writer here is
// shown in the script's editor in their colour (peerColor): the window
// draws a bar in the gutter on their cursor's line and their selection
// tinted (internal/editor peers.go), a terminal marks their cursor and
// selection in the text with their name. Their places come as anchors in
// the script's Doc (collab.Presence.At, From), placed in this side's text
// when their presence comes and after each of the peers' edits; between
// those, this side's own typing moves them with the text (buffer marks).

// selectionSayPause is how long a selection rests before it is said to
// the others (a drag says it once it stops, not every step).
const selectionSayPause = 150 * time.Millisecond

// hereSaid is what this side said of its place last: the line, and the
// selection's ends (equal: none).
type hereSaid struct{ line, from, to int }

// peerColors are the colours the people here are told apart by.
var peerColors = []string{"#e8590c", "#1c7ed6", "#2f9e44", "#ae3ec9", "#f08c00", "#0c8599", "#e03131", "#5f3dc4"}

// peerColor is replica's colour (the same on every side).
func peerColor(replica string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(replica))
	return peerColors[h.Sum32()%uint32(len(peerColors))]
}

// peerRGB is replica's colour as a colour.
func peerRGB(replica string) color.Color {
	if r, g, b, ok := parseHexRGB(peerColor(replica)); ok {
		return color.NRGBA{R: r, G: g, B: b, A: 0xff}
	}
	return color.NRGBA{A: 0xff}
}

// showPeers places the others in the script's editor (the window's
// outline and cards follow: peersShown).
func showPeers(h sharer) {
	e := h.scriptEditor()
	if e == nil {
		return
	}
	s := h.doc().shared
	if s == nil {
		e.SetPeers(nil)
		h.peersShown()
		return
	}
	b := e.Buffer()
	var peers []editor.Peer
	same := false
	here := s.session.Here()
	s.session.Do(func(d *collab.Doc) {
		if same = d.Len() == b.Len(); !same {
			return // the editor not caught up: kept as they are, moved with the text
		}
		for _, p := range here {
			if p.View {
				continue // a viewer follows only: no cursor, no bar (tableread_follow.go)
			}
			q := editor.Peer{Name: p.Name, Color: peerRGB(p.Replica), Cursor: -1}
			if p.At != nil {
				if at, ok := d.Place(*p.At); ok {
					q.Cursor, q.From = at, at
					if p.From != nil {
						if f, ok := d.Place(*p.From); ok {
							q.From = f
						}
					}
				}
			}
			if q.Cursor < 0 { // said as a line only, or its runes not here yet
				q.Cursor = b.LineStart(max(0, min(p.Line, b.LineCount()-1)))
				q.From = q.Cursor
			}
			peers = append(peers, q)
		}
	})
	if !same {
		return
	}
	e.SetPeers(peers)
	h.peersShown()
}

// editorCursorLine is e's cursor's line.
func editorCursorLine(e *editor.ScriptEditor) int {
	if e == nil {
		return 0
	}
	line, _ := e.Buffer().Position(e.CursorOffset())
	return line
}

// sayPlace says this side's place: the line at once when it changed, a
// selection once it rests (always: again, as it is).
func sayPlace(h sharer, always bool) {
	d := h.doc()
	s := d.shared
	e := h.scriptEditor()
	if s == nil || s.paused || e == nil {
		return
	}
	b := e.Buffer()
	caughtUp := false
	s.session.Do(func(d *collab.Doc) { caughtUp = d.Len() == b.Len() })
	if !caughtUp {
		return // the key not in the Doc yet: said once it is (shareEdit)
	}
	cursor := b.Cursor()
	from, to := b.Selection()
	now := hereSaid{line: h.hereLine()} // the window's Table Read's, while it leads (tableread_follow.go)
	if from != to {                     // a cursor alone is said by its line, not at each step along it
		now.from, now.to = from, to
	}
	if !always && s.saidHere && now == s.said {
		return
	}
	if !always && s.saidHere && now.line == s.said.line {
		h.uiTimerSet().debounce(&s.sayTimer, selectionSayPause, func() {
			if d.shared == s {
				sayPlace(h, true)
			}
		})
		return
	}
	s.sayTimer.Stop()
	s.said, s.saidHere = now, true
	anchor := cursor
	if from != to {
		anchor = from + to - cursor // the selection's other end
	}
	if s.followOnly || now.line != editorCursorLine(e) {
		cursor, anchor = -1, -1 // a viewer, or the Table Read leading: its line, no cursor to draw
	}
	s.session.SetHereAt(d.yourName(), now.line, cursor, anchor)
}

// hereBeat says this side is still here every collab.HereEvery, and
// sees who went quiet.
func hereBeat(h sharer, s *shared) {
	d := h.doc()
	s.beat = h.uiTimerSet().after(collab.HereEvery, func() {
		if d.shared != s {
			return
		}
		sayPlace(h, true)
		hereChanged(h)
		hereBeat(h, s)
	})
}

// hereChanged follows who is here: who came and who left said, the one
// followed, their places in the text.
func hereChanged(h sharer) {
	s := h.doc().shared
	if s == nil {
		return
	}
	here := s.session.Here()
	came := cameAndWent(s, here)
	if s.follow != "" {
		var them *collab.Presence
		for _, p := range here {
			if p.Replica == s.follow {
				them = &p
			}
		}
		switch {
		case them == nil:
			h.setStatus(T("%s left: not following any more", s.followName))
			s.follow, came = "", ""
		case them.Line != s.followLine:
			s.followLine = them.Line
			h.followTo(them.Line)
		}
	}
	showPeers(h) // their places in the editor (the window's outline and cards)
	h.hereShown(came)
	// Fallback end-of-session hand-off when the last other peer leaves.
	if len(here) == 0 && len(s.everSeen) > 0 {
		if ho := prepareSessionEndHandOff(h, handOffPeerLeft); ho != nil {
			h.peerSaved(ho)
		}
	}
}

// cameAndWent is what to say of who came and who left since s.seen
// ("" nobody), as plain words: "Ana is here", "Bo left the shared
// script".
func cameAndWent(s *shared, here []collab.Presence) string {
	now := map[string]string{}
	var came []string
	for _, p := range here {
		now[p.Replica] = p.Name
		if s.everSeen == nil {
			s.everSeen = map[string]string{}
		}
		if strings.TrimSpace(p.Name) != "" {
			s.everSeen[p.Replica] = p.Name
		}
		if _, ok := s.seen[p.Replica]; !ok {
			came = append(came, p.Name)
		}
	}
	var went []string
	for r, name := range s.seen {
		if _, ok := now[r]; !ok {
			went = append(went, name)
		}
	}
	s.seen = now
	var out []string
	switch len(came) {
	case 0:
	case 1:
		out = append(out, T("%s is here", came[0]))
	default:
		out = append(out, T("%s are here", strings.Join(came, ", ")))
	}
	if len(went) > 0 {
		slices.Sort(went)
		out = append(out, T("%s left the shared script", strings.Join(went, ", ")))
	}
	return strings.Join(out, " · ")
}

// follow follows replica (again: no longer).
func follow(h sharer, replica string) {
	s := h.doc().shared
	if s == nil {
		return
	}
	if s.follow == replica {
		stopFollowing(h)
		return
	}
	for _, p := range s.session.Here() {
		if p.Replica == replica {
			s.follow, s.followName, s.followLine = replica, p.Name, p.Line
			h.followTo(p.Line)
			h.setStatus(T("Following %s: typing stops it", p.Name))
			h.sharingShown()
			return
		}
	}
	h.setStatus(T("They are not here any more"))
}

// stopFollowing is Stop Following.
func stopFollowing(h sharer) {
	s := h.doc().shared
	if s == nil || s.follow == "" {
		return
	}
	h.setStatus(T("Not following %s any more", s.followName))
	s.follow = ""
	h.sharingShown()
}

// typedWhileFollowing: an edit of this side's own stops following.
func typedWhileFollowing(h sharer) {
	if s := h.doc().shared; s != nil && s.follow != "" {
		h.setStatus(T("You typed: not following %s any more", s.followName))
		s.follow = ""
		h.hereShown("")
	}
}
