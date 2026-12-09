// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/LaPingvino/accolade/internal/collab"
	"github.com/LaPingvino/lexington/versions"
)

// Formal hand-off during live collaboration:
//
//  1. Start of session: Edit Together… offers an opt-in "Record as sent out
//     before sharing" checkpoint (To: "shared session (start)").
//  2. During session: when a peer explicitly saves or exports their copy,
//     they announce it via Protocol 6's existing Meta map ("saved:<replica>").
//     Older Protocol 6 peers ignore unknown Meta keys, so no protocol bump
//     is needed. Each other writer with a local document captures the exact
//     snapshot at that moment and is quietly offered to record it locally as
//     sent out to that person — without interrupting typing or mutating the
//     live shared text.
//  3. End of session (fallback): when you explicitly leave a shared session
//     or the last other peer leaves, if at least one peer joined and the
//     final text was not already recorded as sent out, Accolade quietly
//     offers to record it locally as sent out to the peers from that session.

const (
	savedMetaPrefix = "saved:"
	shareRecordPref = "share-record-sent"
)

func savedMetaKey(replica string) string { return savedMetaPrefix + replica }

type handOffKind int

const (
	handOffPeerSave   handOffKind = iota // peer explicitly saved or exported
	handOffSessionEnd                    // this writer clicked Leave / Stop sharing
	handOffPeerLeft                      // the last other peer left the session
)

// peerSave is the JSON payload stored under saved:<replica>.
type peerSave struct {
	Name string `json:"n"`
	At   string `json:"a"` // RFC3339Nano
	Seq  int    `json:"s"`
	Hash string `json:"h"` // first 16 hex chars of sha256(text)
}

// peerHandOff is a peer's save or an ended shared session captured locally,
// ready to be recorded as a strict sent-out version.
type peerHandOff struct {
	replica string
	who     string
	at      time.Time
	text    string
	hash    string
	kind    handOffKind
}

func handOffHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:8])
}

func canOfferHandOff(d *docFile, s *shared) bool {
	if s == nil || s.followOnly {
		return false
	}
	// Only offer to writers who have a local document history to record
	// into: the one who shared the script, or a co-writer who has their
	// own file/bundle. A fresh joiner with an unsaved buffer is receiving
	// the script, not handing it out.
	return s.own || d.currentFile != "" || d.bundle != nil
}

// saySaved tells the other peers in a shared session that this writer
// explicitly saved or exported a copy of the document. Repeated saves of
// identical text are skipped so Ctrl+S habits do not spam hand-off offers.
// Auto-save never calls saySaved.
func saySaved(h sharer) {
	d := h.doc()
	s := d.shared
	e := h.scriptEditor()
	if s == nil || e == nil {
		return
	}
	text := e.Text()
	hash := handOffHash(text)
	if s.lastSavedHash == hash {
		return
	}
	s.lastSavedHash = hash
	s.saveSeq++
	payload, err := json.Marshal(peerSave{
		Name: d.yourName(),
		At:   time.Now().UTC().Format(time.RFC3339Nano),
		Seq:  s.saveSeq,
		Hash: hash,
	})
	if err != nil {
		return
	}
	s.session.SetMeta(savedMetaKey(s.replica), string(payload))
}

// handleSavedMeta inspects an incoming Meta update; it returns true if key
// is a peer-save hand-off signal (consumed here rather than by takeShared).
func handleSavedMeta(h sharer, key, value string) bool {
	if !strings.HasPrefix(key, savedMetaPrefix) {
		return false
	}
	replica := strings.TrimPrefix(key, savedMetaPrefix)
	d := h.doc()
	s := d.shared
	if s == nil || replica == "" || replica == s.replica {
		return true
	}
	if !canOfferHandOff(d, s) {
		return true
	}
	var ps peerSave
	if err := json.Unmarshal([]byte(value), &ps); err != nil || ps.Hash == "" {
		return true
	}
	at, err := time.Parse(time.RFC3339Nano, ps.At)
	if err != nil {
		at = time.Now()
	}
	// Ignore historical saves replayed via hello from an earlier session.
	if !s.startedAt.IsZero() && at.Before(s.startedAt.Add(-2*time.Second)) {
		return true
	}
	if s.peerSavedHash == nil {
		s.peerSavedHash = map[string]string{}
	}
	if s.peerSavedHash[replica] == ps.Hash {
		return true
	}
	s.peerSavedHash[replica] = ps.Hash

	who := strings.TrimSpace(ps.Name)
	if who == "" {
		for _, p := range s.session.Here() {
			if p.Replica == replica && strings.TrimSpace(p.Name) != "" {
				who = strings.TrimSpace(p.Name)
				break
			}
		}
	}
	if who == "" {
		who = strings.TrimSpace(s.session.Meta(nameKey(replica)))
	}
	if who == "" {
		who = T("Someone")
	}
	if s.everSeen == nil {
		s.everSeen = map[string]string{}
	}
	s.everSeen[replica] = who

	// Capture the exact text snapshot right now (from the CRDT Doc if
	// populated, else the editor) so further typing before the writer
	// accepts the offer never alters what gets recorded.
	var snap string
	s.session.Do(func(doc *collab.Doc) { snap = doc.Text() })
	if snap == "" {
		if e := h.scriptEditor(); e != nil {
			snap = e.Text()
		}
	}
	ho := &peerHandOff{
		replica: replica,
		who:     who,
		at:      at.In(time.Local),
		text:    snap,
		hash:    ps.Hash,
		kind:    handOffPeerSave,
	}
	d.pendingHandOff = ho
	h.peerSaved(ho)
	return true
}

// everSeenNames returns the sorted unique names of peers who joined this
// session ("" if nobody ever joined).
func everSeenNames(s *shared) string {
	if s == nil || len(s.everSeen) == 0 {
		return ""
	}
	seen := map[string]bool{}
	var names []string
	for _, raw := range s.everSeen {
		n := strings.TrimSpace(raw)
		if n != "" && !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

// prepareSessionEndHandOff builds a fallback end-of-session hand-off when
// the shared session ends (either this writer leaves or the last peer
// leaves), provided at least one peer participated and the current text
// has not already been recorded or offered as sent out.
func prepareSessionEndHandOff(h sharer, kind handOffKind) *peerHandOff {
	d := h.doc()
	s := d.shared
	e := h.scriptEditor()
	if !canOfferHandOff(d, s) || e == nil {
		return nil
	}
	who := everSeenNames(s)
	if who == "" {
		return nil // nobody joined: nothing went out
	}
	text := e.Text()
	hash := handOffHash(text)
	if hash == s.recordedHash || hash == s.endOfferedHash {
		return nil
	}
	s.endOfferedHash = hash
	ho := &peerHandOff{
		who:  who,
		at:   time.Now(),
		text: text,
		hash: hash,
		kind: kind,
	}
	d.pendingHandOff = ho
	return ho
}

// recordShareStartIn records a local sent-out checkpoint right before
// starting a shared session ("shared session (start)").
func recordShareStartIn(f versionsFront, done func(hash string, err error)) {
	e := f.scriptEditor()
	if e == nil {
		if done != nil {
			done("", nil)
		}
		return
	}
	text := e.Text()
	ho := &peerHandOff{
		who:  T("shared session (start)"),
		at:   time.Now(),
		text: text,
		hash: handOffHash(text),
	}
	name := nextSentOutName(f.doc(), ho.at)
	recordHandOffIn(f, ho, name, ho.who, ho.at, func(d versions.Version, err error) {
		if err == nil {
			f.setStatus(T("“%s” recorded as sent out to %s", d.Name, ho.who))
		}
		if done != nil {
			done(ho.hash, err)
		}
	})
}

// nextSentOutName returns the default name of the next sent-out version
// (next revision colour for a screenplay, "Version N" for Markdown).
func nextSentOutName(w *docFile, day time.Time) string {
	if w.markdown {
		if h, err := versions.Read(w.extrasHome()); err == nil {
			return T("Version %d", len(h.MainVersions())+1)
		}
		return T("Version %d", 1)
	}
	if chain, err := w.revisionChainNow(); err == nil {
		return chain.nextSet(day).Name
	}
	return w.revisionOrder().Name(0)
}

// peersHereNames returns the sorted unique names of peers currently in the
// shared session ("" when not sharing or alone).
func peersHereNames(w *docFile) string {
	if w.shared == nil {
		return ""
	}
	seen := map[string]bool{}
	var names []string
	for _, p := range w.shared.session.Here() {
		n := strings.TrimSpace(p.Name)
		if n != "" && !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

// recordHandOffIn stores the exact text snapshot from ho as a strict,
// immutable sent-out version in the local history — without mutating the
// live shared editor text.
func recordHandOffIn(f versionsFront, ho *peerHandOff, name, to string, day time.Time, done func(versions.Version, error)) {
	w := f.doc()
	if ho == nil {
		if done != nil {
			done(versions.Version{}, errors.New(T("no hand-off version to record")))
		}
		return
	}
	if w.settings != nil && to != "" && ho.kind == handOffPeerSave {
		w.settings.SetString(sentToPref, to)
		_ = w.settings.Save()
	}
	if day.IsZero() {
		day = time.Now()
	}
	like := versions.Version{
		Name:   strings.TrimSpace(name),
		Kind:   versions.KindIssue,
		To:     strings.TrimSpace(to),
		Issued: day.Format("2006-01-02"),
	}
	if w.markdown {
		if like.Name == "" {
			like.Name = nextSentOutName(w, day)
		}
	} else {
		chain, err := w.revisionChainNow()
		if err != nil {
			if done != nil {
				done(versions.Version{}, err)
			}
			return
		}
		set := chain.nextSet(day)
		like.Colour = set.Name
		like.Name = cmp.Or(like.Name, set.Name)
	}
	f.addDraftText(like, []byte(ho.text), false, func(d versions.Version, _ bool, err error) {
		if err == nil {
			if w.pendingHandOff == ho {
				w.pendingHandOff = nil
			}
			if w.shared != nil {
				w.shared.recordedHash = ho.hash
			}
		}
		f.versionsChanged()
		if done != nil {
			done(d, err)
		}
	})
}

// askSentOutForHandOff opens the Record as Sent Out form pre-filled for a
// peer's saved snapshot or an ended shared session, recording ho.text
// rather than mutating the live shared script.
func askSentOutForHandOff(f versionsFront, ho *peerHandOff) {
	w, e := f.doc(), f.scriptEditor()
	if e == nil || ho == nil {
		return
	}
	day := ho.at
	if day.IsZero() {
		day = time.Now()
	}
	name := nextSentOutName(w, day)
	what := T("Kept locally as %s, sent out to %s: strict and comparable, never changed.", name, ho.who)
	if ho.kind == handOffPeerSave && e.Text() != ho.text {
		what += "\n\n" + T("Records the exact version %s saved (before edits made since).", ho.who)
	}
	fields := []askField{
		{kind: askNote, note: what},
		{label: T("Name"), kind: askText, text: name, check: func(s string) error {
			if strings.TrimSpace(s) == "" {
				return errors.New(T("a version has a name"))
			}
			return nil
		}},
		{label: T("To"), kind: askText, text: ho.who, placeholder: T("a producer, an editor, a contest…")},
		{label: T("Date"), kind: askText, text: day.Format("2006-01-02"), check: checkDate},
		{kind: askNote, note: draftsWhere(w)},
	}
	askerOf(f).askForm(askForm{title: T("Record as Sent Out"), ok: T("Record"), fields: fields}, func(fs []askField) {
		to := strings.TrimSpace(fs[2].text)
		recordHandOffIn(f, ho, strings.TrimSpace(fs[1].text), to, dateOf(fs[3].text), func(d versions.Version, err error) {
			if err != nil {
				showErrorIn(f, fmt.Errorf(T("could not record it as sent out: %v"), err))
				return
			}
			if to != "" {
				f.setStatus(T("“%s” recorded as sent out to %s", d.Name, to))
			} else {
				f.setStatus(T("“%s” recorded as sent out", d.Name))
			}
		})
	})
}
