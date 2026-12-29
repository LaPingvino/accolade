// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"unicode/utf8"
)

// Adaptation context for ghost text (llm_ghost.go), opt-in in the AI
// settings (llmConfig.Adaptation, off by default): when the writer
// is adapting, the model is told what this part of the script
// adapts, so its continuation follows the source's intention
// instead of inventing past it. What is prepared is bounded and
// named in the settings where it is turned on:
//
//   - a screenplay: the source passage(s) linked to the part the
//     cursor is in (the source pane's own correspondence,
//     sourceState.litAt — the part's links, else the part around
//     it's), at most adaptPassageRunes of their plain text;
//   - the adaptation notes and character list the document keeps
//     (the Adaptation block's character and place mappings, the
//     Characters block's voice notes), at most adaptNotesRunes;
//   - a Markdown document (drafting or novelizing): its character
//     list's voice notes, the same bound. A Markdown document is a
//     source itself, so it has no linked passage of its own.
//
// Nothing is prepared while typing: the ghost asks for it when a
// request actually goes out (llmGhost.request), after the pause.

const (
	adaptPassageRunes = 1800
	adaptNotesRunes   = 700
)

// llmAdaptationPrep is the adaptation context as sent: the linked
// source passage(s) and the notes, each bounded, "" when there is
// neither. The heading line is what the ghost's ask looks for to
// tell the model to follow the source.
func llmAdaptationPrep(passages []passage, spans []srcSpan, notes string) string {
	var b strings.Builder
	var texts []string
	seen := map[int]bool{}
	for _, sp := range spans {
		for i := sp.First; i <= sp.Last && i < len(passages); i++ {
			if i < 0 || seen[i] {
				continue
			}
			seen[i] = true
			if t := strings.TrimSpace(passages[i].Plain); t != "" {
				texts = append(texts, t)
			}
		}
	}
	if len(texts) > 0 {
		b.WriteString("\n\nAdaptation context — the source passage this part adapts. " +
			"Follow its intention, people and order of events; do not copy it word for word:\n")
		b.WriteString(boundRunes(strings.Join(texts, "\n\n"), adaptPassageRunes))
	}
	if notes = strings.TrimSpace(notes); notes != "" {
		b.WriteString("\n\nAdaptation notes (character and place mappings, voice notes):\n")
		b.WriteString(boundRunes(notes, adaptNotesRunes))
	}
	return b.String()
}

// boundRunes cuts s to at most n runes, at a word where it can,
// saying so when it cut.
func boundRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	r = r[:n]
	if i := lastSpace(r); i > n/2 {
		r = r[:i]
	}
	return strings.TrimSpace(string(r)) + " …"
}

// llmAdaptNotes is a document's adaptation and character notes as
// kept in it, for the prep: the Adaptation block (a screenplay's)
// and the Characters block (either kind's), whichever are there.
func llmAdaptNotes(text string, markdown bool) string {
	var parts []string
	if !markdown {
		if inside, ok := adaptationBlock(text); ok && strings.TrimSpace(inside) != "" {
			parts = append(parts, strings.TrimSpace(inside))
		}
	}
	if inside, ok := charBlock(markdown).inside(text); ok && strings.TrimSpace(inside) != "" {
		parts = append(parts, strings.TrimSpace(inside))
	}
	return strings.Join(parts, "\n")
}

// llmAdaptPrep is the window's adaptation context for the cursor:
// the linked passage of the part it is in, and the notes. Without a
// source read yet there is no passage — the pane reads it when it is
// shown, and ghost text does not go reading files while writing.
func (w *MainWindow) llmAdaptPrep(text string, cursor int) string {
	notes := llmAdaptNotes(text, w.markdown)
	if w.markdown || w.source == nil {
		return llmAdaptationPrep(nil, nil, notes)
	}
	line := strings.Count(string([]rune(text)[:min(max(cursor, 0), utf8.RuneCountInString(text))]), "\n")
	lit, ok := w.source.litAt(text, w.sceneStarts(), line)
	if !ok {
		return llmAdaptationPrep(nil, nil, notes)
	}
	spans := lit.strong
	if len(spans) == 0 {
		spans = lit.soft
	}
	return llmAdaptationPrep(w.source.passages, spans, notes)
}

// llmAdaptPrep is the terminal's, as the window's: its source state
// as read (the source list reads it), its notes.
func (t *tuiSession) llmAdaptPrep(text string, cursor int) string {
	notes := llmAdaptNotes(text, t.markdown)
	if t.markdown {
		return llmAdaptationPrep(nil, nil, notes)
	}
	line := strings.Count(string([]rune(text)[:min(max(cursor, 0), utf8.RuneCountInString(text))]), "\n")
	lit, ok := t.src.litAt(text, t.sceneStarts(), line)
	if !ok {
		return llmAdaptationPrep(nil, nil, notes)
	}
	spans := lit.strong
	if len(spans) == 0 {
		spans = lit.soft
	}
	return llmAdaptationPrep(t.src.passages, spans, notes)
}
