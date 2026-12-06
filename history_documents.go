// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// Documents beside the script (history.go): a synopsis, a treatment, a
// source, each a graph of versions of its own in the script's history,
// its snapshots Markdown. The window's own text is the main document
// ("" in a version's Document); these are kept with it, never written
// into it.

// docSnapshotExt is a document's snapshots' extension: always Markdown,
// whatever the script is.
const docSnapshotExt = ".md"

// documentNames are what Import as Version offers for a new document
// beside the script, besides those there already.
var documentNames = []string{TL("Synopsis"), TL("Treatment"), TL("Source")}

// docName is how the document id is named ("" none: the id).
func (h *history) docName(id string) string {
	for _, l := range h.Documents {
		if l.ID == id && l.Name != "" {
			return l.Name
		}
	}
	return id
}

// docLanguage is the language the document was read in last (Lexington's
// code, for OCR), "" none known.
func (h *history) docLanguage(id string) string {
	for _, l := range h.Documents {
		if l.ID == id {
			s, _ := l.extra["language"].(string)
			return s
		}
	}
	return ""
}

// documentNamed is the id of the document called name (any case), else
// a new id for it, not taken by another; ok tells whether it is there.
func (h *history) documentNamed(name string) (id string, ok bool) {
	name = strings.TrimSpace(name)
	for _, l := range h.Documents {
		if strings.EqualFold(cmp.Or(l.Name, l.ID), name) || strings.EqualFold(l.ID, name) {
			return l.ID, true
		}
	}
	base := draftSlug(name)
	if base == "draft" {
		base = "document"
	}
	id = base
	for i := 2; slices.ContainsFunc(h.Documents, func(l historyLine) bool { return l.ID == id }) ||
		slices.ContainsFunc(h.Versions, func(d savedDraft) bool { return d.Document == id }); i++ {
		id = base + "-" + strconv.Itoa(i)
	}
	return id, false
}

// ensureDocument declares the document id, named name, with the language
// it was read in (lang, "" leaves it), if it is not yet.
func (h *history) ensureDocument(id, name, lang string) {
	i := slices.IndexFunc(h.Documents, func(l historyLine) bool { return l.ID == id })
	if i < 0 {
		h.Documents = append(h.Documents, historyLine{ID: id, Name: name})
		i = len(h.Documents) - 1
	}
	if h.Documents[i].Name == "" {
		h.Documents[i].Name = name
	}
	if lang != "" {
		if h.Documents[i].extra == nil {
			h.Documents[i].extra = map[string]any{}
		}
		h.Documents[i].extra["language"] = lang
	}
}

// documentIDs are the documents beside the script, as declared, then
// those only their versions name.
func (h *history) documentIDs() []string {
	var ids []string
	for _, l := range h.Documents {
		ids = append(ids, l.ID)
	}
	for _, d := range h.Versions {
		if d.Document != "" && !slices.Contains(ids, d.Document) {
			ids = append(ids, d.Document)
		}
	}
	return ids
}

// latestOf is the document's newest version, as kept: what it is now (ok
// false: it has none).
func (h *history) latestOf(doc string) (savedDraft, bool) {
	for i := len(h.Versions) - 1; i >= 0; i-- {
		if h.Versions[i].Document == doc {
			return h.Versions[i], true
		}
	}
	return savedDraft{}, false
}

// addToDocument puts d, a version of a document beside the script, last
// in the history: based on what its Parents say (nil: the document's
// newest), on its line (mine if none), from me unless said. The head
// stays: the script's text is not this.
func (h *history) addToDocument(d savedDraft) savedDraft {
	if d.Parents == nil {
		if p, ok := h.latestOf(d.Document); ok {
			d.Parents = []string{p.ID}
		}
	}
	d.Line = cmp.Or(d.Line, mainLine)
	d.From = cmp.Or(d.From, meOrigin)
	d.Received = d.Received || d.From != meOrigin // someone else's: received
	h.ensureLine(d.Line)
	h.ensureDocument(d.Document, "", "")
	h.Versions = append(h.Versions, d)
	return d
}
