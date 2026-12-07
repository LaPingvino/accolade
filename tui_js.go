// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build js && wasm

package main

// The browser has no terminal: accolade --tui is the desktop's.

func tuiArgs([]string) (string, bool) { return "", false }

func runTUI(string, startJoin, string) int { return 1 }

func startsInTerminal(tui, _ bool) (bool, string) { return tui, "" }
