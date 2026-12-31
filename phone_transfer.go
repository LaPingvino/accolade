// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

// Scripts in and out through a phone, with Google's Quick Share
// (github.com/LaPingvino/quickshare): Receive from Phone makes this
// machine visible to phones on the network and saves what they send;
// Send to Phone sends the script as it is on screen. In front in kiosk
// mode, where no desktop gives a way to move files (kiosk.go); elsewhere
// in the tray (tray.go) and behind the File tab's ⋯.

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/LaPingvino/quickshare"
)

// The network side, swapped for stand-ins by the tests (testmain_test.go):
// a dialog the keyboard audit opens must not look for phones or answer them.
var (
	phoneDiscover = quickshare.Discover
	phoneServe    = func(ctx context.Context, r *quickshare.Receiver) error { return r.Serve(ctx) }
	phoneSend     = func(ctx context.Context, s *quickshare.Sender, dev quickshare.Device, path string) error {
		return s.Send(ctx, dev, path)
	}
)

// phoneName is how this machine shows on a phone.
func phoneName() string { return "Accolade" }

// phoneInbox is where files from a phone are saved: "From phone" in the
// documents folder.
func phoneInbox() string {
	return filepath.Join(documentsDir(), T("From phone"))
}

// documentsDir is the user's documents folder: XDG_DOCUMENTS_DIR from
// ~/.config/user-dirs.dirs (it has the language's name, Documentos say),
// else ~/Documents.
func documentsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	if b, err := os.ReadFile(filepath.Join(config, "user-dirs.dirs")); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if v, ok := strings.CutPrefix(strings.TrimSpace(line), "XDG_DOCUMENTS_DIR="); ok {
				v = strings.Trim(v, `"`)
				v = strings.Replace(v, "$HOME", home, 1)
				if filepath.IsAbs(v) && v != home {
					return v
				}
			}
		}
	}
	return filepath.Join(home, "Documents")
}

// ReceiveFromPhone makes this machine visible to phones until a transfer
// is done or the dialog is closed, asks about each offer (with the PIN the
// phone shows too) and opens a received script.
func (w *MainWindow) ReceiveFromPhone() {
	dir := phoneInbox()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	status := widget.NewLabel(fmt.Sprintf(T("Visible to phones as “%s”. On the phone, share a file and choose Quick Share."), phoneName()))
	status.Wrapping = fyne.TextWrapWord
	where := widget.NewLabel(fmt.Sprintf(T("Files are saved in %s."), dir))
	where.Wrapping = fyne.TextWrapWord
	d := dialog.NewCustom(T("Receive from Phone"), T("Stop"), container.NewVBox(status, where), w.fyneWindow)
	d.SetOnClosed(cancel)
	showDialogWide(w.fyneWindow, d, 460)

	r := &quickshare.Receiver{
		Name: phoneName(),
		Dir:  dir,
		Logf: log.Printf,
		Accept: func(o *quickshare.Offer) bool {
			answer := make(chan bool, 1)
			uiDo(func() {
				showConfirmDialog(fmt.Sprintf(T("Accept from %s?"), o.From), offerText(o), func(ok bool) { answer <- ok }, w.fyneWindow)
			})
			select {
			case ok := <-answer:
				return ok
			case <-ctx.Done():
				return false
			}
		},
		Done: func(rc *quickshare.Received) {
			uiDo(func() {
				d.Hide() // one transfer, then this machine is no longer visible
				var names []string
				for _, f := range rc.Files {
					names = append(names, filepath.Base(f.Path))
				}
				w.setStatus(fmt.Sprintf(T("Received from %s: %s"), rc.From, strings.Join(names, ", ")))
				for _, f := range rc.Files {
					if opensAsScript(f.Path) {
						w.openPath(f.Path)
						break
					}
				}
			})
		},
	}
	go func() {
		if err := phoneServe(ctx, r); err != nil {
			uiDo(func() {
				d.Hide()
				showErrorDialog(err, w.fyneWindow)
			})
		}
	}()
}

// offerText is what a phone wants to send, and the PIN to compare.
func offerText(o *quickshare.Offer) string {
	var b strings.Builder
	fmt.Fprintf(&b, T("PIN %s (the phone shows the same)"), o.PIN)
	b.WriteString("\n")
	for _, f := range o.Files {
		fmt.Fprintf(&b, "\n%s (%s)", f.Name, byteSize(f.Size))
	}
	for _, t := range o.Texts {
		fmt.Fprintf(&b, "\n%s", t.Title)
	}
	return b.String()
}

// opensAsScript: a received file Accolade opens as a script or document.
func opensAsScript(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".fountain", ".spmd", ".accolade", ".highland", ".textbundle", ".textpack",
		".fdx", ".fadein", ".celtx", ".trelby", ".kitsp", ".osf", ".lex", ".pdf", ".md", ".markdown", ".txt":
		return true
	}
	return false
}

// SendToPhone looks for phones that are visible to Quick Share, and sends
// the script as it is on screen (unsaved changes too) to the one chosen.
func (w *MainWindow) SendToPhone() {
	path, cleanup, err := w.phoneCopy()
	if err != nil {
		showErrorDialog(err, w.fyneWindow)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	var chosen atomic.Bool
	var devices []quickshare.Device // touched on the UI goroutine only

	status := widget.NewLabel(T("Looking for phones… On the phone, open Quick Share so it can receive (visible to everyone)."))
	status.Wrapping = fyne.TextWrapWord
	list := widget.NewList(
		func() int { return len(devices) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(i widget.ListItemID, o fyne.CanvasObject) { o.(*widget.Label).SetText(devices[i].Name) },
	)
	d := dialog.NewCustom(T("Send to Phone"), T("Cancel"), container.NewBorder(status, nil, nil, nil, list), w.fyneWindow)
	d.SetOnClosed(func() {
		cancel()
		cleanup()
	})
	d.Resize(fitDialog(w.fyneWindow, 460, 320))

	list.OnSelected = func(i widget.ListItemID) {
		if chosen.Swap(true) {
			return
		}
		dev := devices[i]
		status.SetText(fmt.Sprintf(T("Connecting to %s…"), dev.Name))
		s := &quickshare.Sender{
			Name: phoneName(),
			Logf: log.Printf,
			PIN: func(pin string) {
				uiDo(func() { status.SetText(fmt.Sprintf(T("PIN %s: accept on the phone."), pin)) })
			},
			Progress: func(sent, total int64) {
				uiDo(func() { status.SetText(fmt.Sprintf(T("Sending… %s of %s"), byteSize(sent), byteSize(total))) })
			},
		}
		go func() {
			err := phoneSend(ctx, s, dev, path)
			uiDo(func() {
				switch {
				case ctx.Err() != nil:
				case err == quickshare.ErrRejected:
					status.SetText(fmt.Sprintf(T("%s declined the script."), dev.Name))
				case err != nil:
					status.SetText(fmt.Sprintf(T("Could not send to %s: %v"), dev.Name, err))
				default:
					d.Hide()
					w.setStatus(fmt.Sprintf(T("Sent %s to %s"), filepath.Base(path), dev.Name))
				}
			})
		}()
	}
	d.Show()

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
			uiDo(func() {
				// the dialog gone without its OnClosed (the window closed
				// under it): stop looking
				if fyne.CurrentApp().Driver().CanvasForObject(list) == nil {
					cancel()
					return
				}
				if chosen.Load() {
					return
				}
				devices = found
				list.Refresh()
				if len(found) > 0 {
					status.SetText(T("Choose the phone to send the script to."))
				}
			})
		}
	}()
}

// phoneCopy writes the script as it is on screen to a file of its own
// (named like the script) for sending; cleanup removes it.
func (w *MainWindow) phoneCopy() (path string, cleanup func(), err error) {
	return phoneCopyOf(w.currentFile, w.markdown, w.textEditor.Text())
}

// phoneCopyOf writes text to a file of its own for sending, named like
// the script's file (current) with Fountain's or Markdown's extension;
// cleanup removes it. The window's and the terminal's (tui_phone.go).
func phoneCopyOf(current string, markdown bool, text string) (path string, cleanup func(), err error) {
	name := "Script"
	if current != "" {
		base := filepath.Base(current)
		name = strings.TrimSuffix(base, filepath.Ext(base))
	}
	ext := ".fountain"
	if markdown {
		ext = ".md"
	}
	dir, err := os.MkdirTemp("", "accolade-phone-")
	if err != nil {
		return "", nil, err
	}
	path = filepath.Join(dir, name+ext)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	return path, func() { os.RemoveAll(dir) }, nil
}
