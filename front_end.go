// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import "slices"

// Which front end accolade starts (Joop, 2026-12-06: plain `accolade
// film.fountain` over SSH should just work): the window, unless there is
// no display to open it on and accolade was started in a terminal — then
// the terminal's (accolade --tui). --tui and --gui choose; started from a
// pipe, a desktop launcher or a file manager it is always the window.

// frontEnv is what the choice looks at.
type frontEnv struct {
	goos   string
	getenv func(string) string
	// terminal: stdin and stdout are terminals
	terminal bool
	// tui, gui: --tui or --gui given
	tui, gui bool
	// displayWorks tells whether the display named can be reached (a set
	// but refused one, X forwarding off); nil: taken as working
	displayWorks func() bool
}

// chooseTUI reports whether accolade starts in the terminal, and what
// to say: why it did when it was not asked for (for the status line), or
// with the window, why that will not open (one line for stderr); ""
// nothing.
func chooseTUI(e frontEnv) (bool, string) {
	if e.tui {
		return true, ""
	}
	if e.gui {
		return false, ""
	}
	display := e.getenv("DISPLAY") != "" || e.getenv("WAYLAND_DISPLAY") != ""
	usable := true
	switch e.goos {
	case "darwin", "windows": // a display always, but not to an SSH session
		usable = display || e.getenv("SSH_CONNECTION") == "" && e.getenv("SSH_TTY") == ""
	case "js", "android", "ios":
	case "plan9": // no variable names it: /dev/draw is there or it is not
		usable = e.displayWorks == nil || e.displayWorks()
	default:
		usable = display && (e.displayWorks == nil || e.displayWorks())
	}
	switch {
	case usable:
		return false, ""
	case !e.terminal: // a launcher, a pipe: the window, which will not open
		return false, T("accolade: there is no display to open the window on; in a terminal, accolade --tui writes there")
	case !display:
		return true, T("No display to open Accolade's window on: it started in this terminal (accolade --gui opens the window)")
	}
	return true, T("The display could not be opened: Accolade started in this terminal (accolade --gui opens the window)")
}

// withoutFlag is args without any of names, and whether one was there.
func withoutFlag(args []string, names ...string) ([]string, bool) {
	out := make([]string, 0, len(args))
	found := false
	for _, a := range args {
		if slices.Contains(names, a) {
			found = true
			continue
		}
		out = append(out, a)
	}
	return out, found
}
