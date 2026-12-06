// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// Versions (docs/help/versions.md; the production map's §5): the drafts
// store (drafts.go) is a graph of versions. Each version is a snapshot
// that is never changed once kept (its text and source files), with what
// is known of it: its name, its kind (saved, sent out, received,
// withdrawn, or a source lock), who it came from and went to, its date,
// the colour it went out as, the versions it is based on (its parents)
// and the line it is on. One line can be the official one: its sent-out
// versions are the revision sets (revisions.go).
//
// The relations live in assets/drafts/history.toml, beside the
// snapshots, wherever the drafts live (a bundle, a plain script's kept
// copy, Name.production/). It is meant to be read and edited by hand:
// editing it changes only what is compared with what, never a text.
// history.toml is checked whenever it is read: a parent that is not
// there, a cycle, a snapshot missing, two versions with one id or an
// official line that is not clear stop it with an error naming the
// version and the line of the file, and nothing writes over it until it
// is right again.
//
// A store from before (drafts.json alone) is read as a history in
// memory (migrateDrafts) and written as history.toml the first time the
// store is written to. drafts.json is written again with every write,
// made from the history (projection), for an older Accolade.
//
// Documents beside the script (a synopsis, a treatment, a source read
// from a PDF) are versions in the same history, each with the document
// it belongs to (document = "synopsis") beside its kind, their snapshots
// Markdown, their names in [documents]. A document's versions are a
// graph of their own: based on its own versions only, never the head
// (the script's text is not theirs), never a revision set; its newest
// is what it is now (latestOf). Lines stay who a version came from, for
// the script and its documents alike. The script's versions alone are
// what the revisions, the margin, Continue from Here and drafts.json
// see (mainVersions, ordered).

const (
	historyName = draftsDir + "history.toml"
	// meOrigin is the person writing, as a version's from: the versions
	// kept in this window
	meOrigin = "me"
	// mainLine is the line the versions kept here go on, unless another
	// is chosen
	mainLine = "me"
)

// The kinds of version as history.toml names them.
const (
	tomlSaved     = "saved"
	tomlSent      = "sent"
	tomlReceived  = "received"
	tomlWithdrawn = "withdrawn"
	tomlSource    = "source"
)

// historyLine is a line of versions: one origin's (mine, a producer's,
// the production office's).
type historyLine struct {
	ID    string
	Name  string
	extra map[string]any
}

// history is history.toml: the versions, oldest first as kept, and the
// relations between them.
type history struct {
	// Official is the official line's id ("" none yet, or the one line
	// that has sent-out versions: officialLine)
	Official string
	// Head is the version the script's text now comes from: the next
	// version kept is based on it
	Head  string
	Lines []historyLine
	// Documents are the documents beside the script, by id, with
	// their names ([documents.synopsis] name = "Synopsis")
	Documents []historyLine
	Versions  []savedDraft
	// extra are the keys Accolade does not know, written back as read
	extra map[string]any
	// migrated: read from drafts.json, history.toml not written yet
	migrated bool
}

// historyError is history.toml that cannot be used, with where.
type historyError struct {
	line int // in the file, from 1 (0: not known)
	msg  string
}

func (e *historyError) Error() string {
	if e.line > 0 {
		return T("history.toml, line %d: %s", e.line, e.msg)
	}
	return "history.toml: " + e.msg
}

// readHistory reads the store's history: history.toml, else drafts.json
// as it would be (migrated), else an empty one. With a reader that can
// read the snapshots, a missing one is an error.
func readHistory(r extrasReader) (*history, error) {
	data, err := r.readExtra(historyName)
	switch {
	case err == nil:
		h, err := parseHistory(data)
		if err != nil {
			return nil, err
		}
		if err := h.check(data, r); err != nil {
			return nil, err
		}
		return h, nil
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	data, err = r.readExtra(draftsIndexName)
	if errors.Is(err, fs.ErrNotExist) {
		return &history{}, nil
	}
	if err != nil {
		return nil, err
	}
	var idx draftsIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf(T("the drafts' index cannot be read: %v"), err)
	}
	imported, from := importedDraftOf(r)
	return migrateDrafts(idx.Drafts, imported, from), nil
}

// importedDraftOf is the version an FDX's revisions were kept on
// (revisions.json), and the file they came from.
func importedDraftOf(r extrasReader) (id, from string) {
	data, err := r.readExtra(revisionsName)
	if err != nil {
		return "", ""
	}
	var imp importedRevisions
	if json.Unmarshal(data, &imp) != nil || imp.Imported == nil {
		return "", ""
	}
	return imp.Imported.Draft, imp.Imported.From
}

// migrateDrafts is the history of a store from before history.toml
// (the production map's §5.7): every draft and issue on one line, mine,
// each based on the one kept before it (a merge on the draft it was
// compared against too); the issues are sent out and the line official;
// an FDX's imported issue (importedID) is received from its file.
// Nothing is lost: every field drafts.json had is kept.
func migrateDrafts(ds []savedDraft, importedID, importedFrom string) *history {
	h := &history{migrated: true}
	prev := ""
	for _, d := range ds {
		d.Line = mainLine
		d.From = meOrigin
		if d.ID == importedID && importedID != "" {
			d.Received = true
			d.From = cmp.Or(importedFrom, T("an imported file"))
		}
		d.Parents = nil
		if prev != "" {
			d.Parents = append(d.Parents, prev)
		}
		if d.Base != "" && d.Base != prev {
			d.Parents = append(d.Parents, d.Base)
		}
		if d.Kind == kindIssue {
			h.Official = mainLine
		}
		h.Versions = append(h.Versions, d)
		prev = d.ID
	}
	if len(ds) > 0 {
		h.Lines = []historyLine{{ID: mainLine}}
		h.Head = prev
	}
	return h
}

// The file's own reading and writing.

// parseHistory reads history.toml (without checking it against the
// snapshots: check).
func parseHistory(data []byte) (*history, error) {
	var raw map[string]any
	if _, err := toml.Decode(string(data), &raw); err != nil {
		var pe toml.ParseError
		if errors.As(err, &pe) {
			return nil, &historyError{line: pe.Position.Line, msg: pe.Message}
		}
		return nil, &historyError{msg: err.Error()}
	}
	h := &history{}
	at := func(id string) int { return lineOfID(data, id) }
	for k, v := range raw {
		switch k {
		case "version":
		case "official":
			h.Official, _ = v.(string)
		case "head":
			h.Head, _ = v.(string)
		case "lines":
			m, ok := v.(map[string]any)
			if !ok {
				return nil, &historyError{msg: T("[lines] is a table of lines")}
			}
			h.Lines = namedTables(m)
		case "documents":
			m, ok := v.(map[string]any)
			if !ok {
				return nil, &historyError{msg: T("[documents] is a table of documents")}
			}
			h.Documents = namedTables(m)
		case "versions", "checkpoint": // [[checkpoint]]: the production map's first name for them
			list, ok := v.([]map[string]any)
			if !ok {
				return nil, &historyError{msg: T("[[versions]] is a list of versions")}
			}
			for _, t := range list {
				d, err := historyVersionOf(t)
				if err != nil {
					return nil, &historyError{line: at(d.ID), msg: err.Error()}
				}
				h.Versions = append(h.Versions, d)
			}
		default:
			if h.extra == nil {
				h.extra = map[string]any{}
			}
			h.extra[k] = v
		}
	}
	return h, nil
}

// namedTables are [lines]' or [documents]' tables, by id: each one's
// name, its other keys kept as read.
func namedTables(m map[string]any) []historyLine {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var out []historyLine
	for _, id := range ids {
		l := historyLine{ID: id}
		if t, ok := m[id].(map[string]any); ok {
			for k, v := range t {
				if k == "name" {
					l.Name, _ = v.(string)
					continue
				}
				if l.extra == nil {
					l.extra = map[string]any{}
				}
				l.extra[k] = v
			}
		}
		out = append(out, l)
	}
	return out
}

// historyVersionOf is a [[versions]] table as a version.
func historyVersionOf(t map[string]any) (savedDraft, error) {
	var d savedDraft
	str := func(k string) string {
		switch v := t[k].(type) {
		case string:
			return v
		case time.Time: // a date written bare: 2026-11-20
			return v.Format("2006-01-02")
		}
		return ""
	}
	d.ID = str("id")
	if d.ID == "" {
		return d, errors.New(T("a version without an id"))
	}
	d.Name, d.Line, d.From, d.To = str("name"), str("line"), str("from"), str("to")
	d.Colour, d.Issued, d.Withdrawn = str("colour"), str("sent"), str("withdrawn")
	d.Text, d.Source, d.Marks = str("snapshot"), str("source"), str("marks")
	d.MergedFrom, d.Base = str("merged_from"), str("base")
	d.Document = str("document")
	switch v := t["date"].(type) {
	case time.Time:
		d.Date = v.UTC()
	case string:
		tm, err := time.Parse(time.RFC3339, v)
		if err != nil {
			if tm, err = time.ParseInLocation("2006-01-02", v, time.Local); err != nil {
				return d, fmt.Errorf(T("version “%s”: the date %q is written as 2026-11-20"), d.ID, v)
			}
		}
		d.Date = tm.UTC()
	}
	if ps, ok := t["parents"].([]any); ok {
		for _, p := range ps {
			if s, ok := p.(string); ok {
				d.Parents = append(d.Parents, s)
			}
		}
	} else if s, ok := t["parents"].(string); ok && s != "" {
		d.Parents = []string{s}
	}
	if d.Text == "" {
		return d, fmt.Errorf(T("version “%s” has no snapshot"), d.ID)
	}
	kind := str("kind")
	switch kind {
	case tomlSaved, "":
		d.Kind = kindDraft
	case tomlSent:
		d.Kind = kindIssue
	case tomlWithdrawn:
		d.Kind = kindIssue
		d.Withdrawn = cmp.Or(d.Withdrawn, d.Issued, d.Date.Local().Format("2006-01-02"))
	case tomlReceived:
		d.Received = true
		d.Kind = kindDraft
		if d.Colour != "" { // a revision set: one of the line's issues
			d.Kind = kindIssue
		}
	case tomlSource:
		d.Kind = kindSource
	default:
		return d, fmt.Errorf(T("version “%s”: the kind %q is one of saved, sent, received, withdrawn"), d.ID, kind)
	}
	if r, ok := t["received"].(bool); ok && r { // withdrawn after it was received
		d.Received = true
	}
	if m, ok := t["made"].(map[string]any); ok {
		made := &issueMade{}
		made.Revision, _ = m["revision"].(string)
		made.SceneLock, _ = m["scene_lock"].(bool)
		made.PageLock, _ = m["page_lock"].(bool)
		made.PagesBefore, _ = m["pages_before"].(string)
		d.Made = made
	}
	known := map[string]bool{"id": true, "name": true, "kind": true, "line": true, "from": true, "to": true, "date": true,
		"sent": true, "colour": true, "withdrawn": true, "parents": true, "snapshot": true, "source": true,
		"merged_from": true, "base": true, "made": true, "received": true, "marks": true, "document": true}
	for k, v := range t {
		if !known[k] {
			if d.extra == nil {
				d.extra = map[string]any{}
			}
			d.extra[k] = v
		}
	}
	return d, nil
}

// historyKind is a version's kind as history.toml names it.
func historyKind(d savedDraft) string {
	switch {
	case d.Kind == kindSource:
		return tomlSource
	case d.Kind == kindIssue && d.Withdrawn != "":
		return tomlWithdrawn
	case d.Received:
		return tomlReceived
	case d.Kind == kindIssue:
		return tomlSent
	}
	return tomlSaved
}

// lineOfID is the line of the file where the version id is written (0
// none).
func lineOfID(data []byte, id string) int {
	if id == "" {
		return 0
	}
	re := regexp.MustCompile(`(?m)^\s*id\s*=\s*["']` + regexp.QuoteMeta(id) + `["']`)
	loc := re.FindIndex(data)
	if loc == nil {
		return 0
	}
	return bytes.Count(data[:loc[0]], []byte("\n")) + 1
}

// files is what to write for the history: history.toml, checked first
// (a history that would not read back is not written).
func (h *history) files() ([]bundleFile, error) {
	data := h.encode()
	if err := h.check(data, nil); err != nil {
		return nil, err
	}
	proj, err := h.projection()
	if err != nil {
		return nil, err
	}
	return []bundleFile{{historyName, data}, proj}, nil
}

// projection is drafts.json made from the history, written with it so
// that an Accolade from before history.toml (0.19) still finds every
// draft and issue. Once history.toml is there it is never read back:
// history.toml is the source, drafts.json only follows it.
func (h *history) projection() (bundleFile, error) {
	idx, err := json.MarshalIndent(draftsIndex{Version: 1, Drafts: h.mainVersions()}, "", "  ")
	if err != nil {
		return bundleFile{}, err
	}
	return bundleFile{draftsIndexName, append(idx, '\n')}, nil
}

// Checking.

// check finds what makes the history unusable: an id twice, a parent
// not there, a cycle, a version on a line or an official line that is
// not clear; with r, a snapshot that is not there. data is the file, for
// the lines the errors name.
func (h *history) check(data []byte, r extrasReader) error {
	at := func(id string) int { return lineOfID(data, id) }
	ids := map[string]bool{}
	for _, d := range h.Versions {
		if ids[d.ID] {
			return &historyError{line: at(d.ID), msg: T("two versions have the id “%s”", d.ID)}
		}
		ids[d.ID] = true
	}
	for _, d := range h.Versions {
		for _, p := range d.Parents {
			if p == d.ID {
				return &historyError{line: at(d.ID), msg: T("version “%s” is based on itself", d.ID)}
			}
			if !ids[p] {
				return &historyError{line: at(d.ID), msg: T("version “%s” is based on “%s”, which is not in the history", d.ID, p)}
			}
			if o, _ := h.byID(p); o.Document != d.Document {
				return &historyError{line: at(d.ID), msg: T("version “%s” is based on “%s”, a version of another document", d.ID, p)}
			}
		}
	}
	if c := h.cycle(); c != nil {
		return &historyError{line: at(c[0]), msg: T("the versions are based on each other in a circle: %s", strings.Join(c, " → "))}
	}
	if h.Head != "" && !ids[h.Head] {
		return &historyError{msg: T("head = “%s”, which is not in the history", h.Head)}
	}
	if d, _ := h.byID(h.Head); d.Document != "" {
		return &historyError{msg: T("head = “%s”, a version of a document beside the script, not of the script", h.Head)}
	}
	if _, err := h.officialLine(); err != nil {
		return err
	}
	if r != nil {
		there := func(f string) bool {
			_, err := r.readExtra(f)
			return err == nil
		}
		if n, ok := r.(interface{ names() []string }); ok {
			names := n.names()
			there = func(f string) bool { return slices.Contains(names, f) }
		}
		for _, d := range h.Versions {
			for _, f := range []string{d.Text, d.Source, d.Marks} {
				if f == "" {
					continue
				}
				if !there(f) {
					return &historyError{line: at(d.ID), msg: T("version “%s”: its snapshot %s is not there", d.ID, f)}
				}
			}
		}
	}
	return nil
}

// cycle is a circle of parents (the ids around it), nil if there is none.
func (h *history) cycle() []string {
	parents := map[string][]string{}
	for _, d := range h.Versions {
		parents[d.ID] = d.Parents
	}
	const (
		white = iota
		grey
		black
	)
	state := map[string]int{}
	var path []string
	var found []string
	var visit func(id string) bool
	visit = func(id string) bool {
		state[id] = grey
		path = append(path, id)
		for _, p := range parents[id] {
			switch state[p] {
			case grey:
				i := slices.Index(path, p)
				found = append(slices.Clone(path[i:]), p)
				return true
			case white:
				if visit(p) {
					return true
				}
			}
		}
		path = path[:len(path)-1]
		state[id] = black
		return false
	}
	for _, d := range h.Versions {
		if state[d.ID] == white && visit(d.ID) {
			return found
		}
	}
	return nil
}

// sentOut tells whether a version went out as a revision set.
func sentOut(d savedDraft) bool { return d.Kind == kindIssue }

// officialLine is the official line: the one history.toml names, else
// the one line with sent-out versions ("" when none has any). Sent-out
// versions on more than one line with none named is an error, as is a
// named line that has no version or no sent-out one.
func (h *history) officialLine() (string, error) {
	lines := map[string]bool{}
	var sentLines []string
	for _, d := range h.mainVersions() { // a document's are never revision sets
		lines[d.Line] = true
		if sentOut(d) && !slices.Contains(sentLines, d.Line) {
			sentLines = append(sentLines, d.Line)
		}
	}
	if h.Official != "" {
		if !lines[h.Official] {
			return "", &historyError{msg: T("official = “%s”, but no version is on that line", h.Official)}
		}
		if !slices.Contains(sentLines, h.Official) {
			return "", &historyError{msg: T("official = “%s”, but nothing on that line was sent out", h.Official)}
		}
		return h.Official, nil
	}
	switch len(sentLines) {
	case 0:
		return "", nil
	case 1:
		return sentLines[0], nil
	}
	return "", &historyError{msg: T("versions on the lines %s were sent out: official = names the one whose sets are the revisions", strings.Join(quoted(sentLines), ", "))}
}

func quoted(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = strconv.Quote(s)
	}
	return out
}

// ordered are the script's versions with each after the versions it is
// based on, otherwise as kept (the file's order).
func (h *history) ordered() []savedDraft { return h.orderedOf("") }

// orderedOf is ordered for the document doc ("" the script).
func (h *history) orderedOf(doc string) []savedDraft {
	pos := map[string]int{}
	for i, d := range h.Versions {
		if d.Document == doc {
			pos[d.ID] = i
		}
	}
	done := map[string]bool{}
	var out []savedDraft
	var put func(i int)
	put = func(i int) {
		d := h.Versions[i]
		if done[d.ID] {
			return
		}
		done[d.ID] = true // a cycle is checked before: no loop here
		for _, p := range d.Parents {
			if j, ok := pos[p]; ok {
				put(j)
			}
		}
		out = append(out, d)
	}
	for i, d := range h.Versions {
		if d.Document == doc {
			put(i)
		}
	}
	return out
}

// mainVersions are the script's versions, as kept: none of the
// documents' beside it.
func (h *history) mainVersions() []savedDraft {
	return slices.DeleteFunc(slices.Clone(h.Versions), func(d savedDraft) bool { return d.Document != "" })
}

// byID is the version with id (ok false if none).
func (h *history) byID(id string) (savedDraft, bool) {
	i := slices.IndexFunc(h.Versions, func(d savedDraft) bool { return d.ID == id })
	if i < 0 {
		return savedDraft{}, false
	}
	return h.Versions[i], true
}

// lineName is how the line id is named.
func (h *history) lineName(id string) string {
	for _, l := range h.Lines {
		if l.ID == id && l.Name != "" {
			return l.Name
		}
	}
	if id == mainLine || id == "" {
		return T("Mine")
	}
	return id
}

// ensureLine declares the line id if it is not yet.
func (h *history) ensureLine(id string) {
	if id != "" && !slices.ContainsFunc(h.Lines, func(l historyLine) bool { return l.ID == id }) {
		h.Lines = append(h.Lines, historyLine{ID: id})
	}
}

// add puts d last in the history, based on the head (or what like says),
// on the head's line (or like's), and makes it the head. The first
// sent-out version makes its line official, if none is.
func (h *history) add(d savedDraft) savedDraft {
	if d.Document != "" {
		return h.addToDocument(d)
	}
	if d.Parents == nil {
		if h.Head != "" {
			d.Parents = []string{h.Head}
		} else if ms := h.mainVersions(); len(ms) > 0 { // the script's last: a document's is not its
			d.Parents = []string{ms[len(ms)-1].ID}
		}
		if d.Base != "" && !slices.Contains(d.Parents, d.Base) {
			d.Parents = append(d.Parents, d.Base)
		}
		if d.alsoBasedOn != "" && !slices.Contains(d.Parents, d.alsoBasedOn) {
			d.Parents = append(d.Parents, d.alsoBasedOn)
		}
	}
	if off, err := h.officialLine(); d.Line == "" && sentOut(d) && err == nil && off != "" {
		d.Line = off // a revision set: on the official line, whatever the head's
	}
	if d.Line == "" {
		d.Line = mainLine
		if len(d.Parents) > 0 {
			if p, ok := h.byID(d.Parents[0]); ok && p.Line != "" {
				d.Line = p.Line
			}
		}
	}
	d.From = cmp.Or(d.From, meOrigin)
	off, err := h.officialLine()
	h.ensureLine(d.Line)
	h.Versions = append(h.Versions, d)
	h.Head = d.ID
	if sentOut(d) && h.Official == "" && err == nil {
		// the first sent out makes its line official; one there already,
		// named now so that a send from another line does not blur it
		h.Official = cmp.Or(off, d.Line)
	}
	return d
}

// addReceived puts d last in the history as it is: a version from
// someone else (Import as Version), on its own line, based on what its
// Parents say. The head stays: the script's text is not this version.
// With official, its line becomes the official one (its sets the
// revision sets); without, the official line stays as it is, named now
// if it was only the one line with sent-out versions, so that the
// received sets do not blur it.
func (h *history) addReceived(d savedDraft, official bool) savedDraft {
	d.Received = true
	d.From = cmp.Or(d.From, T("someone else"))
	if d.Line == "" {
		d.Line = mainLine
	}
	off, err := h.officialLine()
	h.ensureLine(d.Line)
	h.Versions = append(h.Versions, d)
	switch {
	case official && sentOut(d):
		h.Official = d.Line
	case h.Official == "" && err == nil && off != "" && off != d.Line:
		h.Official = off
	}
	return d
}

// remove takes the version id out (an issue undone before it went out):
// the versions based on it are based on its parents instead, and the
// head goes back to its first parent.
func (h *history) remove(id string) {
	i := slices.IndexFunc(h.Versions, func(d savedDraft) bool { return d.ID == id })
	if i < 0 {
		return
	}
	gone := h.Versions[i]
	h.Versions = slices.Delete(h.Versions, i, i+1)
	for k := range h.Versions {
		if j := slices.Index(h.Versions[k].Parents, id); j >= 0 {
			ps := slices.Delete(slices.Clone(h.Versions[k].Parents), j, j+1)
			for _, p := range gone.Parents {
				if !slices.Contains(ps, p) {
					ps = append(ps, p)
				}
			}
			h.Versions[k].Parents = ps
		}
	}
	if h.Head == id {
		h.Head = ""
		if len(gone.Parents) > 0 {
			h.Head = gone.Parents[0]
		}
	}
	if h.Official != "" && !slices.ContainsFunc(h.Versions, func(d savedDraft) bool { return d.Line == h.Official && sentOut(d) }) {
		h.Official = "" // nothing left sent out on it
	}
}

// writeHistoryWith is the history.toml to write after edit changed the
// store's history r has: checked, never written over one that does not
// read (the error says why).
func writeHistoryWith(r extrasReader, edit func(h *history) error) ([]bundleFile, error) {
	h, err := readHistory(r)
	if err != nil {
		return nil, err
	}
	if err := edit(h); err != nil {
		return nil, err
	}
	return h.files()
}

// readIssues are the official line's sent-out versions (withdrawn ones
// too), each after those it is based on: the issues as the revision
// sets count them (readRevisionChain).
func readIssues(r extrasReader) ([]savedDraft, error) {
	h, err := readHistory(r)
	if err != nil {
		return nil, err
	}
	official, err := h.officialLine()
	if err != nil {
		return nil, err
	}
	var out []savedDraft
	for _, d := range h.ordered() {
		if sentOut(d) && d.Line == official {
			out = append(out, d)
		}
	}
	return out, nil
}
