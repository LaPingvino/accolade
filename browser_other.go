// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

// inBrowser: the web version (browser_js.go); not this one.
const inBrowser = false

var (
	openLabel = TL("Open…")
	saveLabel = TL("Save")
)

func pageHidden() bool                { return false }
func browserTurn()                    {}
func pickFile([]string, func(string)) {}
func offerDownload(string)            {}
func keepDraft(kept)                  {}
func draft() (kept, bool)             { return kept{}, false }

func pageLink() string               { return "" }
func pageBase() string               { return "" }
func setPageKey(string)              {}
func onPageKey(func(string))         {}
func watchdog(*Application)          {}
func keyArrived()                    {}
func browserFullscreen(bool, func()) {}
func onPresence(func(), func())      {}
