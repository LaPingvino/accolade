// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build js && wasm

package main

// The browser has no terminal and no sockets of its own (tui_js.go,
// phone_transfer_js.go): these keep the terminal's commands the same.

func (t *tuiSession) receiveFromPhone() error { return nil }

func (t *tuiSession) sendToPhone() error { return nil }
