// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

// The script's file renamed in the terminal (File > Rename…, Undo
// Rename), through the window's relocation (relocate.go).

// tuiRenameRuns are the file's rename commands as the terminal gives
// them (applyTUIMarks).
func tuiRenameRuns() map[string]func(t *tuiSession, arg string) error {
	return map[string]func(t *tuiSession, arg string) error{}
}
