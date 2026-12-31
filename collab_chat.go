// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Chat while editing together: a third shared map ("chat", beside the
// breakdown and the schedule), a key per message — replica:seq — its
// value the sender's name, the time and the text. The entries' Lamport
// clocks order them the same on every peer; the wall time is shown
// only. Catch-up, relaying through chains and kept-state persistence
// come from the map itself, and an older peer stores and relays the
// map it does not know, so this needs no protocol bump.
//
// History lives in the kept state only, never in a bundle or export:
// chat is session talk, and sending a bundle to a producer must not
// leak it. Only people with the link can read it; it is kept on each
// participant's device. Deleting your own message tombstones it; a
// peer who already has it keeps their copy until the tombstone
// reaches them. Follow-only viewers can chat — they still cannot edit.

// chatMap is the shared map's name.
const chatMap = "chat"

// maxChatText is the longest message, in bytes: well under a batch.
const maxChatText = 2048

// chatShown is how many messages a list shows at once, newest last;
// older ones stay in the kept state.
const chatShown = 200

// chatEntry is a message as kept in the map.
type chatEntry struct {
	Name string `json:"name"`
	Time int64  `json:"time"` // unix seconds, display only
	Text string `json:"text"`
}

// chatMessage is a message as shown.
type chatMessage struct {
	key  string
	name string
	when time.Time
	text string
	own  bool // this side's: it can be deleted here
}

// chatMessages are the shared chat's messages, oldest first.
func chatMessages(h sharer) []chatMessage {
	s := h.doc().shared
	if s == nil {
		return nil
	}
	var out []chatMessage
	for _, e := range s.session.MapEntries(chatMap) {
		var m chatEntry
		if json.Unmarshal([]byte(e.Value), &m) != nil || m.Text == "" {
			continue
		}
		out = append(out, chatMessage{key: e.Key, name: m.Name,
			when: time.Unix(m.Time, 0), text: m.Text,
			own: strings.HasPrefix(e.Key, s.replica+":")})
	}
	return out
}

// sendChat sends text to the chat; "" sends nothing.
func sendChat(h sharer, text string) error {
	d := h.doc()
	s := d.shared
	if s == nil {
		return errors.New(T("Not editing together: share the script first (Collaboration > Edit Together…)"))
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if len(text) > maxChatText {
		return errors.New(T("That message is too long to send (at most %d bytes)", maxChatText))
	}
	if s.chatSeq == 0 { // taken up from a kept state: past what is there
		for _, m := range chatMessages(h) {
			if n, ok := strings.CutPrefix(m.key, s.replica+":"); ok {
				if seq, err := strconv.Atoi(n); err == nil {
					s.chatSeq = max(s.chatSeq, seq)
				}
			}
		}
	}
	s.chatSeq++
	key := fmt.Sprintf("%s:%d", s.replica, s.chatSeq)
	v, _ := json.Marshal(chatEntry{Name: d.yourName(), Time: time.Now().Unix(), Text: text})
	s.session.MapSet(chatMap, map[string]string{key: string(v)}, nil)
	if s.chatSeen == nil {
		s.chatSeen = map[string]bool{}
	}
	s.chatSeen[key] = true
	keepSharedState(h)
	h.chatChanged()
	return nil
}

// deleteChat takes this side's own message away (a tombstone).
func deleteChat(h sharer, key string) {
	s := h.doc().shared
	if s == nil || !strings.HasPrefix(key, s.replica+":") {
		return
	}
	s.session.MapSet(chatMap, nil, []string{key})
	keepSharedState(h)
	h.chatChanged()
}

// chatArrived notes a peer's chat change: what is new counts unread
// until the chat is looked at (chatLooked).
func chatArrived(h sharer) {
	s := h.doc().shared
	if s == nil {
		return
	}
	if s.chatSeen == nil {
		s.chatSeen = map[string]bool{}
	}
	for _, m := range chatMessages(h) {
		if !s.chatSeen[m.key] {
			s.chatSeen[m.key] = true
			if !m.own {
				s.chatUnread++
			}
		}
	}
	h.chatChanged()
}

// chatLooked: the chat is in sight; nothing is unread.
func chatLooked(h sharer) {
	if s := h.doc().shared; s != nil {
		s.chatUnread = 0
	}
}

// chatBaseline marks what is already there as seen (sharing starts:
// a kept history is not unread).
func chatBaseline(h sharer) {
	s := h.doc().shared
	if s == nil {
		return
	}
	s.chatSeen = map[string]bool{}
	for _, m := range chatMessages(h) {
		s.chatSeen[m.key] = true
	}
	s.chatUnread = 0
}

// setYourName sets the name the others see, in the canonical setting
// (Preferences > General: Your name) and to the peers at once: the
// chat pane's name field and Preferences write the same setting.
func setYourName(h sharer, name string) {
	d := h.doc()
	if d.settings != nil {
		d.settings.SetString("your-name", strings.TrimSpace(name))
		_ = d.settings.Save()
	}
	syncYourName(h)
	h.chatChanged()
}

// syncYourName tells the peers the name as the setting now has it
// (changed in Preferences, or in the chat pane).
func syncYourName(h sharer) {
	d := h.doc()
	if s := d.shared; s != nil {
		s.session.SetMeta(nameKey(s.replica), d.yourName())
		sayPlace(h, true)
	}
}

// chatLine is a message on one line: who, when, what.
func chatLine(m chatMessage) string {
	return T("%s · %s: %s", m.name, m.when.Format("15:04"), m.text)
}

// The window's Chat pane (dock.go): who is here, the messages, a line
// to write in. Enter sends.

type chatPanel struct {
	w     *MainWindow
	here  *bidiLabel
	none  *bidiLabel
	list  *widget.List
	entry *widget.Entry
	name  *widget.Entry // your name, the Preferences setting (setYourName)
	msgs  []chatMessage
	box   fyne.CanvasObject
}

func newChatPanel(w *MainWindow) *chatPanel {
	p := &chatPanel{w: w}
	p.here = wrappedLabel("")
	p.here.Importance = widget.LowImportance
	p.none = wrappedLabel(T("No messages yet. Only people with the link can read this chat; it is kept on each participant's device, never in the script or its bundle."))
	p.none.Importance = widget.LowImportance
	p.list = widget.NewList(
		func() int { return len(p.msgs) },
		func() fyne.CanvasObject {
			head := widget.NewLabel("")
			head.TextStyle = fyne.TextStyle{Bold: true}
			head.SizeName = theme.SizeNameCaptionText
			body := wrappedLabel("")
			return container.NewVBox(head, body)
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			m := p.msgs[id]
			box := o.(*fyne.Container)
			box.Objects[0].(*widget.Label).SetText(T("%s · %s", m.name, m.when.Format("15:04")))
			box.Objects[1].(*bidiLabel).SetText(m.text)
		},
	)
	p.list.OnSelected = func(id widget.ListItemID) {
		p.list.UnselectAll()
		if id < len(p.msgs) && p.msgs[id].own {
			deleteChat(w, p.msgs[id].key) // tapping your own message takes it away
			w.setStatus(T("Message deleted"))
		}
	}
	p.name = widget.NewEntry()
	p.name.SetPlaceHolder(T("Your name"))
	p.name.OnSubmitted = func(string) { p.syncName() }
	p.entry = widget.NewEntry()
	p.entry.SetPlaceHolder(T("Message…"))
	p.entry.OnSubmitted = func(text string) {
		p.syncName() // edited name, clicked straight here: it counts, and signs this message
		if err := sendChat(w, text); err != nil {
			w.setStatus(err.Error())
			return
		}
		p.entry.SetText("")
	}
	send := widget.NewButton(T("Send"), func() { p.entry.OnSubmitted(p.entry.Text) })
	privacy := wrappedLabel(T("Only people with the link; kept on each device, not in the script. Tap your own message to delete it."))
	privacy.Importance = widget.LowImportance
	privacy.SizeName = theme.SizeNameCaptionText
	bottom := container.NewVBox(privacy, border(nil, nil, nil, send, p.entry))
	nameRow := border(nil, nil, widget.NewLabel(T("Your name:")), nil, p.name)
	top := container.NewVBox(p.here, nameRow, widget.NewSeparator())
	p.box = border(top, bottom, nil, nil, container.NewStack(p.list, p.none))
	p.refresh()
	return p
}

// syncName saves the name field into the canonical setting
// (Preferences > General > Your name). Enter in the field and
// sending a message both sync: clicking straight to Message…
// used to lose the edited name on the next refresh.
func (p *chatPanel) syncName() {
	if p.name.Text == p.w.yourName() {
		return
	}
	setYourName(p.w, p.name.Text)
	p.w.setStatus(T("You are %s to the others", p.w.yourName()))
}

// refresh brings the pane up to date; in sight, nothing is unread.
func (p *chatPanel) refresh() {
	w := p.w
	if w.fyneWindow == nil || w.fyneWindow.Canvas().Focused() != fyne.Focusable(p.name) {
		p.name.SetText(w.yourName()) // as Preferences has it (setYourName)
	}
	if w.shared == nil {
		p.here.SetText(T("Not editing together yet: share the script (Collaboration > Edit Together…) to chat with your co-writers."))
		p.msgs = nil
	} else {
		var names []string
		for _, q := range w.hereNow() {
			names = append(names, q.Name)
		}
		if len(names) == 0 {
			p.here.SetText(T("Only you so far"))
		} else {
			p.here.SetText(T("Here: %s", strings.Join(names, ", ")))
		}
		p.msgs = chatMessages(w)
		if len(p.msgs) > chatShown {
			p.msgs = p.msgs[len(p.msgs)-chatShown:]
		}
	}
	if len(p.msgs) == 0 {
		p.none.Show()
		p.list.Hide()
	} else {
		p.none.Hide()
		p.list.Show()
	}
	p.list.Refresh()
	if len(p.msgs) > 0 {
		p.list.ScrollToBottom()
	}
	if w.paneInSight("chat") {
		chatLooked(w)
	}
}

func (w *MainWindow) chatPane() *chatPanel {
	if w.chat == nil {
		w.chat = newChatPanel(w)
	}
	return w.chat
}

// chatRibbonLabel is the Chat button's label, badged with the
// unread count while the pane is away: "Chat (3)".
func (w *MainWindow) chatRibbonLabel() string {
	if s := w.shared; s != nil && s.chatUnread > 0 && !w.paneInSight("chat") {
		return T("Chat (%d)", s.chatUnread)
	}
	return T("Chat")
}

// chatChanged: the chat changed (a peer's message, or this side's).
// Coalesced through a short debounce: a catch-up burst on
// returning to a hidden tab rebuilt the ribbon and the pane
// per message, freezing the page; the one refresh that runs
// reads the latest state.
func (w *MainWindow) chatChanged() {
	w.debounce(&w.chatTimer, 80*time.Millisecond, func() {
		w.ribbonRefresh() // the Chat button's unread badge
		if w.chat != nil && w.paneShown("chat") {
			w.chat.refresh()
			return
		}
		if s := w.shared; s != nil && s.chatUnread > 0 {
			w.setStatus(TN(s.chatUnread, "%d new chat message (Collaboration > Chat)", "%d new chat messages (Collaboration > Chat)"))
		}
	})
}

// The terminal's chat: :chat lists the messages (a page at a time,
// newest last) — beside the script in the side pane on a wide
// terminal (:side chat, tui_side.go), full screen on a narrow one —
// and :chat <text> sends. Enter on your own message in the list
// deletes it. Sharing or joining opens the pane (tui_collab.go).

func (t *tuiSession) chatArg(arg string) error {
	if arg = strings.TrimSpace(arg); arg != "" {
		if err := sendChat(t, arg); err != nil {
			return err
		}
		t.setStatus(T("Message sent"))
		return nil
	}
	return t.showChatList()
}

// chatSideShown is the chat in sight in the side pane.
func (t *tuiSession) chatSideShown() bool {
	sd := t.sideShown()
	return sd != nil && sd.kind.id == "chat"
}

// showChatSide is the side pane's chat: the list, or why there is
// none yet (the pane can be opened before sharing).
func (t *tuiSession) showChatSide() {
	if t.shared == nil {
		l := &tuiList{title: T("Chat"), keys: T("Enter on your own message deletes it · :chat <text> sends")}
		l.rows = tuiWrapRows(T("Not editing together: share the script first (Collaboration > Edit Together…)"), t.listCols())
		t.showList(l)
		return
	}
	_ = t.showChatList()
}

func (t *tuiSession) showChatList() error {
	if t.shared == nil {
		return errors.New(T("Not editing together: share the script first (Collaboration > Edit Together…)"))
	}
	if !t.sideBuilding || t.sideFits { // made for a pane out of sight: still unread
		chatLooked(t)
	}
	msgs := chatMessages(t)
	if len(msgs) > chatShown {
		msgs = msgs[len(msgs)-chatShown:]
	}
	l := &tuiList{title: T("Chat"), keys: T("Enter on your own message deletes it · :chat <text> sends")}
	if len(msgs) == 0 {
		l.rows = tuiWrapRows(T("No messages yet. Only people with the link can read this chat; it is kept on each participant's device, never in the script or its bundle."), t.listCols())
	}
	for _, m := range msgs {
		m := m
		rows := tuiWrapRows(chatLine(m), t.listCols()) // wrapped to the pane, or the screen
		if m.own {
			for i := range rows {
				rows[i].act = func() {
					at := -1
					if t.chatSideShown() {
						at = t.side.list().at // the pane keeps its row and the keyboard
					}
					deleteChat(t, m.key)
					t.setStatus(T("Message deleted"))
					_ = t.showChatList()
					if at >= 0 && t.side != nil && t.side.base != nil {
						t.side.base.at = min(at, len(t.side.base.rows)-1)
					}
				}
			}
		}
		l.rows = append(l.rows, rows...)
	}
	l.at = len(l.rows) - 1
	t.showList(l)
	return nil
}

// chatChanged: a peer's message came; the pane in sight shows it at
// once (nothing unread), else say so unless the list is open.
func (t *tuiSession) chatChanged() {
	if t.chatSideShown() {
		t.buildSide()
		chatLooked(t)
		return
	}
	if t.list != nil && t.list.title == T("Chat") {
		_ = t.showChatList()
		return
	}
	if s := t.shared; s != nil && s.chatUnread > 0 {
		t.setStatus(TN(s.chatUnread, "%d new chat message (:chat)", "%d new chat messages (:chat)"))
	}
}
