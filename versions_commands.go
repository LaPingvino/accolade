// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/lexington/lex"
)

// The Versions menu and ribbon tab (docs/help/versions.md), for a
// screenplay and a Markdown document alike: Save Version…, Record as
// Sent Out…, Import as Version… (versions_import.go), the Versions view,
// Compare…, Continue from Here…, Flexible's Changes Since, the style,
// and in the Rigid style Final Draft's Lock Pages and Issue Revision….

// sentToPref is who the last version recorded as sent out went to: the
// next's To starts with it.
const sentToPref = "sent-to"

// The rules for the Versions commands.
func rigidScript(e cmdEnv) bool    { return !e.markdown && e.rigid }
func flexibleScript(e cmdEnv) bool { return !e.markdown && !e.rigid }

func versionsCommands() []*command {
	issue := &command{id: "versions.issue", label: "Issue Revision…", icon: res(issueIcon), when: rigidScript,
		tip: "Issue the next revision set (White, Blue, Pink…): the pages locked, its changes marked in its colour",
		ribbonLabelFor: func(w *MainWindow) string {
			if c, err := w.revisionChainNow(); err == nil {
				return T("Issue %s", c.nextSet(time.Now()).Name)
			}
			return T("Issue")
		},
		keywords: []string{"revision", "blue pages", "issue draft", "final draft", "revision set"}, run: (*MainWindow).showIssueDraft}
	lockPages := &command{id: "versions.lockPages", label: "Lock Pages", icon: res(lockPagesIcon), when: rigidScript,
		tip:      "Each page keeps its number from now on: a page that grows goes on to an A-page (12A)",
		keywords: []string{"a-pages", "lock", "final draft"}, ex: "lock-pages-rigid", run: (*MainWindow).lockPages}
	style := choiceSetting("versions.style", T("Versions Style"), revisionStylePref, marksIcon,
		[][2]string{{styleFlexible, styleLabels[0]}, {styleRigid, styleLabels[1]}},
		func(w *MainWindow, value string) { w.styleChanged() })
	style.when = screenplayOnly
	style.ribbonLabelFor = func(w *MainWindow) string {
		return T("Style: %s", T(styleLabel(w.settings.GetString(revisionStylePref))))
	}
	style.keywords = []string{"flexible", "rigid", "final draft", "track changes", "revisions"}
	return []*command{
		{id: "versions.sentOut", label: "Record as Sent Out…", icon: theme.MailSendIcon,
			tip:      "Keep the script as it is now as the version that went out: strict and comparable, its changes marked from now on",
			keywords: []string{"sent", "send", "issue", "revision", "deliver", "submit"}, run: (*MainWindow).showRecordSentOut},
		{id: "versions.import", label: "Import as Version…", icon: theme.UploadIcon,
			tip: "A file from someone else (a PDF, Final Draft, Fountain…) as a version from their side; several revised PDFs rebuild their history",
			keywords: []string{"received", "their version", "revised pdf", "blue pages", "import revision", "producer", "history", "fdx", "returned",
				"revised pages", "put pages over", "binder"},
			run: (*MainWindow).importAsVersion},
		{id: "versions.addDocument", label: "Add a Document…", icon: theme.FileApplicationIcon,
			tip:      "Keep a synopsis, a treatment or a source beside it, read as prose (Word, ODT, Markdown, a PDF), with versions of its own",
			keywords: []string{"synopsis", "treatment", "source", "companion", "attach", "document", "prose pdf", "docx", "word", "beside the script"},
			run:      (*MainWindow).addDocument},
		{id: "versions.continue", label: "Continue from Here…", icon: theme.HistoryIcon,
			tip:      "Go on from an earlier version: the script as it is now is saved first",
			keywords: []string{"restore", "go back", "revert", "earlier version"}, run: (*MainWindow).chooseContinue},
		{id: "versions.since", label: "Changes Since", icon: res(marksIcon), when: flexibleScript,
			tip:            "The version the margin's marks and the PDF's * count the changes from",
			ribbonLabelFor: func(w *MainWindow) string { return T("Since: %s", w.sinceName()) },
			keywords:       []string{"revision marks", "track changes", "changes"},
			submenu:        (*MainWindow).sinceMenu},
		{id: "versions.editHistory", label: "Edit Relations File…", icon: theme.DocumentIcon,
			tip:      "history.toml: what each version is based on, its line, the official line; the texts are never changed",
			keywords: []string{"history", "relations", "rebase", "official line"}, run: (*MainWindow).editHistoryFile},
		issue, lockPages, style,
	}
}

// styleChanged follows a new style: the marks, the menus and ribbon,
// Preferences.
func (w *MainWindow) styleChanged() {
	w.followInPreferences(revisionStylePref)
	w.revisionGen++
	w.updateRevisionMarks()
	w.refreshMenu()
	w.setStatus(T(styleLines[map[bool]int{false: 0, true: 1}[w.rigid()]]))
}

// Record as Sent Out.

// showRecordSentOut is Versions > Record as Sent Out…: its name (the
// next colour, for a screenplay), who it went to, its date.
func (w *MainWindow) showRecordSentOut() {
	if w.textEditor == nil {
		return
	}
	w.afterBundleWrites(func() { askSentOutIn(w) })
}

// recordSentOut keeps the script as it is now as a sent-out version
// (recordSentOutIn).
func (w *MainWindow) recordSentOut(name, to string, day time.Time, done func(versions.Version, error)) {
	recordSentOutIn(w, name, to, day, done)
}

// Changes Since (Flexible).

// sinceChoice is the version Flexible's marks count from, for one store
// (key: storeKey); "" is the default, my last sent-out version.
type sinceChoice struct{ key, id string }

// sinceID is the version chosen for Changes Since ("" the default).
func (w *docFile) sinceID() string {
	if w.since.key != w.storeKey() {
		return ""
	}
	return w.since.id
}

// setSince chooses the version the marks count from ("" the default).
func (w *MainWindow) setSince(id string) {
	w.since = sinceChoice{key: w.storeKey(), id: id}
	w.updateRevisionMarks()
	w.refreshMenu()
}

// lastSentByMe is my newest sent-out version not withdrawn (ok false if
// none).
func lastSentByMe(h *versions.History) (versions.Version, bool) {
	ds := h.Ordered()
	for i := len(ds) - 1; i >= 0; i-- {
		if d := ds[i]; versions.SentOut(d) && d.Withdrawn == "" && (d.From == versions.Me || d.From == "") {
			return d, true
		}
	}
	return versions.Version{}, false
}

// sinceVersion is the version Flexible's marks count from: the one
// chosen, else my last sent-out one (ok false: none).
func (w *docFile) sinceVersion() (versions.Version, bool) {
	h, err := w.historyNow()
	if err != nil {
		return versions.Version{}, false
	}
	if id := w.sinceID(); id != "" {
		if d, ok := h.ByID(id); ok {
			return d, true
		}
	}
	return lastSentByMe(h)
}

// sinceName is what Changes Since shows: the version's name.
func (w *MainWindow) sinceName() string {
	if d, ok := w.sinceVersion(); ok {
		return d.Name
	}
	return T("nothing sent yet")
}

// sinceMenu is Changes Since's choices: my last sent-out version, then
// every version, newest first.
func (w *MainWindow) sinceMenu() *fyne.Menu {
	h, err := w.historyNow()
	if err != nil {
		return fyne.NewMenu(T("Changes Since"), fyne.NewMenuItem(err.Error(), nil))
	}
	chosen := w.sinceID()
	def := fyne.NewMenuItem(T("My Last Sent-Out Version"), func() { w.setSince("") })
	def.Checked = chosen == ""
	items := []*fyne.MenuItem{def, fyne.NewMenuItemSeparator()}
	ds := slices.Clone(h.Ordered())
	slices.Reverse(ds)
	for _, d := range ds {
		it := fyne.NewMenuItem(draftLabel(d), func() { w.setSince(d.ID) })
		it.Checked = chosen == d.ID
		items = append(items, it)
	}
	return fyne.NewMenu(T("Changes Since"), items...)
}

// historyNow is the store's history, read again when the store or its
// generation changed (revisionKey).
func (w *docFile) historyNow() (*versions.History, error) {
	key := w.revisionKey()
	if w.revisions.histKey != key {
		w.revisions.hist, w.revisions.histErr = versions.Read(w.extrasHome())
		w.revisions.histKey = key
		w.revisions.baseID, w.revisions.base = "", nil
	}
	return w.revisions.hist, w.revisions.histErr
}

// flexibleBase is, in the Flexible style, the body of the version the
// marks count from when it is not the chain's last issue (whose marks
// marksOf has): nil in Rigid, with none, or with the last issue.
func (w *docFile) flexibleBase(chain *revisionChain) []string {
	if w.rigid() || w.markdown {
		return nil
	}
	d, ok := w.sinceVersion()
	if !ok {
		return nil
	}
	if chain != nil && len(chain.issues) > 0 && chain.issues[len(chain.issues)-1].id == d.ID {
		return nil
	}
	if w.revisions.baseID == d.ID && w.revisions.base != nil {
		return w.revisions.base
	}
	data, err := w.extrasHome().ReadExtra(d.Text)
	if err != nil {
		return nil
	}
	text, _ := decodeScript(data)
	w.revisions.baseID, w.revisions.base = d.ID, bodyLines(text)
	return w.revisions.base
}

// marksSince are the marks of text against base (a version's body):
// each changed line in the open set's colour (none before an issue), the
// chain's sets with it.
func (c *revisionChain) marksSince(base []string, text string, now time.Time) (marks []string, sets []lex.RevisionSet, current lex.RevisionSet) {
	marks = make([]string, strings.Count(text, "\n")+1)
	if c != nil && len(c.issues) > 0 {
		for _, is := range c.issues {
			sets = append(sets, is.sets...)
			sets = append(sets, is.set)
		}
		current = c.nextSet(now)
		sets = append(sets, current)
	}
	copy(marks, carry(base, nil, bodyLines(text), current.Name))
	return marks, sets, current
}
