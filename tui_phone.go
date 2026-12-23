// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

// Receive from Phone and Send to Phone in a terminal (accolade --tui
// --kiosk): the window's Quick Share (phone_transfer.go) with a list in
// place of its dialogs. The line under the list's title says how far it
// is; the network's callbacks come on goroutines of their own and reach
// the list through the terminal's loop (uiRun, tui_collab.go).

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/LaPingvino/quickshare"
)

// receiveFromPhone makes this machine visible to phones until a transfer
// is done or the list is closed (Stop, or Escape); each offer is asked
// about with its PIN, and a received script is opened.
func (t *tuiSession) receiveFromPhone() error {
	dir := phoneInbox()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	status := fmt.Sprintf(T("Visible to phones as “%s”. On the phone, share a file and choose Quick Share."), phoneName())
	l := &tuiList{title: T("Receive from Phone"), say: func() string { return status }}
	l.rows = []tuiRow{
		{text: fmt.Sprintf(T("Files are saved in %s."), dir)},
		{text: T("Stop"), act: cancel},
	}
	l.esc = cancel
	shown := func() bool { return t.list == l }

	r := &quickshare.Receiver{
		Name: phoneName(),
		Dir:  dir,
		Logf: log.Printf,
		Accept: func(o *quickshare.Offer) bool {
			reply := make(chan bool, 1)
			t.uiRun(func() {
				back := shown() // the list again after the answer, if it was up
				tuiAsker{t}.askYesNo(fmt.Sprintf(T("Accept from %s?"), o.From), offerText(o), T("Accept"), T("Decline"), false, func(a answer) {
					reply <- a == answerYes
					if back && ctx.Err() == nil {
						t.showList(l)
					}
				})
			})
			select {
			case ok := <-reply:
				return ok
			case <-ctx.Done():
				return false
			}
		},
		Done: func(rc *quickshare.Received) {
			t.uiRun(func() {
				cancel() // one transfer, then this machine is no longer visible
				if shown() {
					t.list = nil
				}
				var names []string
				for _, f := range rc.Files {
					names = append(names, filepath.Base(f.Path))
				}
				t.setStatus(fmt.Sprintf(T("Received from %s: %s"), rc.From, strings.Join(names, ", ")))
				for _, f := range rc.Files {
					if opensAsScript(f.Path) {
						if err := t.openArg(f.Path); err != nil {
							t.setStatus(err.Error())
						}
						break
					}
				}
			})
		},
	}
	t.showList(l)
	go func() {
		if err := phoneServe(ctx, r); err != nil {
			t.uiRun(func() {
				cancel()
				if shown() {
					t.list = nil
				}
				t.setStatus(err.Error())
			})
		}
	}()
	return nil
}

// sendToPhone looks for phones visible to Quick Share, lists them as
// they are found, and sends the script as it is on screen (unsaved
// changes too) to the one chosen with Enter. Escape stops looking, or the
// sending.
func (t *tuiSession) sendToPhone() error {
	path, cleanup, err := phoneCopyOf(t.currentFile, t.markdown, t.ed.Text())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	var chosen atomic.Bool // set on the terminal's loop, read by the search too
	status := T("Looking for phones… On the phone, open Quick Share so it can receive (visible to everyone).")
	l := &tuiList{title: T("Send to Phone"), say: func() string { return status }}
	l.esc = func() {
		cancel()
		if !chosen.Load() { // a sending under way removes the copy when it ends
			cleanup()
		}
	}
	shown := func() bool { return t.list == l }
	// ends closes the list with what happened on the status line
	ends := func(said string) {
		if shown() {
			t.list = nil
		}
		t.setStatus(said)
	}

	send := func(dev quickshare.Device) {
		if chosen.Swap(true) {
			return
		}
		status = fmt.Sprintf(T("Connecting to %s…"), dev.Name)
		l.rows = []tuiRow{{text: T("Cancel"), act: l.esc}}
		l.at = 0
		t.showList(l) // Enter closed it
		s := &quickshare.Sender{
			Name: phoneName(),
			Logf: log.Printf,
			PIN: func(pin string) {
				t.uiRun(func() { status = fmt.Sprintf(T("PIN %s: accept on the phone."), pin) })
			},
			Progress: func(sent, total int64) {
				t.uiRun(func() { status = fmt.Sprintf(T("Sending… %s of %s"), byteSize(sent), byteSize(total)) })
			},
		}
		go func() {
			err := phoneSend(ctx, s, dev, path)
			cleanup()
			t.uiRun(func() {
				switch {
				case ctx.Err() != nil: // stopped here
				case err == quickshare.ErrRejected:
					ends(fmt.Sprintf(T("%s declined the script."), dev.Name))
				case err != nil:
					ends(fmt.Sprintf(T("Could not send to %s: %v"), dev.Name, err))
				default:
					ends(fmt.Sprintf(T("Sent %s to %s"), filepath.Base(path), dev.Name))
				}
				cancel()
			})
		}()
	}

	t.showList(l)
	go func() { // look again every few seconds until one is chosen
		for ctx.Err() == nil && !chosen.Load() {
			found, err := phoneDiscover(ctx, 3*time.Second)
			if err != nil {
				log.Printf("Send to Phone: %v", err)
				select { // not at once again: the network may be down a while
				case <-ctx.Done():
				case <-time.After(3 * time.Second):
				}
				continue
			}
			if ctx.Err() != nil || chosen.Load() {
				continue
			}
			t.uiRun(func() {
				if chosen.Load() || ctx.Err() != nil {
					return
				}
				if !shown() { // the list gone another way (another list over it): stop looking
					l.esc()
					return
				}
				rows := []tuiRow{{text: T("(empty)")}} // none in sight yet (showList's word)
				if len(found) > 0 {
					rows = nil
				}
				for _, dev := range found {
					rows = append(rows, tuiRow{text: dev.Name, act: func() { send(dev) }})
				}
				l.rows = rows
				l.at = min(l.at, max(len(rows)-1, 0))
				if len(found) > 0 {
					status = T("Choose the phone to send the script to.")
				}
			})
		}
	}()
	return nil
}
