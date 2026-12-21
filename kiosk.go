// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

// Kiosk mode (accolade --kiosk): Accolade as the only program on a writing
// machine, started by a kiosk session (sway or cage) instead of a desktop.
// What a desktop would otherwise give, it gives itself: getting scripts in
// and out through a phone (phone_transfer.go), and in time the network and
// shutting down.

// kioskMode is set by --kiosk (main.go).
var kioskMode bool

// kioskOnly: a command for kiosk mode, on the desktop (the browser has no
// network of its own to offer).
func kioskOnly(e cmdEnv) bool { return e.kiosk && !e.browser }
