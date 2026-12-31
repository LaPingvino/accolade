// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
)

// A grouped spelling fix converts the authored text and the prose
// metadata that belongs with it (Title, Logline, Notes), but never
// attribution/contact identifiers, source links, or the tail blocks
// (Source, Adaptation, Characters, Notes): those name or quote
// something outside the script's own words.
func TestSpellGroupFixBoundsScreenplay(t *testing.T) {
	script := `Title: Dalias Rides
    and Dalias waits
Logline: Dalias returns home.
Notes: Dalias draft
Author: Dalias Writer
Credit: Dalias presents
Source: the Dalias story
Copyright: Dalias
Draft date: Dalias
Picture: Dalias.png
Contact:
    Dalias Writer
    dalias@example.com

INT. RANCH - DAY

Dalias rides. [[from: dalias.txt#:~:text=Dalias rides]]

/* Adaptation
cut: "Dalias rides"
*/

/* Source
Dalias rides in the story.
*/

/* Characters
DALIAS: the misreading
*/

/* Notes
Dalias in a note.
*/
`
	w, _ := scriptWindow(t, script)
	w.spellReplaceAll("Dalias", "dallas")
	got := w.textEditor.Text()
	for _, want := range []string{
		"Title: Dallas Rides",
		"    and Dallas waits",
		"Logline: Dallas returns home.",
		"Notes: Dallas draft",
		"Author: Dalias Writer",
		"Credit: Dalias presents",
		"Source: the Dalias story",
		"Copyright: Dalias",
		"Draft date: Dalias",
		"Picture: Dalias.png",
		"    Dalias Writer",
		"    dalias@example.com",
		"Dallas rides. [[from: dalias.txt#:~:text=Dalias rides]]",
		`cut: "Dalias rides"`,
		"Dalias rides in the story.",
		"DALIAS: the misreading",
		"Dalias in a note.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if !strings.Contains(w.statusText(), "in 5 places") {
		t.Errorf("status %q, want 5 places (title x2, logline, notes, body)", w.statusText())
	}
	w.undo()
	if w.textEditor.Text() != script {
		t.Errorf("Undo did not put it back:\n%s", w.textEditor.Text())
	}
}

// Markdown: prose front matter (title, subtitle, description,
// summary) converts with the body; identifiers (lang, author, slug,
// tags) and the notes tail do not.
func TestSpellGroupFixBoundsMarkdown(t *testing.T) {
	doc := `---
title: Dalias Rides
subtitle: Dalias returns
description: >
  Dalias comes home.
summary: Dalias again.
author: Dalias Writer
lang: dalias
slug: dalias-rides
tags: [dalias]
date: Dalias
---

Dalias rides home.

<!-- Notes
Dalias in a note.
-->
`
	w := mdWindow(t, doc, 0, 0)
	w.spellReplaceAll("Dalias", "dallas")
	got := w.textEditor.Text()
	for _, want := range []string{
		"title: Dallas Rides",
		"subtitle: Dallas returns",
		"  Dallas comes home.",
		"summary: Dallas again.",
		"author: Dalias Writer",
		"lang: dalias",
		"slug: dalias-rides",
		"tags: [dalias]",
		"date: Dalias",
		"Dallas rides home.",
		"Dalias in a note.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if !strings.Contains(w.statusText(), "in 5 places") {
		t.Errorf("status %q, want 5 places (4 front matter, body)", w.statusText())
	}
	w.undo()
	if w.textEditor.Text() != doc {
		t.Errorf("Undo did not put it back:\n%s", w.textEditor.Text())
	}
}
