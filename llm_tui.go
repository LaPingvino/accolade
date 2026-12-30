// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Local models and AI writing help in the terminal, the window's
// equal (Joop, 2026-12-30: they did not work in the TUI yet, and
// the VPS is headless; and one entry point, as in the window's
// settings): :ai-writing-help local is the list — recommended
// for this machine marked, downloaded and running said, Enter
// downloads and uses, uses, or stops — and its argument forms
// do the same from the ex line, with download progress (% and
// bytes) on the status line and :ai-writing-help local cancel to stop a
// download under way. :ai-writing-help says and sets the basics
// (on/off, the Markov fallback, ghost eagerness); a provider's
// address and key stay the window's, or the settings file's.
// Nothing here needs a window, and nothing downloads until asked.

// localModelChoices are :ai-writing-help local's arguments,
// completed on the ex line in window and terminal alike as part
// of aiSettingsChoices: one entry point, as in the settings.
func localModelChoices() []pageOpt {
	opts := []pageOpt{
		{"local list", TL("local list"), TL("The models, recommended marked; Enter downloads and uses")},
		{"local recommended", TL("local recommended"), TL("The model suggested for this machine")},
		{"local download", TL("local download [model]"), TL("Download a model (the recommended one without a name)")},
		{"local use", TL("local use [model]"), TL("Download if needed, start, and use it")},
		{"local stop", TL("local stop"), TL("Stop the running local model")},
		{"local cancel", TL("local cancel"), TL("Cancel the download under way")},
		{"local delete", TL("local delete [model]"), TL("Delete a downloaded model")},
		{"local refresh", TL("local refresh"), TL("Look the model list up online (metadata only)")},
	}
	for _, m := range llmAllLocalModels() {
		opts = append(opts,
			pageOpt{"local use " + m.ID, TL("local use") + " " + m.ID, m.Name},
			pageOpt{"local download " + m.ID, TL("local download") + " " + m.ID, m.Name},
			pageOpt{"local delete " + m.ID, TL("local delete") + " " + m.ID, m.Name},
		)
	}
	return opts
}

// aiSettingsChoices are :ai-writing-help's arguments.
func aiSettingsChoices(*docFile) []pageOpt {
	opts := []pageOpt{
		{"on", TL("on"), TL("AI writing help on")},
		{"off", TL("off"), TL("AI writing help off")},
		{"markov on", TL("markov on"), TL("Markov fallback on (built in, on this machine)")},
		{"markov off", TL("markov off"), TL("Markov fallback off")},
		{"ghost eager", TL("ghost eager"), TL("Ghost suggestions eagerly")},
		{"ghost subtle", TL("ghost subtle"), TL("Ghost suggestions at word boundaries")},
		{"ghost off", TL("ghost off"), TL("No ghost suggestions")},
	}
	return append(opts, localModelChoices()...)
}

// localModelNamed is the model an argument names, or the
// recommended one when it names none.
func localModelNamed(arg, docLang string) (llmLocalModel, error) {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		m, _, _ := llmRecommendedModelFor(docLang)
		return m, nil
	}
	for _, m := range llmAllLocalModels() {
		if strings.EqualFold(m.ID, arg) || strings.EqualFold(m.Name, arg) {
			return m, nil
		}
	}
	return llmLocalModel{}, fmt.Errorf(T("No local model %q: :ai-writing-help local lists them"), arg)
}

// localModelsArg is :ai-writing-help local in the terminal.
func (t *tuiSession) localModelsArg(arg string) error {
	if inBrowser || !llmLocalSupported {
		t.setStatus(T("A model cannot be downloaded or run in the web version. The Markov fallback works as it is; for a model, run one on your own machine and choose it in AI Writing Help."))
		return nil
	}
	arg = strings.TrimSpace(arg)
	verb, rest, _ := strings.Cut(arg, " ")
	switch verb {
	case "", "list":
		t.showLocalModelsList()
		return nil
	case "refresh":
		t.setStatus(T("Looking up models online — metadata only, nothing is downloaded…"))
		go func() {
			n, err := llmLookupModels(context.Background())
			t.uiRun(func() {
				if err != nil {
					t.setStatus(T("The online lookup did not work: %s. The built-in list stands.", plainLLMError(err)))
				} else {
					t.setStatus(T("Model list updated online (%d found), sorted by best fit for this machine. Nothing was downloaded. :ai-writing-help local lists them.", n))
				}
			})
		}()
		return nil
	case "recommended":
		m, ram, reasons := llmRecommendedModelFor(t.docLanguage)
		state := T("not downloaded")
		if llmLocalInstalled(m) {
			state = T("downloaded")
		}
		if running, id, _ := llmLocalShared.Status(); running && id == m.ID {
			state = T("running")
		}
		facts := T("Recommended for this machine: %s (%s) · %s download · about %.1f GB of memory while running · licence: %s · %s. :ai-writing-help local use downloads and uses it; it runs here, your text stays here.",
			m.Name, m.ID, llmBytesText(m.DownloadBytes), m.RAMNeededGB, m.Licence, state)
		if ram > 0 {
			facts += " " + T("Suggested for this machine's %.0f GB of memory.", ram)
		}
		if len(reasons) > 0 {
			facts += " " + T("Why this one: %s.", strings.Join(reasons, "; "))
		}
		t.setStatus(facts)
		return nil
	case "cancel":
		if t.localStop == nil {
			t.setStatus(T("No download is under way."))
			return nil
		}
		t.localStop()
		t.setStatus(T("Cancelling the download…"))
		return nil
	case "stop":
		return t.stopLocalModel()
	case "download", "use", "delete":
		m, err := localModelNamed(rest, t.docLanguage)
		if err != nil {
			return err
		}
		switch verb {
		case "download":
			return t.downloadLocalModel(m, false)
		case "use":
			return t.downloadLocalModel(m, true)
		default:
			if err := llmLocalDeleteModel(m); err != nil {
				return err
			}
			t.setStatus(T("%s is deleted. It can be downloaded again with :ai-writing-help local download %s.", m.Name, m.ID))
			return nil
		}
	}
	return fmt.Errorf(T("Unknown :ai-writing-help local argument %q: list, recommended, refresh, download, use, stop, cancel, delete"), arg)
}

// showLocalModelsList is :ai-writing-help local with no argument: the
// catalogue as a list, Enter doing the next step for that model.
func (t *tuiSession) showLocalModelsList() {
	ranked := llmRankedLocalModels(t.docLanguage)
	recommended := ranked[0].Model
	running, runningID, _ := llmLocalShared.Status()
	var rows []tuiRow
	for _, r := range ranked {
		m := r.Model
		marks := []string{}
		if m.ID == recommended.ID {
			marks = append(marks, T("recommended for this machine"))
		}
		installed := llmLocalInstalled(m)
		if installed {
			marks = append(marks, T("downloaded"))
		}
		isRunning := running && runningID == m.ID
		if isRunning {
			marks = append(marks, T("running"))
		}
		next := T("Enter: download & use")
		if isRunning {
			next = T("Enter: stop")
		} else if installed {
			next = T("Enter: use")
		}
		text := fmt.Sprintf(T("%s (%s) · %s · licence: %s"), m.Name, m.ID, llmBytesText(m.DownloadBytes), m.Licence)
		if len(marks) > 0 {
			text += " — " + strings.Join(marks, ", ")
		}
		text += " · " + next
		rows = append(rows, tuiRow{text: text, act: func() {
			t.list = nil
			if isRunning {
				_ = t.stopLocalModel()
			} else {
				_ = t.downloadLocalModel(m, true)
			}
		}})
	}
	t.showList(&tuiList{
		title: T("Local Models, best fit first"),
		rows:  rows,
		keys:  T("Enter: download & use, use, or stop · :ai-writing-help local cancel stops a download"),
	})
}

// downloadLocalModel downloads m (progress on the status line,
// :ai-writing-help local cancel stops it), and with use also fetches the
// runner, starts the model and turns AI writing help on with
// it — the primary card's flow, in the terminal.
func (t *tuiSession) downloadLocalModel(m llmLocalModel, use bool) error {
	if t.localBusy {
		return errors.New(T("A download is already under way: :ai-writing-help local cancel stops it"))
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.localStop = cancel
	t.localBusy = true
	progress := func(what string) llmProgressFunc {
		var last time.Time
		return func(done, total int64) {
			if total > 0 && done < total && time.Since(last) < 200*time.Millisecond {
				return
			}
			last = time.Now()
			t.uiRun(func() { t.setStatus(llmProgressText(what, done, total)) })
		}
	}
	if llmLocalInstalled(m) && !use {
		t.localBusy, t.localStop = false, nil
		cancel()
		t.setStatus(T("%s is already downloaded. :ai-writing-help local use %s starts it.", m.Name, m.ID))
		return nil
	}
	t.setStatus(T("Downloading %s (%s, licence: %s)… :ai-writing-help local cancel stops it.",
		m.Name, llmBytesText(m.DownloadBytes), m.Licence))
	go func() {
		var err error
		if !llmLocalInstalled(m) {
			_, _, err = llmDownloadModel(ctx, m, progress(T("Downloading %s", m.Name)))
		}
		var binary string
		if err == nil && use {
			binary, _, _, err = llmEnsureLlamaServer(ctx, progress(T("Downloading the program that runs it")))
		}
		if err == nil && use {
			t.uiRun(func() {
				t.setStatus(T("Starting %s — loading the model can take a minute…", m.Name))
			})
			err = llmLocalShared.Start(ctx, binary, m)
		}
		if err == nil && use {
			err = llmLocalUseInSettings(m)
		}
		if err == nil && use {
			llmProbeLocalIfUnknown(ctx, m) // a lookup-found model: instruct, base, or unusable
		}
		t.uiRun(func() {
			t.localBusy, t.localStop = false, nil
			switch {
			case errors.Is(err, context.Canceled):
				t.setStatus(T("Download cancelled; nothing was kept."))
			case err != nil:
				t.setStatus(T("That did not work: %s. The Markov fallback still works.", plainLLMError(err)))
			case use:
				t.setStatus(T("AI writing help is on: %s, on this machine. Ghost suggestions use it; :ai-writing-help local stop ends it.", m.Name))
			default:
				t.setStatus(T("%s is downloaded. :ai-writing-help local use %s starts it and turns AI writing help on.", m.Name, m.ID))
			}
		})
	}()
	return nil
}

// stopLocalModel stops the running local model, if any.
func (t *tuiSession) stopLocalModel() error {
	running, id, _ := llmLocalShared.Status()
	if !running {
		t.setStatus(T("No local model is running."))
		return nil
	}
	name := id
	if m, ok := llmLocalModelByIDAll(id); ok {
		name = m.Name
	}
	t.setStatus(T("Stopping %s…", name))
	go func() {
		llmLocalShared.Stop()
		t.uiRun(func() {
			t.setStatus(T("%s is stopped. The Markov fallback still suggests while you write.", name))
		})
	}()
	return nil
}

// aiSettingsArg is :ai-writing-help in the terminal: no argument
// says the state, the argument forms set the basics.
func (t *tuiSession) aiSettingsArg(arg string) error {
	s := GetSettings()
	arg = strings.TrimSpace(arg)
	if arg == "local" || strings.HasPrefix(arg, "local ") {
		return t.localModelsArg(strings.TrimSpace(strings.TrimPrefix(arg, "local")))
	}
	switch arg {
	case "":
		cfg := llmConfigFrom(s)
		provider := cfg.Provider
		if provider == "" {
			provider = T("none chosen")
		}
		local := T("no local model running")
		if running, id, _ := llmLocalShared.Status(); running {
			local = T("local model %s running", id)
		}
		t.setStatus(T("AI writing help %s, provider %s, model %s, Markov fallback %s, ghost %s; %s. :ai-writing-help on|off|markov on|off|ghost eager|subtle|off; :ai-writing-help local for a model on this machine.",
			spellOnOff(cfg.Enabled), provider, cfg.Model, spellOnOff(cfg.Markov), cfg.Ghost, local))
		return nil
	case "on", "off":
		s.SetBoolean(llmEnabledPref, arg == "on")
	case "markov on", "markov off":
		s.SetBoolean(llmMarkovPref, strings.HasSuffix(arg, " on"))
	case "ghost eager", "ghost subtle", "ghost off":
		s.SetString(llmGhostPref, strings.TrimPrefix(arg, "ghost "))
	default:
		return fmt.Errorf(T("Unknown AI writing help setting %q: on, off, markov on|off, ghost eager|subtle|off, local …"), arg)
	}
	_ = s.Save()
	t.setStatus(T("AI writing help settings saved."))
	return nil
}
