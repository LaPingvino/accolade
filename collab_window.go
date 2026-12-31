// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/lexington/versions"

	"github.com/LaPingvino/accolade/internal/collab"
)

// The window's side of editing together (collab_session.go has the
// shared code; the terminal's side is tui_collab.go): its dialogs (Edit
// Together…, Join a Shared Script…), and the window as a sharer — its
// status bar and Session tab, its source and Table Read shared besides
// the script, its history of changes, the settings it takes from the
// peers.

// startSharing shares the window's script with the peers that have key;
// joining, the script comes from them (the window's text is replaced), or
// from the state kept when this window or page was in it before.
func (w *MainWindow) startSharing(key collab.Key, joining bool) {
	// the views follow at the end (state.go)
	defer w.scriptChange()()
	if joining { // the script is replaced: its documents first (document.go)
		w.leaveDocs()
	}
	follow := w.joinAsFollower
	w.joinAsFollower = false
	startSharing(w, key, joining, follow)
}

func (w *MainWindow) pauseSharing()  { pauseSharing(w) }
func (w *MainWindow) resumeSharing() { resumeSharing(w) }

// stopSharing leaves the peers (the script stays as it is); the state
// kept for a reload is kept too, for a window that is closed.
func (w *MainWindow) stopSharing() { stopSharing(w) }

// leaveSharing leaves the peers for good (Stop sharing, or another
// document in the window): the kept state goes too, and the script
// stays with the others.
func (w *MainWindow) leaveSharing() {
	// the views follow at the end (state.go)
	defer w.scriptChange()()
	leaveSharing(w)
}

// newDocument is called before the window takes another document (Open,
// New, an import, a restore): a shared script stays with the peers, not
// replaced for them by this one.
func (w *MainWindow) newDocument() {
	w.setStatus("")                     // the last document's message is not this one's (what opens it says its own after)
	w.fixupFrom = ""                    // another document: no import to fix up (contextual.go)
	w.titleChoice, w.titleKept = "", "" // its title page template: the default until it has its own
	w.dualNames = ""                    // and the name once for a translation likewise
	w.docLanguage = ""                  // and its document language: a new document inherits none (document_language.go)
	w.leaveDocs()                       // the script back in the main editor, its documents written (document.go)
	w.closeCompare()                    // its drafts are the script's going
	w.zoomOff()                         // another script: nothing of it open alone
	w.zoomBarShow()
	w.pendingHandOff = nil
	if w.shared != nil {
		w.leaveSharing()
		w.setStatus(T("Left the shared script: it goes on with the others"))
	}
}

func (w *MainWindow) shareEdit(text string) { shareEdit(w, text) }
func (w *MainWindow) keepSharedState()      { keepSharedState(w) }
func (w *MainWindow) applyRemote(by string) { applyRemote(w, by) }

// The window as a sharer (collab_session.go).

func (w *MainWindow) uiRun(f func())        { uiDo(f) }
func (w *MainWindow) uiTimerSet() *uiTimers { return &w.timers }

func (w *MainWindow) sharingShown() {
	w.updateStatusBar()
	w.ribbonRefresh() // the Session tab
}

func (w *MainWindow) hereShown(string) {
	w.tableReadFollowHere() // the Table Read following someone (tableread_follow.go)
	w.updateStatusBar()     // "Shared · 1 other"
	w.ribbonFollow()
}

func (w *MainWindow) peersShown() { w.peerDotsChanged() }

func (w *MainWindow) takeShared(key, value string) { w.applyShared(key, value) }

// remoteEdited puts each of a peer's edits in the history of changes, as
// replica by's, and numbers a scene given a number here and there at once.
func (w *MainWindow) remoteEdited(by, old string, edits []collab.Edit) {
	rs := []rune(old)
	line, at := 0, 0 // the line in the new text
	for _, e := range edits {
		line += strings.Count(string(rs[at:e.Pos]), "\n")
		at = e.Pos + e.Del
		removed := string(rs[e.Pos:at])
		w.recordChange(by, removed, e.Text, line)
		line += strings.Count(e.Text, "\n")
	}
	w.scheduleSceneNumbers() // a number given here and there at once is given again (production.go)
}

func (w *MainWindow) storeShared(name string) {
	switch name {
	case breakdownMap:
		w.storeBreakdown()
	case scheduleMap:
		w.storeSchedule()
	}
}

func (w *MainWindow) sharingStarted(joining bool) {
	if joining {
		w.filledWith = ""
	} else {
		w.shareSourceAnew() // the source, if kept outside the script (collab_source.go)
	}
	if s := w.shared; s != nil && s.followOnly { // the follow link's: the Table Read, following (tableread_follow.go)
		w.startFollowOnly()
	}
	w.showPane("chat", false) // chat with the co-writers, in sight from the start (collab_chat.go)
}

func (w *MainWindow) sharedDocChanged(name string) {
	if name == w.sharedSource() { // the source, in a Doc of its own (collab_source.go)
		w.bindSource()
		w.keepSharedState()
	}
}

func (w *MainWindow) keepingSharedState() { w.keepSharedSource() }

func (w *MainWindow) sharingStopped(left bool) {
	if left {
		w.hideNotice()
		w.keepDraft() // the browser keeps it as the writer's script again, at once
		return
	}
	if w.tableRead != nil && w.tableRead.follow != "" {
		w.tableRead.stopFollow() // nobody to follow now
	}
}

// peerSaved offers to record a peer's saved copy (or an ended shared
// session) locally as sent out to them via the non-blocking notice row
// (loose_reading.go), never stealing focus while writing.
func (w *MainWindow) peerSaved(ho *peerHandOff) {
	if ho == nil {
		return
	}
	nextName := nextSentOutName(&w.docFile, ho.at)
	var msg string
	switch ho.kind {
	case handOffSessionEnd:
		msg = T("Shared session with %s ended. Record locally as sent out to %s?", ho.who, ho.who)
	case handOffPeerLeft:
		msg = T("%s left the shared session. Record locally as sent out to %s?", ho.who, ho.who)
	default:
		msg = T("%s saved this version of the script. Record locally as sent out to %s?", ho.who, ho.who)
		if w.markdown {
			msg = T("%s saved this version of the document. Record locally as sent out to %s?", ho.who, ho.who)
		}
	}
	w.showNotice(
		msg,
		noticeAnswer{
			label: T("Record as Sent Out (%s)", nextName),
			icon:  theme.MailSendIcon(),
			do: func() {
				w.hideNotice()
				w.afterBundleWrites(func() {
					recordHandOffIn(w, ho, nextName, ho.who, ho.at, func(d versions.Version, err error) {
						if err != nil {
							showErrorDialog(fmt.Errorf(T("could not record it as sent out: %v"), err), w.fyneWindow)
							return
						}
						w.setStatus(T("“%s” recorded as sent out to %s", d.Name, ho.who))
					})
				})
			},
		},
		noticeAnswer{
			label: T("Not now"),
			do: func() {
				w.hideNotice()
				if w.pendingHandOff == ho {
					w.pendingHandOff = nil
				}
			},
		},
		noticeAnswer{
			label: T("Details…"),
			do: func() {
				w.hideNotice()
				w.afterBundleWrites(func() { askSentOutForHandOff(w, ho) })
			},
		},
	)
}

// applyShared takes a setting of the script from a peer.
func (w *MainWindow) applyShared(key, value string) {
	switch key {
	case "language":
		if value != w.language {
			w.setLanguage(value)
			w.updateStatusBar()
		}
	case "markdown":
		if on := value == "true"; on != w.markdown {
			w.setMarkdown(on)
		}
	case sourceMeta:
		w.adoptSource(value)
	case "format":
		if value != w.scriptFormatKey() {
			w.setScriptFormat(value)
			_ = w.settings.Save()
			w.app.applySettingsToWindows()
		}
	}
}

// shareDialog is Edit Together…: on a script not shared yet, what sharing
// means first, and it starts only on Share; then (or on one shared
// already) its link to send.
func (w *MainWindow) shareDialog() {
	if w.shared != nil {
		w.shareLinkDialog()
		return
	}
	msg := wrappedLabel(T("Share this script to write it together? Its link comes next, to send to whoever you write with.") + "\n\n" + shareExplained())
	nextName := nextSentOutName(&w.docFile, time.Now())
	recordCheck := widget.NewCheck(T("Record as sent out before sharing (%s)", nextName), func(on bool) {
		if w.settings != nil {
			w.settings.SetBoolean(shareRecordPref, on)
			_ = w.settings.Save()
		}
	})
	if w.settings != nil {
		recordCheck.SetChecked(w.settings.GetBoolean(shareRecordPref))
	}
	d := dialog.NewCustomConfirm(T("Edit Together"), T("Share"), T("Cancel"), container.NewVBox(msg, recordCheck), func(ok bool) {
		if !ok {
			return
		}
		start := func(recordedHash string) {
			w.sharedKey()
			if w.shared != nil {
				if recordedHash != "" {
					w.shared.recordedHash = recordedHash
				}
				w.shareLinkDialog()
			}
		}
		if recordCheck.Checked {
			w.afterBundleWrites(func() {
				recordShareStartIn(w, func(hash string, err error) {
					if err != nil {
						showErrorDialog(fmt.Errorf(T("could not record it as sent out: %v"), err), w.fyneWindow)
						return
					}
					start(hash)
				})
			})
			return
		}
		start("")
	}, w.fyneWindow)
	showDialogWide(w.fyneWindow, d, 560)
}

// shareLinkDialog is the shared script's links to send — the web link,
// which opens anywhere, and Accolade's own (join_link.go), which opens
// in Accolade — and Stop sharing.
func (w *MainWindow) shareLinkDialog() {
	key := w.sharedKey()
	link := widget.NewEntry()
	link.SetText(shareLink(key))
	copyBtn := widget.NewButton(T("Copy the link"), func() {
		fyne.CurrentApp().Clipboard().SetContent(link.Text)
		w.setStatus(T("Link copied"))
	})
	own := widget.NewEntry()
	own.SetText(appLink(key))
	copyOwn := widget.NewButton(T("Copy the Accolade link"), func() {
		fyne.CurrentApp().Clipboard().SetContent(own.Text)
		w.setStatus(T("Link copied"))
	})
	msg := wrappedLabel(shareExplained())
	stop := widget.NewButton(T("Stop sharing"), func() { w.leaveSession() })
	if w.shared == nil {
		stop.Disable()
	}
	d := dialog.NewCustom(T("Edit Together"), T("Close"), container.NewVBox(msg,
		wrappedLabel(T("The web link, for any browser")), link, hbox(copyBtn),
		wrappedLabel(T("Open in Accolade")), own, hbox(copyOwn),
		hbox(stop)), w.fyneWindow) // a button a row: a phone's width
	showDialogWide(w.fyneWindow, d, 560)
}

// sharedKey is the key the script is shared with, sharing it first.
func (w *MainWindow) sharedKey() collab.Key {
	key, err := newSharedKey(w)
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
	}
	return key
}

// joinDialog joins a shared script by its link or key.
func (w *MainWindow) joinDialog() {
	entry := widget.NewEntry()
	entry.SetPlaceHolder(T("https://lapingvino.github.io/accolade/web/#k=…"))
	d := dialog.NewForm(T("Join a Shared Script"), T("Join"), T("Cancel"),
		[]*widget.FormItem{widget.NewFormItem(T("Link or key"), entry)}, func(ok bool) {
			if ok {
				w.join(entry.Text)
			}
		}, w.fyneWindow)
	entry.OnSubmitted = func(string) { d.Submit() }
	showDialogWide(w.fyneWindow, d, 560)
	w.fyneWindow.Canvas().Focus(entry)
}

// join joins a shared script: in this window if it holds nothing of its
// own (see openPath), else in a new one (in the browser, after asking).
func (w *MainWindow) join(linkOrKey string) {
	key, follow, err := parseJoin(linkOrKey) // the web link, Accolade's or the key (join_link.go)
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	if w.shared != nil && w.shared.key == key {
		w.setStatus(T("You are editing this script together already"))
		return
	}
	if w.shared != nil { // the address shows this one's until the other is joined
		setPageKey(w.shared.pageKey())
	}
	w.withTarget(func(target *MainWindow) {
		target.joinAsFollower = follow
		target.startSharing(key, true)
		if !follow {
			target.setStatus(T("Joining the shared script…"))
		}
	})
}

// wroteLine reports whether the script's line i is this writer's to
// follow with an automatic write: a locked script's new scene numbered,
// a lesson learned from a heading or a cue (the single-writer rule,
// docs/COLLAB.md). Every peer sees what triggers such a write, and each
// would make it, so only the writer of the line does: the replica that
// wrote its first rune, which is the same on every peer. Not shared, the
// writer is always this window. A line whose writer left (or wrote it in
// an earlier run, under another replica) is nobody's: Lock Scene Numbers
// still numbers it.
func (w *MainWindow) wroteLine(i int) bool {
	if w.shared == nil {
		return true
	}
	b := w.textEditor.Buffer()
	at := b.LineStart(i)
	own := false
	w.shared.session.Do(func(d *collab.Doc) {
		own = d.Len() == b.Len() && d.Writer(at) == d.Replica()
	})
	return own
}
