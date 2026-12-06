// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import "errors"

// renameTo is the terminal's File > Rename (tui_rename.go, on its way):
// until then the window's.
func (t *tuiSession) renameTo(name string) error {
	return errors.New(tuiWayOut(cmd("file.rename"), t.cmdEnv(), t.currentFile))
}
