// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
)

// File > Open Recent: the scripts opened or saved last, newest first.

const maxRecent = 10

// rememberRecent puts path at the top of the recent files.
func (w *MainWindow) rememberRecent(path string) {
	if !w.keepRecent(path) {
		return
	}
	if w.app != nil { // every window's menu shows the new list
		for _, win := range w.app.windows {
			win.refreshMenu()
		}
	}
}

// recentMenu is File > Open Recent: the recent files that still exist.
func (w *MainWindow) recentMenu() *fyne.MenuItem {
	item := fyne.NewMenuItem(T("Open Recent"), nil)
	var items []*fyne.MenuItem
	for _, p := range w.recentFiles() {
		path := p
		label := filepath.Base(p)
		if n := len(items); n < 9 {
			label = fmt.Sprintf("%d  %s", n+1, label)
		}
		items = append(items, fyne.NewMenuItem(label, func() { w.openPath(path) }))
	}
	if len(items) == 0 {
		none := fyne.NewMenuItem(T("No recent scripts"), nil)
		none.Disabled = true
		items = append(items, none)
	} else {
		items = append(items, fyne.NewMenuItemSeparator(), fyne.NewMenuItem(T("Clear List"), func() {
			w.clearRecent()
			for _, win := range w.app.windows {
				win.refreshMenu()
			}
		}))
	}
	item.ChildMenu = fyne.NewMenu("", items...)
	return item
}

// keepRecent puts path first in the recent files (Open Recent's, in a
// window or a terminal); false if there is nothing to keep it in.
func (w *docFile) keepRecent(path string) bool {
	if w.settings == nil || path == "" {
		return false
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	list := []string{path}
	for _, p := range w.settings.GetStringSlice("recent-files") {
		if p != path && len(list) < maxRecent {
			list = append(list, p)
		}
	}
	w.settings.SetStringSlice("recent-files", list)
	w.settings.Save()
	return true
}

// recentFiles are the recent files that still exist, newest first.
func (w *docFile) recentFiles() []string {
	if w.settings == nil {
		return nil
	}
	var out []string
	for _, p := range w.settings.GetStringSlice("recent-files") {
		if _, err := os.Stat(p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

// clearRecent empties the recent files (Open Recent's Clear List).
func (w *docFile) clearRecent() {
	if w.settings != nil {
		w.settings.SetStringSlice("recent-files", nil)
		_ = w.settings.Save()
	}
}
