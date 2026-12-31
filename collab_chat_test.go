// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

// Chat together: a's message reaches b (unread until looked at), b's
// answer reaches a, both in the same order; deleting your own takes it
// away on both sides; too long is refused plainly.
func TestChatTogether(t *testing.T) {
	a, b, _ := sharedPair(t, "INT. BARN - DAY\n\nAnna waits.\n")
	connect(t, a, b)
	b.hidePane("chat") // it opened by itself on joining; put it away
	if err := sendChat(a, "the lamp scene first?"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "b has a's message", func() bool { return len(chatMessages(b)) == 1 })
	if b.shared.chatUnread != 1 {
		t.Errorf("b unread %d, want 1", b.shared.chatUnread)
	}
	b.showPane("chat", false)
	if b.shared.chatUnread != 0 {
		t.Errorf("b unread after looking %d, want 0", b.shared.chatUnread)
	}
	if err := sendChat(b, "yes, then the loft"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "a has both", func() bool { return len(chatMessages(a)) == 2 })
	for _, w := range []*MainWindow{a, b} {
		msgs := chatMessages(w)
		if msgs[0].text != "the lamp scene first?" || msgs[1].text != "yes, then the loft" {
			t.Errorf("order: %q, %q", msgs[0].text, msgs[1].text)
		}
	}
	// delete your own: gone on both sides; the other's stays
	deleteChat(a, chatMessages(a)[0].key)
	waitFor(t, "b without a's message", func() bool { return len(chatMessages(b)) == 1 })
	if got := chatMessages(b)[0].text; got != "yes, then the loft" {
		t.Errorf("left: %q", got)
	}
	// not your own: nothing happens
	deleteChat(a, chatMessages(a)[0].key)
	if len(chatMessages(a)) != 1 {
		t.Error("deleted the other's message")
	}
	if err := sendChat(a, strings.Repeat("x", maxChatText+1)); err == nil {
		t.Error("oversized message sent")
	}
	// the pane shows it
	b.chatPane().refresh()
	if len(b.chat.msgs) != 1 {
		t.Errorf("pane messages %d", len(b.chat.msgs))
	}
}

// Chat apart, then together: messages sent while not connected catch
// up on connecting, in one order on both sides; the kept state holds
// the history (a rejoin sees it, not as unread).
func TestChatCatchUpAndKept(t *testing.T) {
	a, b, key := sharedPair(t, "INT. BARN - DAY\n\nAnna waits.\n")
	if err := sendChat(a, "while you were away"); err != nil {
		t.Fatal(err)
	}
	if err := sendChat(b, "me too"); err != nil {
		t.Fatal(err)
	}
	connect(t, a, b)
	for _, w := range []*MainWindow{a, b} {
		waitFor(t, "both messages", func() bool { return len(chatMessages(w)) == 2 })
	}
	am, bm := chatMessages(a), chatMessages(b)
	if am[0].key != bm[0].key || am[1].key != bm[1].key {
		t.Errorf("orders differ: %v vs %v", am, bm)
	}
	keepSharedStateNow(b)
	b.stopSharing()
	b.startSharing(key, true)
	if len(chatMessages(b)) != 2 {
		t.Errorf("kept history %d messages", len(chatMessages(b)))
	}
	if b.shared.chatUnread != 0 {
		t.Errorf("kept history unread %d", b.shared.chatUnread)
	}
	// sending again does not reuse a key
	if err := sendChat(b, "back again"); err != nil {
		t.Fatal(err)
	}
	if len(chatMessages(b)) != 3 {
		t.Errorf("after rejoin send: %d", len(chatMessages(b)))
	}
}

// Not shared: sending and listing say so plainly.
func TestChatNotShared(t *testing.T) {
	_, app := newDialogTestWindow(t)
	holdUI(t)
	w := app.newWindow()
	if err := sendChat(w, "hello"); err == nil {
		t.Error("sent while not shared")
	}
	w.chatPane().refresh()
	if !strings.Contains(w.chat.here.Text, "Not editing together") {
		t.Errorf("pane says %q", w.chat.here.Text)
	}
}

// Sharing or joining opens the chat pane; the name in the pane is the
// Preferences setting, and changing it reaches the peers.
func TestChatPaneAutoOpenAndName(t *testing.T) {
	a, b, _ := sharedPair(t, "INT. BARN - DAY\n\nAnna waits.\n")
	for _, w := range []*MainWindow{a, b} {
		if !w.paneInSight("chat") {
			t.Error("chat pane not open on sharing/joining")
		}
	}
	connect(t, a, b)
	setYourName(a, "Ann")
	if got := a.settings.GetString("your-name"); got != "Ann" {
		t.Errorf("setting %q", got)
	}
	a.chatPane().refresh()
	if a.chat.name.Text != "Ann" {
		t.Errorf("pane name %q", a.chat.name.Text)
	}
	waitFor(t, "b sees Ann here", func() bool {
		for _, p := range b.hereNow() {
			if p.Name == "Ann" {
				return true
			}
		}
		return false
	})
	if err := sendChat(a, "hi"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "b has Ann's message", func() bool {
		msgs := chatMessages(b)
		return len(msgs) == 1 && msgs[0].name == "Ann"
	})
	// editing the name and clicking straight to Message…
	// (no Enter in the name field) keeps the new name, and
	// it signs the message (Agy, 642b955)
	a.chat.name.SetText("Annie")
	a.chat.entry.SetText("hello again")
	a.chat.entry.OnSubmitted("hello again")
	if got := a.settings.GetString("your-name"); got != "Annie" {
		t.Errorf("setting after send %q, want Annie", got)
	}
	a.chatPane().refresh()
	if a.chat.name.Text != "Annie" {
		t.Errorf("pane name after refresh %q, want Annie", a.chat.name.Text)
	}
	waitFor(t, "b has Annie's message", func() bool {
		msgs := chatMessages(b)
		return len(msgs) == 2 && msgs[1].name == "Annie"
	})
}

// Clicking away from chat must not strand it (Joop): Chat is on
// the Collaboration menu and ribbon, in View's Panes, and its
// button badges the unread count while the pane is away.
func TestChatDiscoverableAndBadged(t *testing.T) {
	homes := homesOf("view.chat")
	for _, want := range []string{"Collaboration > Chat", "View > Chat"} {
		found := false
		for _, h := range homes {
			if h == want {
				found = true
			}
		}
		if !found {
			t.Errorf("homesOf(view.chat) = %v, want %q among them", homes, want)
		}
	}
	ribbonTabs := map[string]bool{}
	for _, tab := range commands().ribbon {
		for _, g := range tab.groups {
			for _, h := range append(append([]home{}, g.homes...), g.more...) {
				if h.id == "view.chat" {
					ribbonTabs[tab.title] = true
				}
			}
		}
	}
	for _, want := range []string{"Collaboration", "View", "Session"} {
		if !ribbonTabs[want] {
			t.Errorf("view.chat not on the %s ribbon tab (tabs: %v)", want, ribbonTabs)
		}
	}
	a, b, _ := sharedPair(t, "INT. BARN - DAY\n\nAnna waits.\n")
	connect(t, a, b)
	a.togglePane("chat") // clicked away
	if a.paneInSight("chat") {
		t.Fatal("chat still in sight after toggling away")
	}
	if err := sendChat(b, "over here"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "a's Chat button badges one unread", func() bool {
		return a.chatRibbonLabel() == "Chat (1)"
	})
	a.togglePane("chat") // the way back
	if !a.paneInSight("chat") {
		t.Fatal("chat did not come back")
	}
	waitFor(t, "badge clears in sight", func() bool {
		return a.chatRibbonLabel() == "Chat"
	})
}
