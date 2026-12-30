// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/LaPingvino/inquire/images"
)

// docFile is a document's file as Accolade keeps it while it is written
// in, and the keys' state: the window's (MainWindow embeds it) and a
// terminal's session's (tui_session.go) alike, so both read, write and
// type in a script the same way. Its methods use nothing of a window.
type docFile struct {
	// settings are the preferences (settings.go)
	settings *Settings
	// openHide are the kinds of open item the Notes pane, the Revision
	// tab and the terminal's F8 leave out (their filters, one for all);
	// the findings dismissed are in the notes block (revision_checks.go)
	openHide [openKinds]bool
	// stepped is the open item Next went to last (revision_tab.go)
	stepped *steppedAt
	// diffs are the differences from a version, stepped through
	// (revision_diffs.go), nil none
	diffs *diffStep
	// issueRecords are this session's issues, by store and id
	// (issue_undo.go)
	issueRecords map[string]*issueRecord
	// lastTagCategory is the category last tagged in (offered first)
	lastTagCategory string
	// dismissed are the findings dismissed beside the document, as read
	// (dismissed_place.go)
	dismissed *dismissCache
	// currentFile is the file ("" none yet); hasChanges: changed since
	// it was saved
	currentFile string
	hasChanges  bool
	// suggestedName is the name Save offers a document with no file yet
	// (an import: its file's name as a .fountain)
	suggestedName string
	// markdown: the document is Markdown, not a screenplay (markdown.go)
	markdown bool
	// language is the script's language ("en", "eo", ...): its scene
	// headings (language.go); languageSaid: it was said (by its file, or
	// chosen since), not only assumed from the preferences (script_text.go)
	language     string
	languageSaid bool
	// docLanguage is the language the document is written in
	// (document_language.go): spell/LanguageTool/ghost, kept in
	// its metadata; "" automatic. Distinct from language above
	// (the script/format language) and the interface language.
	docLanguage string
	// format is how the script's file stores it (encoding.go)
	format fileFormat
	// bundle is the TextBundle (.textbundle, .textpack, .highland, .accolade) the
	// script is the text of, nil for a plain file (bundle.go)
	bundle *textBundle
	// plainBundle is a file with a bundle's name holding plain text (a
	// .highland that is no zip), saved as plain text again
	plainBundle string
	// noFountainCopy: the script's .accolade keeps no text.fountain beside
	// its language's text (script_text.go)
	noFountainCopy bool
	// everySectionBeat: every section of the script is a beat, marked
	// [[beat]] or not (Revision > Beats: Every Section Is a Beat; the
	// script's own, kept in its .accolade)
	everySectionBeat bool
	// carried is the Lexington configuration the script brought (an
	// .accolade's, lexington_carried.go), laid over the machine's for it
	// only; nil for none
	carried *carriedConf
	// ownFormat is the script's format when its .accolade names one
	// (else the settings' "script-format"), scriptFormatKey
	ownFormat string
	// titleChoice is the script's title page template, chosen for it or
	// come with its .accolade ("" none); titleKept the one kept for its
	// file on this machine ("" none yet: it prints with the default),
	// titlepage_choice.go
	titleChoice, titleKept string
	// dualNames is the script's choice of a speech and its translation
	// with the name once: "on", "off", "" none (dualnames_choice.go)
	dualNames string
	// unsavedExtras: the kept extras of a script not saved yet (extras.go);
	// keepUnsaved, if set, keeps a script not saved yet for a reload, as
	// what it keeps changes (its extras' copy, its choices): the browser's
	unsavedExtras string
	keepUnsaved   func()
	// pics reads the document's pictures (pictures.go), for picsKey
	pics    *images.Loader
	picsKey picturesKey
	picsOf  *textBundle // the bundle it reads
	// unsavedDir is where an unsaved document's pictures are read from
	// (an import's folder: importedPictures)
	unsavedDir string
	// revisions are the script's issues (and, in the window, the marks
	// shown), read again for a new issue (revisionGen); since is the
	// version Changes Since counts from (versions_commands.go)
	revisions   revisionState
	revisionGen int
	since       sinceChoice
	// breakdown is the script's breakdown and its tags as found, read
	// again for an import (breakdownGen)
	breakdown    breakdownState
	breakdownGen int
	// schedule is the shooting schedule (schedule_state.go); numbers the
	// scene numbers the breakdown and schedule follow (renumber_follow.go),
	// storeFollowed writes them after they followed (nil: written here;
	// the window shares and shows them)
	schedule      scheduleState
	numbers       numbersSeen
	storeFollowed func(tags, strips bool)
	// followedLast is the last rename or move the extras followed, for
	// Undo and Redo to take them with it (characters_rename.go)
	followedLast *followed
	// structSel is what Expand Selection grew from (structure_window.go)
	structSel *structSelection
	// keepingInStep: the numbers in the headings being kept in step
	// (scene_numbers.go)
	keepingInStep bool
	// fixupFrom: the file the script was imported from, until saved or
	// done fixing (the Fix-Up tab: contextual.go); filledWith the text
	// the document was filled with and has no file for (the sample
	// script, or an import): while the text is that, opening a file
	// replaces it (openPath), and reading the PDF again asks nothing
	fixupFrom  string
	filledWith string
	// zoom is a part of the script open alone, the title page hidden
	// (zoom.go)
	zoom zoomState
	// the keys' state: the Final Draft flow's (keyflow.go), the ex line's
	// (ex.go)
	flow    keyFlow
	exState exState
	// shared: the script edited together with peers (collab_session.go)
	shared *shared
	// pendingHandOff: latest peer save or ended shared session waiting to
	// be recorded locally as sent out (collab_handoff.go); lives on docFile
	// so an end-of-session offer survives Leave.
	pendingHandOff *peerHandOff
	// stages: the locked stages as last read, the title's (stages.go)
	stages stagesState

	// What a rename or Save As (relocate.go) works with, in a window or a
	// terminal alike:
	// suggestedForm is the form Rename chose for a script not saved yet
	// (the Accolade folder), notBundle for its name's own (nowType)
	suggestedForm bundleKind
	// unsavedSource is the source chosen for a script not saved yet
	// (source_file.go)
	unsavedSource string
	// the answers, looks and choices of a script not saved yet, kept by
	// path once it is (loose_reading.go, cards_tab.go, zoom.go)
	looseUnsaved, cardsUnsaved string
	hideTitleUnsaved           bool
	// flattenTo is where a bundle's extras go when it is saved as a plain
	// file, as asked (flatten.go); then back to the kept copy
	flattenTo flattenChoice
	// bundleForm is the bundle form the save under way writes (Save As,
	// Rename: a zip or a folder), notBundle for the file's own
	bundleForm bundleKind
	// a rename or Save As under way, and the last rename, to take back
	// (relocate.go); the source carried into a new bundle, or put beside
	// a plain file leaving one, as it is written
	relocating, renameUndo *fileJournal
	carrySource            []byte
	sourceBeside           string
}

// The window's lex and editorKeys take a nil window (an editor made
// without one, in the tests), as they did before docFile.

func (w *MainWindow) lex() lexConf {
	if w == nil {
		return machineLex()
	}
	return w.docFile.lex()
}

func (w *MainWindow) editorKeys() string {
	if w == nil {
		return "standard"
	}
	return w.docFile.editorKeys()
}

// pathOf is a path typed (:e, :w, :export): ~ the home, relative to
// the file's folder.
func (w *docFile) pathOf(p string) string {
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~\\") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, filepath.FromSlash(p[2:]))
		}
	}
	if !filepath.IsAbs(p) && w.currentFile != "" {
		p = filepath.Join(filepath.Dir(w.currentFile), p)
	}
	return p
}

// languageFor is lang as the script's language is set (setLanguage): ""
// the preferences' language for new scripts, one conf does not know
// English, else as conf names it (hi-deva: hi-Deva).
func (w *docFile) languageFor(conf lexConf, lang string) string {
	if lang == "" && w.settings != nil {
		lang = w.settings.GetString("script-language")
	}
	if !conf.knows(lang) {
		return "en"
	}
	if k, ok := conf.Lookup(lang); ok {
		return k
	}
	return lang
}

// scriptRead is a script's file as read, before a window or a terminal
// takes it in (readScript).
type scriptRead struct {
	path   string      // the file (a .textbundle's text given: the bundle)
	bundle *textBundle // its bundle, nil for a plain file
	plain  string      // a .highland that is plain Fountain: its path
	// carried, ownFormat: the configuration and format it brought (an
	// .accolade's) or keeps on this machine (format_local.go)
	carried   *carriedConf
	ownFormat string
	format    fileFormat // how it stores the text (encoding.go)
	markdown  bool       // as chosen for it, else as its name or bundle says
	// text is the editor's text; before, if another app changed a
	// bundle's text.fountain, the language's text that change replaces
	text, before string
	// lang is the language its file says ("" none: the preferences')
	lang string
	// docLanguage is the document language its metadata says
	docLanguage                      string
	noFountainCopy, everySectionBeat bool
}

// readScript reads the script at path, changing nothing: a .fountain or
// .md (or other text), or a bundle (.accolade, .highland, .textbundle,
// .textpack), as Accolade opens it in a window or a terminal alike.
func (w *docFile) readScript(path string) (scriptRead, error) {
	if b, ok := bundleOf(path); ok { // the text of a .textbundle folder opens the bundle
		path = b
	}
	r := scriptRead{path: path}
	var content []byte
	var err error
	if isBundlePath(path) {
		r.bundle, content, err = readBundle(path)
		if errors.Is(err, errNotZip) && strings.EqualFold(filepath.Ext(path), ".highland") {
			r.bundle, r.plain = nil, path // Fountain with Highland's name
			content, err = os.ReadFile(path)
		}
	} else {
		content, err = os.ReadFile(path)
	}
	if err != nil {
		return r, fmt.Errorf(T("failed to read file: %v"), err)
	}
	b := r.bundle
	if b != nil && carriesConf(path) {
		r.carried, r.ownFormat = b.carried, b.ours.Format
	} else {
		r.carried, r.ownFormat = w.keptFormatsOf(path)
	}
	text, format := decodeScript(content)
	if b != nil && b.noText {
		_, format = decodeScript(b.nativeText)
	}
	r.format = format
	if md, ok := w.chosenType(path); ok {
		r.markdown = md
	} else if b != nil {
		r.markdown = b.markdown()
	} else {
		r.markdown = isMarkdownFile(path)
	}
	r.noFountainCopy = b != nil && b.ours.NoFountainCopy
	r.everySectionBeat = b != nil && b.ours.EverySectionBeat
	if b != nil {
		r.docLanguage = normalizeDocumentLanguage(b.ours.DocumentLanguage)
	}
	conf := layered(r.carried)
	switch {
	case r.markdown:
		r.lang = languageOf(path)
		if r.docLanguage == "" {
			r.docLanguage = markdownDocumentLanguage(text)
		}
	case b != nil:
		text, r.before = bundleScriptText(b, content, text)
		r.lang = b.lang
	default:
		var docLang string
		text, docLang = cutDocumentLanguageLine(text)
		if docLang != "" {
			r.docLanguage = docLang
		}
		text, r.lang = plainFileText(path, text)
	}
	if b != nil && !r.markdown { // a bundle saying none is standard Fountain
		r.lang = cmp.Or(r.lang, conf.standard())
	}
	if !r.markdown { // Markdown's indents are its own (lists, code)
		starts := conf.starts(w.languageFor(conf, r.lang))
		text = withoutIndents(text, starts)
		r.before = withoutIndents(r.before, starts)
	}
	r.text = text
	return r, nil
}

// encodeFor is the script's text as saving it to path writes it: the
// file's bytes (a bundle's text.fountain), a bundle's text in the
// language (nil none), and whether Windows-1252 could not hold it (then
// UTF-8). The choices it prints with are kept for path (pinChoices).
func (w *docFile) encodeFor(path, text string) (data, native []byte, utf8Instead bool) {
	main, nat, hasNative := w.scriptTexts(path, text)
	data, utf8Instead = encodeScript(main, w.format)
	if hasNative {
		var also bool
		native, also = encodeScript(nat, w.format)
		utf8Instead = utf8Instead || also
	}
	w.pinTitleChoice(path) // the template it prints with is its own from now on
	w.keepFor(dualNamesChoicesPref, path, w.dualNames)
	w.keepFormatsFor(path) // its own formats, a plain file's (format_local.go)
	return data, native, utf8Instead
}

// bundleSaveOf is a save of data (and native: encodeFor) into the
// bundle at path: as the script's language, format, title page and
// choices are now; a plain script becoming a bundle carries its extras
// (its versions, its breakdown) in. The source and form are the caller's.
func (w *docFile) bundleSaveOf(path string, data, native []byte) (bundleSave, error) {
	conf, format := w.lex(), w.scriptFormatKey()
	s := bundleSave{text: data, markdown: w.markdown, native: native, lang: w.language, noCopy: !w.keepsFountainCopy(path),
		conf: conf, carry: carryFor(conf, w.language, format, w.titleTemplate()), format: format,
		titlePage: w.bundleTitlePage(), dualNames: w.dualNames, everySectionBeat: w.everySectionBeat,
		docLanguage: w.docLanguage}
	if w.bundle == nil {
		var err error
		if s.extra, err = w.extrasHome().all(); err != nil {
			return s, fmt.Errorf(T("could not read the drafts to carry in: %v"), err)
		}
	}
	return s, nil
}
