// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package collab

import (
	"fmt"
	"testing"
	"time"
)

// A big group joining at once (Joop's stress test): 32 peers in a
// partial mesh (each linked to the next three, as trackers and chains
// leave them), every one flooding the chat map and saying where they
// are, then a late joiner catching up through a single link. All end
// with the same messages in the same order, everyone is seen, and the
// traffic stays bounded — no quadratic blow-up beyond the mesh itself.
func TestManyPeersStress(t *testing.T) {
	const peers, each = 32, 25
	key, _ := NewKey()
	start := time.Now()
	var sent, bytes int
	link := func(x, y *Session, xn, yn string) {
		ready := false
		var queued []func()
		via := func(to *Session, from string) func([]byte) error {
			return func(b []byte) error {
				sent++
				bytes += len(b)
				if !ready {
					queued = append(queued, func() { _ = to.Receive(from, b) })
					return nil
				}
				return to.Receive(from, b)
			}
		}
		x.AddPeer(yn, via(y, xn))
		y.AddPeer(xn, via(x, yn))
		ready = true
		for _, f := range queued {
			f()
		}
	}
	name := func(i int) string { return fmt.Sprintf("p%02d", i) }
	ss := make([]*Session, peers)
	for i := range ss {
		doc := New(name(i))
		if i == 0 {
			doc.SetText("INT. BARN - DAY\n\nAnna waits.\n")
		}
		ss[i] = NewSession(key, doc)
	}
	for i := range ss {
		for d := 1; d <= 3; d++ {
			link(ss[i], ss[(i+d)%peers], name(i), name((i+d)%peers))
		}
	}
	// presence: everyone says where they are
	for i, s := range ss {
		s.SetHereAt(name(i), i, -1, -1)
	}
	// chat flood: everyone, interleaved
	for n := 0; n < each; n++ {
		for i, s := range ss {
			s.MapSet("chat", map[string]string{
				fmt.Sprintf("%s:%d", name(i), n+1): fmt.Sprintf(`{"name":%q,"time":1,"text":"message %d from %s"}`, name(i), n, name(i)),
			}, nil)
		}
	}
	want := peers * each
	first := ss[0].MapEntries("chat")
	if len(first) != want {
		t.Fatalf("peer 0 has %d messages, want %d", len(first), want)
	}
	for i, s := range ss {
		got := s.MapEntries("chat")
		if len(got) != want {
			t.Fatalf("peer %d has %d messages, want %d", i, len(got), want)
		}
		for j := range got {
			if got[j].Key != first[j].Key {
				t.Fatalf("peer %d order differs at %d: %s vs %s", i, j, got[j].Key, first[j].Key)
			}
		}
		if here := len(s.Here()); here != peers-1 {
			t.Errorf("peer %d sees %d here, want %d", i, here, peers-1)
		}
	}
	// a late joiner through one link catches up: script, chat, presence
	late := NewSession(key, New("late"))
	link(ss[0], late, name(0), "late")
	if got := len(late.MapEntries("chat")); got != want {
		t.Errorf("late joiner has %d messages, want %d", got, want)
	}
	var text string
	late.Do(func(d *Doc) { text = d.Text() })
	if text != "INT. BARN - DAY\n\nAnna waits.\n" {
		t.Errorf("late joiner script %q", text)
	}
	// bounds: deliveries and bytes grow with the mesh, not its square
	// times the flood again; generous for slow CI and -race
	// gossip forwards each new entry to every neighbour but the
	// sender: deliveries ~ messages × peers × degree (6 here), linear
	// in the group, not quadratic in it
	if sent > want*peers*6 {
		t.Errorf("%d deliveries for %d messages among %d peers: flood amplification", sent, want, peers)
	}
	if bytes > 64<<20 {
		t.Errorf("%d bytes on the wire", bytes)
	}
	if d := time.Since(start); d > 60*time.Second {
		t.Errorf("took %v", d)
	}
	t.Logf("%d peers, %d messages: %d deliveries, %d bytes, %v", peers, want, sent, bytes, time.Since(start))
	// kept state of the whole group chat stays a sane size
	st, err := ss[0].State()
	if err != nil || len(st) > 4<<20 {
		t.Errorf("kept state %d bytes, %v", len(st), err)
	}
}
