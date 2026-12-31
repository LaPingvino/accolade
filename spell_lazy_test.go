// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// lazyCache is a cache set up by hand over lines, no background
// scan: the tests drive the chunks themselves.
func lazyCache(lines []string, d *spellDict) *spellScanCache {
	c := &spellScanCache{
		ready: true, lines: lines, dict: d,
		personal: map[string]bool{}, exempt: map[string]bool{},
		states: spellLineStates(lines, spellChunkLines, false),
	}
	c.lineStarts = make([]int, len(lines))
	off := 0
	for i, l := range lines {
		c.lineStarts[i] = off
		off += len([]rune(l)) + 1
	}
	n := (len(lines) + spellChunkLines - 1) / spellChunkLines
	c.chunks = make([][]spellIssue, n)
	c.scanned = make([]bool, n)
	return c
}

func scannedChunks(c *spellScanCache) int {
	n := 0
	for _, s := range c.scanned {
		if s {
			n++
		}
	}
	return n
}

// The viewport scans its chunk only; the list's first page scans
// until it fills and no further; add/ignore/replace patch in
// place without rescanning (Joop's :spell hangs).
func TestSpellLazyChunks(t *testing.T) {
	d := parseSpellDict("en", "5\nthe\nkeeper\nwatches\nsea\nand\n")
	var lines []string
	for i := 0; i < 6000; i++ {
		lines = append(lines, "The keeper wathces the sea and wathces.")
	}
	c := lazyCache(lines, d)

	start := time.Now()
	c.spellScanRange(3000, 3040) // a viewport deep in the document
	if got := scannedChunks(c); got != 1 {
		t.Fatalf("viewport scanned %d chunks, want 1", got)
	}
	issues, _ := c.spellKnownIn(3000, 3040)
	if len(issues) != 82 {
		t.Fatalf("viewport issues = %d, want 82", len(issues))
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("viewport scan took %v", took)
	}

	start = time.Now()
	page, more := c.spellPage(0, 8)
	if len(page) != spellPageSize || !more {
		t.Fatalf("first page = %d issues, more=%v", len(page), more)
	}
	if got := scannedChunks(c); got > 3 {
		t.Fatalf("first page scanned %d chunks total, want ≤3 (viewport + page)", got)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("first page took %v", took)
	}

	// add/ignore: issues of the word go, nothing rescans
	before := scannedChunks(c)
	c.spellRemoveWord("wathces")
	if scannedChunks(c) != before {
		t.Fatal("removeWord rescanned")
	}
	if got := c.spellKnown(); len(got) != 0 {
		t.Fatalf("after removeWord known = %d, want 0", len(got))
	}

	// suggestion taken: issue goes, later same-line issue shifts,
	// identity follows, nothing rescans
	c2 := lazyCache([]string{"The keeper wathces the wathces sea."}, d)
	c2.spellScanRange(0, 0)
	known := c2.spellKnown()
	if len(known) != 2 {
		t.Fatalf("known = %+v", known)
	}
	c2.spellPatchReplace(known[0], "watches", 99, 40)
	known = c2.spellKnown()
	if len(known) != 1 || known[0].Word != "wathces" {
		t.Fatalf("after patch known = %+v", known)
	}
	line := []rune(c2.lines[0])
	if got := string(line[known[0].Start:known[0].End]); got != "wathces" {
		t.Errorf("shifted issue covers %q", got)
	}
	if c2.rev != 99 {
		t.Errorf("rev = %d, want 99 (no re-setup on next draw)", c2.rev)
	}
}

// Background scan completes a large document incrementally and
// the full result matches the old whole-document scan.
func TestSpellBackgroundCompletes(t *testing.T) {
	d := parseSpellDict("en", "5\nthe\nkeeper\nwatches\nsea\nand\n")
	var b strings.Builder
	for i := 0; i < 3000; i++ {
		fmt.Fprintf(&b, "The keeper wathces the sea %d.\n", i)
	}
	text := b.String()
	c := lazyCache(strings.Split(text, "\n"), d)
	c.gen = 1
	c.spellStartBackground(1)
	if !c.spellWaitComplete(30 * time.Second) {
		t.Fatal("background scan did not complete")
	}
	want := spellScan(text, d, map[string]bool{}, map[string]bool{}, false)
	if got := c.spellKnown(); len(got) != len(want) {
		t.Fatalf("background found %d, whole scan %d", len(got), len(want))
	}
}

// Suggestions are cached per word: the second ask is the same
// slice, computed once.
func TestSpellSuggestCached(t *testing.T) {
	d := parseSpellDict("en", "3\nwatches\nwatch\nwater\n")
	c := lazyCache([]string{"wathces"}, d)
	first := c.spellSuggest("wathces", 3)
	second := c.spellSuggest("wathces", 3)
	if len(first) == 0 || &first[0] != &second[0] {
		t.Fatalf("suggest not cached: %v / %v", first, second)
	}
}

// Pressing a/i while background chunks still scan must not race
// the exempt map (fatal concurrent map read/write before the
// clone-on-write fix), nor ignored/lineStarts/suggest.
func TestSpellConcurrentRemoveScan(t *testing.T) {
	d := parseSpellDict("en", "8\nthe\nkeeper\nwatches\nwatch\nwater\nwether\nweather\nsea\n")
	var lines []string
	for i := 0; i < 6000; i++ {
		lines = append(lines, "The keeper wathces the sea.")
	}
	c := lazyCache(lines, d)
	c.gen = 1
	c.spellStartBackground(1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			c.spellRemoveWord("wathces")
			c.spellIgnoreWord("keeper")
			c.spellKnown()
			_, starts := c.spellKnownIn(0, 500)
			if len(starts) > 0 {
				starts[0] = -1 // caller-owned copy: must not corrupt cache
			}
			c.spellSuggest("wathces", 3)
			c.spellSuggest("wathces", 5)
		}
	}()
	<-done
	if !c.spellWaitComplete(30 * time.Second) {
		t.Fatal("background scan did not complete")
	}
	if got := c.spellKnown(); len(got) != 0 {
		t.Fatalf("removed word still known: %d issues", len(got))
	}
	if c.lineStarts[0] == -1 {
		t.Fatal("spellKnownIn exposed the cache's lineStarts slice")
	}
}

// The list's 3 suggestions must not truncate the context
// menu's 5 from the cache.
func TestSpellSuggestCacheLimit(t *testing.T) {
	d := parseSpellDict("en", "8\nwatches\nwathce\nwathcess\nwathced\nwathcer\nwathcesx\nathces\nwtches\n")
	c := lazyCache([]string{"wathces"}, d)
	three := c.spellSuggest("wathces", 3)
	five := c.spellSuggest("wathces", 5)
	if len(three) != 3 || len(five) != 5 {
		t.Fatalf("suggest 3=%v 5=%v", three, five)
	}
}

// A clean scanned stretch with more below is an empty page
// with more=true (the header must not print 1-0; UI/TUI handle
// len==0 && more).
func TestSpellPageCleanStretch(t *testing.T) {
	d := parseSpellDict("en", "3\nthe\nkeeper\nsea\n")
	var lines []string
	for i := 0; i < 2000; i++ {
		lines = append(lines, "The keeper sea.")
	}
	lines = append(lines, "The keeper wathces.")
	c := lazyCache(lines, d)
	page, more := c.spellPage(0, 8)
	if len(page) != 0 || !more {
		t.Fatalf("clean stretch page=%d more=%v, want 0/true", len(page), more)
	}
}

// The viewport scans synchronously inside spellEnsure, before
// any background goroutine: a one-chunk document is complete
// on return with no scan running (the 0.43.2 race storm —
// background redraws racing editor construction), and the
// background notify is gated off in tests.
func TestSpellEnsureViewportSyncAndNotifyGate(t *testing.T) {
	if spellDictForDocument("en") == nil {
		t.Skip("no en dictionary installed here; CI has hunspell")
	}
	var b strings.Builder
	for i := 0; i < 10; i++ {
		b.WriteString("The keeper wathces the sea.\n")
	}
	notified := 0
	c := &spellScanCache{}
	if !c.spellEnsure(b.String(), 1, false, "en", func() { notified++ }, 0, 9) {
		t.Fatal("spellEnsure with a dictionary returned false")
	}
	if !c.spellComplete() {
		t.Error("one-chunk document not complete on return")
	}
	c.mu.Lock()
	scanning := c.scanning
	c.mu.Unlock()
	if scanning {
		t.Error("background scan spawned for a complete document")
	}
	if len(c.spellKnown()) == 0 {
		t.Error("viewport issues not found synchronously")
	}
	// notify gate: background chunks finish without calling it
	d := parseSpellDict("en", "5\nthe\nkeeper\nwatches\nsea\nand\n")
	var lines []string
	for i := 0; i < 600; i++ {
		lines = append(lines, "The keeper wathces the sea.")
	}
	c2 := lazyCache(lines, d)
	c2.gen = 1
	c2.notify = func() { notified++ }
	c2.spellStartBackground(1)
	if !c2.spellWaitComplete(30 * time.Second) {
		t.Fatal("background scan did not complete")
	}
	if notified != 0 {
		t.Errorf("background notify called %d times with the gate off", notified)
	}
}
