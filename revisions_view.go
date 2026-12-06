// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"github.com/LaPingvino/lexington/lex"
)

// Production > Issue Draft… (revisions.go has the marks).

// showIssueDraft asks for the issue's date and issues the script as the
// next set.
func (w *MainWindow) showIssueDraft() {
	if w.markdown || w.textEditor == nil {
		return
	}
	w.afterBundleWrites(func() { askIssueIn(w) })
}

// nextSetAfter is the set after s.
func (c *revisionChain) nextSetAfter(s lex.RevisionSet) lex.RevisionSet {
	q := c.seq()
	n := q.Index(s.Name)
	if n < 0 {
		n = q.Index(lex.RevisionColor(s.Name))
	}
	taken := c.taken()
	for taken[lex.RevisionKey(q.Name(n+1))] { // a withdrawn issue's colour stays its
		n++
	}
	return lex.RevisionSet{Name: q.Name(n + 1)}
}
