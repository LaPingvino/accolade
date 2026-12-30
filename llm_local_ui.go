// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// The local-models dialog (llm_local.go is the machinery): pick
// a model, download it, use it — each step the writer's click,
// with sizes and licences shown before anything is fetched, and
// progress while it is. Nothing downloads by opening this.

// llmLocalDlg is the dialog and its state while it is open.
type llmLocalDlg struct {
	w        *MainWindow
	d        *dialog.CustomDialog
	rows     *fyne.Container
	status   *bidiLabel
	progress *widget.ProgressBar
	cancel   *widget.Button

	ramGB     float64
	suggested string
	busy      bool
	stop      context.CancelFunc // cancels the download/start under way
	closed    bool
}

// showLocalModels opens the local-models dialog. Suggested
// command: app.localModels, beside app.llmSettings.
func (w *MainWindow) showLocalModels() {
	if inBrowser || !llmLocalSupported {
		showInfoDialog(T("Local Models"), T("Accolade cannot download or run a model in the web version: a browser tab has no program to start. On the desktop version this dialog sets one up for you. Here, run a model server on your own machine (Ollama or llama.cpp) and choose it in the AI writing help settings — text sent to a server on your machine stays on your machine."), w.fyneWindow)
		return
	}
	s := &llmLocalDlg{w: w, ramGB: llmLocalSystemRAMGB()}
	s.suggested = llmSuggestModel(s.ramGB)

	intro := wrappedLabel(T("Run a small language model on this machine, for ghost suggestions and New from a Writing Prompt. Nothing is downloaded until you press Download, and text sent to a model running here stays here. Completion does not need much power: the suggested model fits this machine with room to spare, and you can pick another."))
	system := wrappedLabel(s.systemLine())
	system.Importance = widget.LowImportance
	s.rows = container.NewVBox()
	s.status = wrappedLabel("")
	s.progress = widget.NewProgressBar()
	s.progress.Hide()
	s.cancel = widget.NewButton(T("Cancel download"), func() {
		if s.stop != nil {
			s.stop()
		}
	})
	s.cancel.Hide()

	body := container.NewVScroll(container.NewVBox(
		intro, system, s.rows, s.progress, hbox(s.cancel), s.status,
	))
	closeBtn := widget.NewButton(T("Close"), func() { s.close() })
	s.d = dialog.NewCustomWithoutButtons(T("Local Models"),
		border(nil, w.dialogButtons(closeBtn), nil, nil, body), w.fyneWindow)
	s.d.Resize(fitDialog(w.fyneWindow, 640, 760))
	s.d.SetOnEscape(s.close)
	s.d.SetOnClosed(s.close)
	s.refresh()
	showDialogSized(s.w.fyneWindow, s.d, 640, 760)
}

func (s *llmLocalDlg) systemLine() string {
	name := s.suggested
	if m, ok := llmLocalModelByID(s.suggested); ok {
		name = m.Name
	}
	if s.ramGB > 0 {
		return T("This machine: %.0f GB of memory, %d processors. Suggested: %s.", s.ramGB, llmLocalCPUs(), name)
	}
	return T("This machine: memory could not be read, %d processors. Suggested: %s.", llmLocalCPUs(), name)
}

func (s *llmLocalDlg) close() {
	s.closed = true
	if s.stop != nil {
		s.stop() // a download stops; a running server keeps running
	}
	s.d.Hide()
}

// refresh rebuilds the model rows and the server line from what
// is on disk and running now.
func (s *llmLocalDlg) refresh() {
	running, runningID, base := llmLocalShared.Status()
	var objs []fyne.CanvasObject
	for _, m := range llmLocalModels {
		objs = append(objs, s.row(m, running && runningID == m.ID))
	}
	s.rows.Objects = objs
	s.rows.Refresh()
	// the status line belongs to the last action; only fill it
	// when it has nothing to say yet (first opening)
	if s.status.Text == "" {
		if running {
			name := runningID
			if m, ok := llmLocalModelByID(runningID); ok {
				name = m.Name
			}
			s.say(T("%s is running at %s. Closing this dialog leaves it running; Stop ends it.", name, base))
		} else {
			s.say(T("No local model is running."))
		}
	}
}

func (s *llmLocalDlg) row(m llmLocalModel, running bool) fyne.CanvasObject {
	marks := []string{}
	if m.ID == s.suggested {
		marks = append(marks, T("suggested for this machine"))
	}
	installed := llmLocalInstalled(m)
	if installed {
		marks = append(marks, T("downloaded"))
	}
	if running {
		marks = append(marks, T("running"))
	}
	title := m.Name
	if len(marks) > 0 {
		title += " — " + strings.Join(marks, ", ")
	}
	head := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	facts := wrappedLabel(T("%s parameters · %.1f GB download · about %.1f GB of memory while running · licence: %s",
		m.Params, float64(m.DownloadBytes)/1e9, m.RAMNeededGB, m.Licence))
	blurb := wrappedLabel(T(m.Blurb))
	blurb.Importance = widget.LowImportance

	var buttons []fyne.CanvasObject
	add := func(label string, fn func()) {
		b := widget.NewButton(label, fn)
		if s.busy {
			b.Disable()
		}
		buttons = append(buttons, b)
	}
	if !installed {
		add(T("Download"), func() { s.download(m) })
	} else {
		if running {
			add(T("Stop"), func() { s.stopServer(m) })
		} else {
			add(T("Use"), func() { s.use(m) })
		}
		add(T("Delete"), func() { s.delete(m, running) })
	}
	return container.NewVBox(head, facts, blurb, hbox(buttons...), widget.NewSeparator())
}

func (s *llmLocalDlg) say(text string) {
	s.status.Importance = widget.MediumImportance
	s.status.SetText(text)
}

func (s *llmLocalDlg) sayBad(text string) {
	s.status.Importance = widget.DangerImportance
	s.status.SetText(text)
}

// begin starts an operation: buttons off, progress and Cancel
// on, and a context the Cancel button (or closing) stops.
func (s *llmLocalDlg) begin(what string) context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	s.stop = cancel
	s.busy = true
	s.progress.SetValue(0)
	s.progress.Show()
	s.cancel.Show()
	s.say(what)
	s.refresh()
	return ctx
}

func (s *llmLocalDlg) end() {
	s.busy = false
	s.stop = nil
	s.progress.Hide()
	s.cancel.Hide()
	s.refresh()
}

// onProgress is the download progress callback, onto the UI,
// throttled: a fast download reports every 256 KB, the dialog
// needs it at most every 100 ms (the last report always lands).
func (s *llmLocalDlg) onProgress(what string) llmProgressFunc {
	var last time.Time
	return func(done, total int64) {
		if total <= 0 || done < total {
			if time.Since(last) < 100*time.Millisecond {
				return
			}
		}
		last = time.Now()
		uiDo(func() {
			if s.closed {
				return
			}
			if total > 0 {
				s.progress.SetValue(float64(done) / float64(total))
				s.say(T("%s: %.1f of %.1f GB…", what, float64(done)/1e9, float64(total)/1e9))
			} else {
				s.say(T("%s: %.1f GB so far…", what, float64(done)/1e9))
			}
		})
	}
}

func (s *llmLocalDlg) download(m llmLocalModel) {
	ctx := s.begin(T("Downloading %s (%.1f GB) from Hugging Face…", m.Name, float64(m.DownloadBytes)/1e9))
	go func() {
		verified, hashErr, err := llmDownloadModel(ctx, m, s.onProgress(T("Downloading %s", m.Name)))
		uiDo(func() {
			if s.closed {
				return
			}
			s.end()
			switch {
			case errors.Is(err, context.Canceled):
				s.say(T("Download cancelled; nothing was kept."))
			case err != nil:
				s.sayBad(T("Downloading %s failed: %s", m.Name, err.Error()))
			case verified:
				s.say(T("%s is downloaded and matches Hugging Face's published SHA-256. Press Use to run it.", m.Name))
			default:
				s.say(T("%s is downloaded, but it could not be checked against a published SHA-256 (%s). Press Use to run it.", m.Name, fmt.Sprint(hashErr)))
			}
			s.refresh()
		})
	}()
}

// use is the whole setup on one explicit click: fetch
// llama.cpp's server if none is at hand (saying so), start it
// with this model, and write the settings to use it.
func (s *llmLocalDlg) use(m llmLocalModel) {
	ctx := s.begin(T("Starting %s…", m.Name))
	go func() {
		binary, verified, downloaded, err := llmEnsureLlamaServer(ctx, s.onProgress(T("Downloading llama.cpp, the program that runs the model")))
		var note string
		if err == nil && downloaded && verified {
			note = T("llama.cpp was downloaded and matches GitHub's published SHA-256. ")
		} else if err == nil && downloaded {
			note = T("llama.cpp was downloaded; GitHub published no SHA-256 to check it against. ")
		}
		if err == nil {
			uiDo(func() {
				if !s.closed {
					s.say(T("%sStarting %s — loading the model can take a minute…", note, m.Name))
				}
			})
			err = llmLocalShared.Start(ctx, binary, m)
		}
		if err == nil {
			err = llmLocalUseInSettings(m)
		}
		uiDo(func() {
			if s.closed {
				return
			}
			s.end()
			switch {
			case errors.Is(err, context.Canceled):
				s.say(T("Cancelled; no local model was started."))
			case err != nil:
				s.sayBad(T("Starting %s failed: %s", m.Name, err.Error()))
			default:
				s.say(T("%s%s is running at %s and is now the chosen provider, turned on. Ghost suggestions and New from a Writing Prompt will use it.", note, m.Name, llmLocalShared.BaseURL()))
			}
			s.refresh()
		})
	}()
}

func (s *llmLocalDlg) stopServer(m llmLocalModel) {
	s.busy = true
	s.say(T("Stopping %s…", m.Name))
	s.refresh()
	go func() {
		llmLocalShared.Stop()
		uiDo(func() {
			if s.closed {
				return
			}
			s.busy = false
			s.say(T("%s is stopped. The settings still point at it; start it again here, or choose another provider in the AI writing help settings.", m.Name))
			s.refresh()
		})
	}()
}

func (s *llmLocalDlg) delete(m llmLocalModel, running bool) {
	what := T("Delete the downloaded %s (%.1f GB)? It can be downloaded again.", m.Name, float64(m.DownloadBytes)/1e9)
	if running {
		what = T("%s is running. Stop it and delete the downloaded file (%.1f GB)? It can be downloaded again.", m.Name, float64(m.DownloadBytes)/1e9)
	}
	showConfirmDialog(T("Delete Local Model"), what, func(ok bool) {
		if !ok {
			return
		}
		s.busy = true
		s.refresh()
		go func() {
			if running {
				llmLocalShared.Stop()
			}
			err := llmLocalDeleteModel(m)
			uiDo(func() {
				if s.closed {
					return
				}
				s.busy = false
				if err != nil {
					s.sayBad(T("Deleting %s failed: %s", m.Name, err.Error()))
				} else {
					s.say(T("%s is deleted.", m.Name))
				}
				s.refresh()
			})
		}()
	}, s.w.fyneWindow)
}
