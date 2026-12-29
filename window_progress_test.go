// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/LaPingvino/inquire/pace"
)

// After a slow page (OCR in the browser) the reader sleeps long
// enough for the queued progress update to draw; after a fast page
// it does not, and off the browser it never sleeps.
func TestProgressPacer(t *testing.T) {
	was := pace.On.Load()
	pace.On.Store(true)
	defer pace.On.Store(was)

	clock := time.Unix(0, 0)
	var slept []time.Duration
	p := &progressPacer{
		last:  clock,
		now:   func() time.Time { return clock },
		sleep: func(d time.Duration) { slept = append(slept, d); clock = clock.Add(d) },
	}
	clock = clock.Add(2 * time.Second) // a page OCR read
	p.yield()
	if len(slept) != 1 || slept[0] != 50*time.Millisecond {
		t.Errorf("after a slow page slept %v, want [50ms]", slept)
	}
	clock = clock.Add(10 * time.Millisecond) // a text-layer page
	p.yield()
	if len(slept) != 1 {
		t.Errorf("after a fast page slept %v, want no more sleep", slept)
	}
	clock = clock.Add(2 * time.Second)
	pace.On.Store(false)
	p.yield()
	if len(slept) != 1 {
		t.Errorf("off the browser slept %v, want no more sleep", slept)
	}

	// In a background tab timers are clamped, so even after a slow
	// page the reader must not sleep: it takes one unclamped
	// event-loop turn and keeps reading at speed.
	pace.On.Store(true)
	turns := 0
	p.hidden = func() bool { return true }
	p.turn = func() { turns++ }
	clock = clock.Add(2 * time.Second)
	p.yield()
	if turns != 1 || len(slept) != 1 {
		t.Errorf("hidden tab: %d turns, slept %v, want 1 turn and no sleep", turns, slept)
	}
}

// The pages left out are told as the first few and a count of the
// rest, not as a hundred lines.
func TestSkippedSummary(t *testing.T) {
	if got := skippedSummary([]string{"page 1: x", "page 2: y"}); got != "page 1: x\npage 2: y" {
		t.Errorf("few skipped: %q", got)
	}
	var many []string
	for i := 1; i <= 112; i++ {
		many = append(many, fmt.Sprintf("page %d: x", i))
	}
	got := skippedSummary(many)
	if lines := strings.Count(got, "\n") + 1; lines != 6 {
		t.Errorf("many skipped: %d lines, want 6:\n%s", lines, got)
	}
	if !strings.Contains(got, "page 5: x") || !strings.Contains(got, "107") {
		t.Errorf("many skipped:\n%s", got)
	}
}
