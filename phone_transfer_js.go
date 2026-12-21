// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build js && wasm

package main

// The browser has no sockets of its own: no Quick Share there
// (phone_transfer.go). The commands are kiosk mode's and never shown in
// the browser (kioskOnly); these keep the registry the same.

func (w *MainWindow) ReceiveFromPhone() {}

func (w *MainWindow) SendToPhone() {}
