// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// runExIn runs an ex command in a session (the window's or a
// terminal's): a line command on what its main editor holds (ex.go),
// else the session's or the registry's (runExCommand). visual are the
// lines vim's visual mode gave ('<,'>), -1 for none.
func runExIn(s session, cmd string, visual [2]int) {
	if strings.TrimSpace(cmd) == "" {
		return
	}
	st := s.exLineState()
	if h := st.history; len(h) == 0 || h[len(h)-1] != cmd {
		st.history = append(h, cmd)
	}
	e := s.writeEditor()
	text := e.Text()
	lines := strings.Split(text, "\n")
	cur, _ := e.Buffer().Position(e.CursorOffset())
	res, err := st.run(cmd, lines, cur, visual)
	var other *exNotCommand
	if errors.As(err, &other) && other.structural {
		if err := s.exMoveUnits(other.rest, other.from, other.to, other.given); err != nil {
			s.setStatus(err.Error())
		}
		return
	}
	if errors.As(err, &other) {
		err = s.runExCommand(other.name, strings.TrimSpace(other.rest))
		if err != nil {
			s.setStatus(err.Error())
		}
		return
	}
	if err != nil {
		s.setStatus(err.Error())
		return
	}
	if res.undo {
		s.undo()
		return
	}
	if nw := strings.Join(res.lines, "\n"); nw != text {
		replaceTextIn(e, text, nw) // one undo step, only what changed
	}
	e.Navigate(func(b *buffer.Buffer) { b.SetCursor(b.LineStart(min(res.line, b.LineCount()-1)), false) })
	if v := s.mainVim(); res.yank != "" && v != nil {
		v.reg, v.regLine, v.regBlock = res.yank, true, false
	}
	if res.msg != "" {
		s.setStatus(res.msg)
	}
	if res.write {
		old := s.filePath()
		if res.file != "" { // typed: ~ the home, relative to the file's folder (pathOf, as :e and :export)
			s.setFilePath(s.doc().pathOf(res.file))
		}
		if err := s.SaveFile(); err != nil {
			if res.file != "" { // not saved there: the file stays the one it was
				s.doc().currentFile = old
			}
			s.setStatus(err.Error())
			return
		}
		if h, ok := s.(sharer); ok {
			saySaved(h)
		}
		s.setStatus(T("Written: %s", filepath.Base(s.filePath())))
	}
	if res.quit {
		s.quitDoc(res.keep)
	}
}
