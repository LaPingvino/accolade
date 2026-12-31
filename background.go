// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"

	"github.com/LaPingvino/accolade/internal/tooltip"
	"github.com/LaPingvino/inquire/pace"
)

// Timers and background work, for a window.
//
// A timer's function runs on the UI goroutine (fyne.Do), and never after
// the timer is stopped or its window closed: a window's timers stop with
// it (an auto-save due in a closed window wrote into a window no longer
// there, and in the tests into the next test's).
//
// Background work runs in a goroutine and hands its result to the UI
// goroutine; long loops in it call pace.Yield so that the web version's
// page is not frozen meanwhile (Lexington's pace).

// uiTurn is the UI goroutine's turn. The real drivers run what fyne.Do is
// given one at a time on the UI goroutine; the test driver runs it on the
// calling goroutine, so a timer's function and a background result's ran
// side by side there (the source list measured while it was refreshed).
// They take turns: on the UI goroutine the lock is never contended.
var uiTurn sync.Mutex

// uiDo is fyne.Do for work coming back from another goroutine: f runs on
// the UI goroutine, in its turn (uiTurn).
//
// Every hand-over from another goroutine to the UI goes through here:
// inBackground's result, a timer's function (after), a long press's
// (longPressAfter), a tip's (tooltip.Run), the network's and the browser's
// callbacks. Never call it from UI code: under the test driver f runs on
// the caller's goroutine, and the turn is not taken twice. The tests'
// at-once modes (backgroundAtOnce, debounceAtOnce, a test's own fire of a
// long press) run the UI's part themselves, on the test's goroutine in its
// turn, never through uiDo — that is what lets a test hold the turn
// (holdUI) and still run background work inline. TestNoPlainFyneDo keeps
// fyne.Do itself here.
func uiDo(f func()) {
	fyne.Do(func() {
		uiTurn.Lock()
		defer uiTurn.Unlock()
		f()
	})
}

func init() { tooltip.Run = uiDo } // a tip's delayed showing (internal/tooltip)

// uiTimer is a timer of a window's.
type uiTimer struct {
	t       *time.Timer
	stopped atomic.Bool
	owner   *uiTimers
}

// Stop stops the timer; its function does not run after.
func (t *uiTimer) Stop() {
	if t == nil {
		return
	}
	t.stopped.Store(true)
	t.t.Stop()
	t.owner.drop(t)
}

func (ts *uiTimers) drop(t *uiTimer) {
	ts.mu.Lock()
	delete(ts.set, t)
	ts.mu.Unlock()
}

// uiTimers are a window's timers, or a terminal session's.
type uiTimers struct {
	mu     sync.Mutex
	set    map[*uiTimer]bool
	closed bool
	// run runs a due timer's function in the front end's turn: nil is
	// the window's (uiDo); a terminal's queues it for its loop
	run func(func())
}

// runInTurn runs f in the front end's turn: the timers' run, or
// uiDo when there is none (the window's, and a headless terminal
// session's before its loop is set — calling a nil run panicked).
func (ts *uiTimers) runInTurn(f func()) {
	run := ts.run
	if run == nil {
		run = uiDo
	}
	run(f)
}

// after runs f on the UI goroutine after d, unless the timer is stopped
// first (or the window closed).
func (w *MainWindow) after(d time.Duration, f func()) *uiTimer { return w.timers.after(d, f) }

// after runs f in the front end's turn after d, unless the timer is
// stopped first (or the timers stopped for good).
func (ts *uiTimers) after(d time.Duration, f func()) *uiTimer {
	t := &uiTimer{owner: ts}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if ts.closed {
		t.stopped.Store(true)
		t.t = time.NewTimer(time.Hour)
		t.t.Stop()
		return t
	}
	if ts.set == nil {
		ts.set = map[*uiTimer]bool{}
	}
	ts.set[t] = true
	t.t = time.AfterFunc(d, func() {
		if t.stopped.Load() {
			return
		}
		ts.runInTurn(func() {
			if t.stopped.Load() {
				return
			}
			ts.drop(t)
			f()
		})
	})
	return t
}

// stopTimers stops the window's timers, for good: it is closed.
func (w *MainWindow) stopTimers() { w.timers.stop() }

// stop stops the timers, for good.
func (ts *uiTimers) stop() {
	ts.mu.Lock()
	ts.closed = true
	set := ts.set
	ts.set = nil
	ts.mu.Unlock()
	for t := range set {
		t.stopped.Store(true)
		t.t.Stop()
	}
}

// debounceAtOnce makes debounce run its function at once, as it was
// before there was a debounce: the tests' (a timer's function runs on
// the timer's goroutine under the test driver, beside the test's).
var debounceAtOnce = false

// debounceHeld, while a test types a burst (heldDebounce in the tests),
// keeps each slot's last function instead of running it at once; the
// burst's end runs them, once each, shortest pause first, as the pause
// after real typing does.
var debounceHeld *heldDebounces

type heldDebounces struct {
	order []**uiTimer // the slots as first seen
	pause map[**uiTimer]time.Duration
	f     map[**uiTimer]func()
}

// debounce runs f after d without another call for the same slot: the
// last of a burst (typing, a drag) runs, once.
func (w *MainWindow) debounce(slot **uiTimer, d time.Duration, f func()) {
	w.timers.debounce(slot, d, f)
}

// debounce runs f after d without another call for the same slot.
func (ts *uiTimers) debounce(slot **uiTimer, d time.Duration, f func()) {
	(*slot).Stop()
	*slot = nil
	if debounceAtOnce {
		if h := debounceHeld; h != nil {
			if _, ok := h.f[slot]; !ok {
				h.order = append(h.order, slot)
			}
			h.pause[slot], h.f[slot] = d, f
			return
		}
		f()
		return
	}
	var t *uiTimer
	t = ts.after(d, func() {
		if *slot == t {
			*slot = nil
		}
		f()
	})
	*slot = t
}

// cancel stops what is pending in the slot.
func cancel(slot **uiTimer) {
	(*slot).Stop()
	*slot = nil
	if h := debounceHeld; h != nil {
		delete(h.f, slot)
	}
}

// backgroundAtOnce makes inBackground work on the calling goroutine, the
// result given at once: the tests' (see debounceAtOnce).
var backgroundAtOnce = false

// inBackground runs work in a goroutine, then done on the UI goroutine
// with its result. Work that loops long calls pace.Yield.
func inBackground[T any](work func() T, done func(T)) {
	if backgroundAtOnce {
		done(work())
		return
	}
	go func() {
		r := work()
		pace.Yield()
		uiDo(func() { done(r) })
	}()
}

// workYield gives the page back during long background work:
// pace.Yield visible, one unclamped event-loop turn hidden —
// a hidden tab clamps time.Sleep to a second, then a minute,
// so sleep-paced work crawls there and its queued UI work
// floods in on return, freezing the page it comes back to
// (Joop: web frequently freezes after coming back).
func workYield() {
	if pageHidden() {
		browserTurn()
		return
	}
	pace.Yield()
}

// coalescedCall collapses a burst of requests into the one
// already queued: background chunks each asking for a redraw
// queued a full relayout apiece, and the queue drained on
// return to a hidden tab as a freeze. The queued call reads
// current state when it runs, so dropping the rest loses
// nothing.
type coalescedCall struct{ pending atomic.Bool }

// do queues f through run (uiDo) unless one is already queued;
// it reports whether this call queued.
func (c *coalescedCall) do(run func(func()), f func()) bool {
	if !c.pending.CompareAndSwap(false, true) {
		return false
	}
	run(func() {
		c.pending.Store(false)
		f()
	})
	return true
}
