// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// The AI settings' primary flow (Joop, 2026-12-29: "built-in meant
// quick local model download with proper recommendation; now
// settings window way too many boxes that can fail"): enable,
// the recommended local model for this machine, one Download & use
// button with progress, done. The provider boxes are advanced,
// collapsed under it. Nothing here blocks the window: the work
// runs in a goroutine, can be cancelled, and a stalled download
// gives up on its own (llm_local.go's stall watchdog).

// llmPrimaryAction is what the one button does now.
type llmPrimaryAction int

const (
	llmPrimaryDownloadUse llmPrimaryAction = iota // fetch model + runner, start, use
	llmPrimaryUse                                 // already downloaded: start and use
	llmPrimaryStop                                // running: stop it
	llmPrimaryUnavailable                         // web / unsupported: no local run
)

// llmPrimaryStateOf is the button's action from the facts, pure
// so the flow is tested without a window.
func llmPrimaryStateOf(supported, installed, running bool) llmPrimaryAction {
	switch {
	case !supported:
		return llmPrimaryUnavailable
	case running:
		return llmPrimaryStop
	case installed:
		return llmPrimaryUse
	default:
		return llmPrimaryDownloadUse
	}
}

// llmRecommendedModel is the catalogue model suggested for this
// machine, with the memory it was suggested from.
func llmRecommendedModel() (llmLocalModel, float64) {
	ram := llmLocalSystemRAMGB()
	m, _ := llmLocalModelByID(llmSuggestModel(ram))
	return m, ram
}

// primaryCard builds the recommended-model card and wires its
// button. The dialog keeps the widgets to refresh them.
func (s *llmSettingsDlg) primaryCard() fyne.CanvasObject {
	m, ram := llmRecommendedModel()
	s.localModel = m
	head := widget.NewLabelWithStyle(T("Recommended for this machine"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	s.localStatus = wrappedLabel("")
	s.localProgress = widget.NewProgressBar()
	s.localProgress.Hide()
	s.localButton = widget.NewButton("", s.localAction)
	s.localButton.Importance = widget.HighImportance
	s.localCancel = widget.NewButton(T("Cancel"), func() {
		if s.localStop != nil {
			s.localStop()
		}
	})
	s.localCancel.Hide()
	other := widget.NewButton(T("Other local models…"), func() { s.w.showLocalModels() })
	other.Importance = widget.LowImportance

	if inBrowser || !llmLocalSupported {
		s.localStatus.SetText(T("In the web version a model cannot be downloaded or run here. The Markov fallback below works as it is; for a model, run one on your own machine (Ollama or llama.cpp) and choose it under Advanced — text sent to a server on your machine stays on your machine."))
		s.localButton.Hide()
		other.Hide()
		return container.NewVBox(head, s.localStatus)
	}
	facts := T("%s · %.1f GB download · about %.1f GB of memory while running · licence: %s. It runs on this machine: your text stays here.",
		m.Name, float64(m.DownloadBytes)/1e9, m.RAMNeededGB, m.Licence)
	if ram > 0 {
		facts += " " + T("Suggested for this machine's %.0f GB of memory.", ram)
	}
	s.refreshPrimary()
	return container.NewVBox(head, wrappedLabel(facts), s.localStatus,
		s.localProgress, hbox(s.localButton, s.localCancel, other))
}

// refreshPrimary says where the recommended model stands and
// labels the one button for it.
func (s *llmSettingsDlg) refreshPrimary() {
	if s.localButton == nil || inBrowser || !llmLocalSupported {
		return
	}
	m := s.localModel
	running, runningID, _ := llmLocalShared.Status()
	running = running && runningID == m.ID
	switch llmPrimaryStateOf(true, llmLocalInstalled(m), running) {
	case llmPrimaryStop:
		s.localButton.SetText(T("Stop %s", m.Name))
		s.localStatus.SetText(T("%s is running on this machine and is the chosen provider. Ghost suggestions and New from a Writing Prompt use it.", m.Name))
	case llmPrimaryUse:
		s.localButton.SetText(T("Use %s", m.Name))
		s.localStatus.SetText(T("%s is downloaded. One press starts it and turns AI writing help on with it.", m.Name))
	default:
		s.localButton.SetText(T("Download & use %s", m.Name))
		s.localStatus.SetText(T("Nothing is downloaded until you press it. Then it starts and AI writing help turns on with it — no address, key or model name to fill in."))
	}
	if s.localBusy {
		s.localButton.Disable()
	} else {
		s.localButton.Enable()
	}
}

// localAction is the one button: download (if needed), fetch the
// runner (if needed), start, write the settings, done — or stop.
func (s *llmSettingsDlg) localAction() {
	m := s.localModel
	running, runningID, _ := llmLocalShared.Status()
	if running && runningID == m.ID {
		s.localBusy = true
		s.refreshPrimary()
		s.localStatus.SetText(T("Stopping %s…", m.Name))
		go func() {
			llmLocalShared.Stop()
			uiDo(func() {
				s.localBusy = false
				if !s.closed {
					s.refreshPrimary()
					s.localStatus.SetText(T("%s is stopped. The Markov fallback still suggests while you write.", m.Name))
				}
			})
		}()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.localStop = cancel
	s.localBusy = true
	s.localProgress.SetValue(0)
	s.localProgress.Show()
	s.localCancel.Show()
	s.refreshPrimary()
	s.localStatus.SetText(T("Setting up %s…", m.Name))
	progress := func(what string) llmProgressFunc {
		var last time.Time
		return func(done, total int64) {
			if total > 0 && done < total && time.Since(last) < 100*time.Millisecond {
				return
			}
			last = time.Now()
			uiDo(func() {
				if s.closed {
					return
				}
				if total > 0 {
					s.localProgress.SetValue(float64(done) / float64(total))
					s.localStatus.SetText(T("%s: %.1f of %.1f GB…", what, float64(done)/1e9, float64(total)/1e9))
				} else {
					s.localStatus.SetText(T("%s: %.1f GB so far…", what, float64(done)/1e9))
				}
			})
		}
	}
	go func() {
		var err error
		if !llmLocalInstalled(m) {
			_, _, err = llmDownloadModel(ctx, m, progress(T("Downloading %s", m.Name)))
		}
		var binary string
		if err == nil {
			binary, _, _, err = llmEnsureLlamaServer(ctx, progress(T("Downloading the program that runs it")))
		}
		if err == nil {
			uiDo(func() {
				if !s.closed {
					s.localStatus.SetText(T("Starting %s — loading the model can take a minute…", m.Name))
				}
			})
			err = llmLocalShared.Start(ctx, binary, m)
		}
		if err == nil {
			err = llmLocalUseInSettings(m)
		}
		uiDo(func() {
			s.localBusy = false
			s.localStop = nil
			s.localProgress.Hide()
			s.localCancel.Hide()
			if s.closed {
				return
			}
			switch {
			case errors.Is(err, context.Canceled):
				s.refreshPrimary()
				s.localStatus.SetText(T("Cancelled; nothing was changed."))
			case err != nil:
				s.refreshPrimary()
				s.localStatus.SetText(T("That did not work: %s. The Markov fallback still works; try again, or choose a provider under Advanced.", plainLLMError(err)))
			default:
				s.enabled.SetChecked(true)
				s.adoptLocalChoice(m)
				s.refreshPrimary()
				s.changed()
				s.w.setStatus(T("AI writing help is on: %s, on this machine", m.Name))
			}
		})
	}()
}

// plainLLMError trims a setup error to its plain cause for the
// card: the full error stays in the advanced dialog's messages.
func plainLLMError(err error) string {
	msg := err.Error()
	if len(msg) > 240 {
		msg = msg[:240] + "…"
	}
	return fmt.Sprint(msg)
}

// adoptLocalChoice puts the running local model into the advanced
// controls too, so Save keeps what Download & use set up.
func (s *llmSettingsDlg) adoptLocalChoice(m llmLocalModel) {
	s.filling = true
	for i, p := range s.presets {
		if p.Name == llmLocalProvider {
			s.provider.SetSelectedIndex(i)
			break
		}
	}
	s.base.SetText(llmLocalShared.BaseURL())
	s.model.SetText(m.ID)
	s.kept[llmLocalProvider] = m.ID
	s.filling = false
}
