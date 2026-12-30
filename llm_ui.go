// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The AI writing help's window side (llm.go is the client, llm_ghost.go
// the suggestions while writing): its settings dialog, where the writer
// turns it on and chooses a provider, and New from a Writing Prompt, which asks
// the chosen model for an outline and a first scene and starts a script
// from them. Nothing here runs until the writer asks: the settings
// dialog's Test and Fetch buttons ask the provider what it offers (no
// script text), New from a Writing Prompt sends what was typed in it, and the
// ghost text is llm_ghost.go's. The API key never goes in settings.json:
// llmKeyGet/Set/Delete keep it apart, and the dialog says where.

// llmGhostOptions are the ghost text's ways, as the dialog lists them;
// llmGhostValues are what the setting holds, in the same order.
var llmGhostOptions = []string{TL("Off"), TL("Eager"), TL("Subtle")}
var llmGhostValues = []string{"off", "eager", "subtle"}

// llmGhostIndex is value's place in llmGhostOptions (Eager, the
// setting's default, for a value not known).
func llmGhostIndex(value string) int {
	for i, v := range llmGhostValues {
		if strings.EqualFold(strings.TrimSpace(value), v) {
			return i
		}
	}
	return 1
}

// llmProviderLabel is a preset as the provider list shows it: a local
// one says it stays on this machine, so the choice's privacy is in the
// list itself, not only in the line under it.
func llmProviderLabel(p llmPreset) string {
	if p.Name == llmNoProvider {
		return T("None — Markov fallback only")
	}
	if p.Local {
		return T("%s — stays on this machine", p.Name)
	}
	return p.Name
}

// llmPresetNamed is the preset called name, if there is one.
func llmPresetNamed(name string) (llmPreset, bool) {
	for _, p := range llmPresets {
		if p.Name == name {
			return p, true
		}
	}
	return llmPreset{}, false
}

// llmUIConfigured tells whether cfg can be asked now, and if not, what
// is missing, in words for the writer. A provider known to need a key
// needs one kept; an unknown one is asked as it is, and its answer (or
// its error) is shown.
func llmUIConfigured(cfg llmConfig) (bool, string) {
	switch {
	case !cfg.Enabled:
		return false, T("AI writing help is off. Turn it on in its settings to use this.")
	case !cfg.llmReady() && (strings.EqualFold(cfg.Provider, llmNoProvider) ||
		strings.EqualFold(cfg.Provider, llmMarkovProvider) ||
		strings.TrimSpace(cfg.BaseURL) == ""):
		// the fallback suggests continuations; it cannot outline
		return false, T("New from a Writing Prompt needs a model provider: the built-in Markov fallback can suggest continuations while you write, but it cannot write an outline from a writing prompt. Choose a provider in the AI settings to use this.")
	case strings.TrimSpace(cfg.BaseURL) == "":
		return false, T("No provider address is set. Choose a provider in the AI settings.")
	case strings.TrimSpace(cfg.Model) == "":
		return false, T("No model is chosen yet. Fetch the provider's models in the AI settings, or type a model's name there.")
	case cfg.Capability == "base":
		return false, T("%s does not follow instructions (the viability check in the AI settings found a completion-only model), so it cannot write an outline from a writing prompt. Ghost suggestions still use it, by raw completion. Choose an instruct model for this.", cfg.Model)
	case cfg.Capability == "unusable":
		return false, T("%s did not pass the viability check in the AI settings: it neither follows instructions nor continues a line cleanly. Choose another model.", cfg.Model)
	}
	if p, ok := llmPresetNamed(cfg.Provider); ok && p.NeedsKey && llmKeyGet(cfg.Provider) == "" {
		return false, T("%s needs an API key. Put yours in the AI settings; it is kept apart from settings.json.", cfg.Provider)
	}
	return true, ""
}

// llmSettingsDlg is the AI settings dialog and its controls. The keys
// and models typed for a provider are kept while the dialog is open, so
// looking at another provider and coming back loses nothing; Save keeps
// every key that was touched.
type llmSettingsDlg struct {
	w       *MainWindow
	d       dialog.Dialog
	presets []llmPreset // llmPresets, and the settings' own provider if it is not one of them
	labels  []string    // the presets as the list shows them

	enabled  *widget.Check
	markov   *widget.Check
	privacy  *bidiLabel // llmPrivacyLine of the choice as it stands
	provider *widget.Select
	base     *widget.Entry
	model    *widget.Entry
	models   *widget.Select // what Fetch models found; choosing one fills model
	fetch    *widget.Button
	key      *widget.Entry // a password entry: the chosen provider's key
	keyHint  *bidiLabel
	keyLink  *widget.Hyperlink
	ghost    *widget.Select
	adapt    *widget.Check
	test     *widget.Button
	result   *bidiLabel // what Test or Fetch said, or what keeps Save from saving
	save     *widget.Button

	// the primary flow's card (llm_primary.go)
	localCard     fyne.CanvasObject
	localModel    llmLocalModel
	localFacts    *bidiLabel // the recommended model's facts line
	localStatus   *bidiLabel
	localProgress *widget.ProgressBar
	localButton   *widget.Button
	localCancel   *widget.Button
	localSelect   *widget.Select   // the other local models, in this same card
	localModels   []llmRankedModel // every model offered, best fit first
	localLookup   *widget.Button   // look the model list up online now
	localDownload *widget.Button
	localUse      *widget.Button
	localDelete   *widget.Button
	localBusy     bool
	localStop     func()

	keys    map[string]string // provider -> key as typed here (touched ones only)
	kept    map[string]string // provider -> model as typed here
	filling bool              // the dialog is setting its own controls
	closed  bool
	seq     int // asks under way: an older one's answer is dropped
	onDone  func(saved bool)
}

// showLLMSettings opens the AI writing help's settings.
func (w *MainWindow) showLLMSettings() { w.showLLMSettingsThen(nil) }

// showLLMSettingsThen is showLLMSettings, telling then whether it was
// saved (New from a Writing Prompt comes back with its fields as they were).
func (w *MainWindow) showLLMSettingsThen(then func(saved bool)) {
	s := w.newLLMSettingsDialog()
	s.onDone = then
	showDialogSized(w.fyneWindow, s.d, 620, 780)
}

// newLLMSettingsDialog is the dialog for the settings now (not shown).
func (w *MainWindow) newLLMSettingsDialog() *llmSettingsDlg {
	cfg := llmConfigFrom(GetSettings())
	s := &llmSettingsDlg{w: w, keys: map[string]string{}, kept: map[string]string{}}
	s.presets = append(s.presets, llmPresets...)
	if _, ok := llmPresetNamed(cfg.Provider); !ok && cfg.Provider != "" {
		// a provider the presets do not name (an older setting, a hand
		// edit): listed as itself, so opening the dialog keeps it
		s.presets = append(s.presets, llmPreset{
			Name: cfg.Provider, BaseURL: cfg.BaseURL,
			Local: llmIsLocal(cfg.BaseURL), NeedsKey: !llmIsLocal(cfg.BaseURL),
		})
	}
	if len(s.presets) == 0 {
		s.presets = []llmPreset{{Name: T("Custom"), BaseURL: cfg.BaseURL, Local: llmIsLocal(cfg.BaseURL)}}
	}
	for _, p := range s.presets {
		s.labels = append(s.labels, llmProviderLabel(p))
	}

	intro := wrappedLabel(T("AI writing help is off until you turn it on. The quick way: download the recommended model for this machine and use it — your text stays here. Or keep only the built-in Markov fallback, which needs nothing at all. A provider of your own (Ollama, an online service) is under Advanced."))
	s.enabled = widget.NewCheck(T("Use AI writing help"), func(bool) { s.changed() })
	s.enabled.Checked = cfg.Enabled
	s.markov = widget.NewCheck(T("Built-in Markov fallback"), func(bool) { s.changed() })
	s.markov.Checked = cfg.Markov
	s.privacy = wrappedLabel("")

	s.provider = widget.NewSelect(s.labels, func(string) { s.chooseProvider() })
	fyne.SetAccessibleLabel(s.provider, T("Provider"))
	s.base = widget.NewEntry()
	s.base.SetPlaceHolder(T("https://…/v1, or http://localhost:11434/v1"))
	fyne.SetAccessibleLabel(s.base, T("Provider address (base URL)"))
	s.base.OnChanged = func(string) { s.changed() }

	s.model = widget.NewEntry()
	s.model.SetPlaceHolder(T("The model's name, as the provider calls it"))
	fyne.SetAccessibleLabel(s.model, T("Model"))
	s.model.OnChanged = func(string) {
		if !s.filling {
			s.kept[s.preset().Name] = s.model.Text
		}
		s.changed()
	}
	s.models = widget.NewSelect(nil, func(name string) {
		if s.filling || name == "" {
			return
		}
		s.model.SetText(name)
	})
	s.models.PlaceHolder = T("Fetched models appear here")
	fyne.SetAccessibleLabel(s.models, T("Fetched models"))
	s.models.Disable()
	s.fetch = widget.NewButton(T("Fetch models"), s.fetchModels)

	s.key = widget.NewPasswordEntry()
	s.key.SetPlaceHolder(T("Paste the provider's API key"))
	fyne.SetAccessibleLabel(s.key, T("API key"))
	s.key.OnChanged = func(string) {
		if !s.filling {
			s.keys[s.preset().Name] = s.key.Text
		}
	}
	s.keyHint = wrappedLabel("")
	s.keyHint.Importance = widget.LowImportance
	s.keyLink = widget.NewHyperlink("", nil)
	s.keyLink.Hide()

	s.ghost = widget.NewSelect(trAll(llmGhostOptions), func(string) { s.changed() })
	fyne.SetAccessibleLabel(s.ghost, T("Ghost suggestions"))
	ghostHint := wrappedLabel(T("Ghost text is a suggestion shown faintly at the cursor while you write; Tab takes it, typing on ignores it. Eager asks often, Subtle asks less often, Off never asks. New from a Writing Prompt works in any of them, as long as AI writing help is on."))
	ghostHint.Importance = widget.LowImportance
	s.adapt = widget.NewCheck(T("Send adaptation context with suggestions"), func(bool) { s.changed() })
	s.adapt.Checked = cfg.Adaptation
	adaptHint := wrappedLabel(T("When you are adapting, a suggestion also sends the source passage linked to the part you are writing (a bounded excerpt, never the whole source) and your adaptation and character notes, so the suggestion follows the source's intention and voices. In a Markdown document it sends the character notes. Off unless you turn it on here."))
	adaptHint.Importance = widget.LowImportance

	s.test = widget.NewButton(T("Test connection"), s.testConnection)
	s.result = wrappedLabel("")
	s.result.Hide()

	section := func(text string) fyne.CanvasObject {
		return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	seedLabel := wrappedLabel(T("Markov seed file: none. Pick a text, Markdown or Fountain file of your own — a book of writing prompts, a source book — and the built-in Markov fallback learns its voice; its sections become writing prompts in New from a Writing Prompt. It stays on this machine and is never sent anywhere."))
	if path := GetSettings().GetString(llmSeedPref); path != "" {
		seedLabel.SetText(T("Markov seed file: %s (stays on this machine, never sent anywhere)", path))
	}
	seedPick := widget.NewButton(T("Choose Markov Seed File…"), func() {
		s.w.chooseFile([]string{".txt", ".md", ".markdown", ".fountain"}, func(path string) {
			settings := GetSettings()
			settings.SetString(llmSeedPref, path)
			settings.Save()
			seedLabel.SetText(T("Markov seed file: %s (stays on this machine, never sent anywhere)", path))
		})
	})
	markovHint := wrappedLabel(T("The fallback suggests continuations from your own document and seed file, on this machine, with no provider, address or key — on the web too. It speaks first; a provider below, when chosen, replaces its suggestion when its answer arrives. Turn it off to hear only the provider."))
	markovHint.Importance = widget.LowImportance
	advanced := widget.NewAccordion(widget.NewAccordionItem(T("Advanced: your own provider"),
		container.NewVBox(
			section(T("Provider")), s.provider,
			section(T("Provider address (base URL)")), s.base,
			section(T("Model")), s.model,
			hbox(s.fetch, s.models),
			section(T("API key")), s.key, s.keyLink, s.keyHint,
			section(T("Ghost suggestions")), s.ghost, ghostHint, s.adapt, adaptHint,
			hbox(seedPick), seedLabel,
			hbox(s.test),
			s.result,
		)))
	body := container.NewVScroll(container.NewVBox(
		intro,
		s.enabled,
		s.primaryCard(),
		s.markov, markovHint,
		s.privacy,
		advanced,
	))

	cancel := widget.NewButton(T("Cancel"), func() { s.close(false) })
	s.save = widget.NewButton(T("Save"), s.saveSettings)
	s.save.Importance = widget.HighImportance
	s.d = dialog.NewCustomWithoutButtons(T("AI Writing Help"), border(nil, w.dialogButtons(cancel, s.save), nil, nil, body), w.fyneWindow)
	s.d.Resize(fitDialog(w.fyneWindow, 620, 780))
	s.d.SetOnClosed(func() {
		// once, however the dialog went away (Cancel, Save,
		// Escape, the window's close): a setup download stops,
		// a running server keeps running. The old Local Models
		// dialog's close hid itself from its own OnClosed,
		// unguarded, and closing after Use crashed Accolade.
		if s.localStop != nil {
			stop := s.localStop
			s.localStop = nil
			stop()
		}
		s.close(false)
	})
	// the choice as the settings have it
	s.filling = true
	at := 0
	for i, p := range s.presets {
		if p.Name == cfg.Provider {
			at = i
		}
	}
	s.provider.SetSelectedIndex(at)
	s.base.SetText(cfg.BaseURL)
	if s.base.Text == "" {
		s.base.SetText(s.presets[at].BaseURL)
	}
	s.model.SetText(cfg.Model)
	s.kept[s.presets[at].Name] = cfg.Model
	s.key.SetText(llmKeyGet(s.presets[at].Name))
	s.ghost.SetSelectedIndex(llmGhostIndex(cfg.Ghost))
	s.filling = false
	s.changed()
	return s
}

// preset is the provider chosen in the list.
func (s *llmSettingsDlg) preset() llmPreset {
	i := s.provider.SelectedIndex()
	if i < 0 || i >= len(s.presets) {
		return s.presets[0]
	}
	return s.presets[i]
}

// config is the choice as the controls have it now. Enabled is the
// check's, except when asking the provider (Test, Fetch): that is the
// writer asking, on or off, so it is made as an enabled one.
func (s *llmSettingsDlg) config(asking bool) llmConfig {
	return llmConfig{
		Enabled:    s.enabled.Checked || asking,
		Markov:     s.markov != nil && s.markov.Checked,
		Provider:   s.preset().Name,
		BaseURL:    strings.TrimSpace(s.base.Text),
		Model:      strings.TrimSpace(s.model.Text),
		Ghost:      llmGhostValues[max(s.ghost.SelectedIndex(), 0)],
		Adaptation: s.adapt != nil && s.adapt.Checked,
	}
}

// changed shows the choice's privacy line and the key's hint as they now
// stand: what would be sent where, before anything is saved.
func (s *llmSettingsDlg) changed() {
	if s.filling || s.privacy == nil {
		return
	}
	cfg := s.config(false)
	line := llmPrivacyLine(cfg)
	if line == "" {
		if llmIsLocal(cfg.BaseURL) {
			line = T("This provider runs on this machine: text sent to it stays on this machine.")
		} else {
			line = T("This provider is online: text sent to it leaves this machine and goes to %s.", cfg.Provider)
		}
	}
	if !cfg.Enabled {
		line = T("Off: nothing is sent anywhere. %s", line)
	}
	s.privacy.SetText(line)

	where := T("The key is kept in a private file on this machine, never in settings.json and never in your script. Anyone who can use your account on this machine could read it, so treat it like a password.")
	if inBrowser {
		where = T("The key is kept in this browser's storage on this device, never in settings.json and never in your script. Anyone who can use this browser profile could read it, so treat it like a password.")
	}
	switch p := s.preset(); {
	case p.Name == llmNoProvider:
		where = T("No provider is chosen, so no key is needed: the Markov fallback works on this machine alone. Choose a provider below only if you also want its suggestions, or New from a Writing Prompt.")
	case p.Local:
		where = T("A provider on this machine usually needs no key; leave this empty unless yours asks for one. ") + where
	case p.NeedsKey:
		where = T("%s needs a key of your own from them. ", p.Name) + where
	}
	if s.preset().Name != llmNoProvider {
		where += T(" Testing or fetching models saves the key above first, so the provider can be asked with it.")
	}
	s.keyHint.SetText(where)
	if p := s.preset(); p.KeyURL != "" && s.keyLink != nil {
		if u, err := url.Parse(p.KeyURL); err == nil {
			s.keyLink.SetText(T("Get a %s API key", p.Name))
			s.keyLink.SetURL(u)
			s.keyLink.Show()
		}
	} else if s.keyLink != nil {
		s.keyLink.Hide()
	}
}

// chooseProvider takes the newly chosen preset: its address, its key as
// kept or as typed here before, its model likewise. The fetched list
// was the old provider's, so it goes.
func (s *llmSettingsDlg) chooseProvider() {
	if s.filling {
		return
	}
	p := s.preset()
	s.seq++ // an ask to the old provider no longer fills this dialog
	s.filling = true
	base := p.BaseURL
	if p.Name == llmLocalProvider && base == "" {
		base = llmLocalShared.BaseURL() // the running local server's address
	}
	s.base.SetText(base)
	if key, ok := s.keys[p.Name]; ok {
		s.key.SetText(key)
	} else {
		s.key.SetText(llmKeyGet(p.Name))
	}
	if model, ok := s.kept[p.Name]; ok {
		s.model.SetText(model)
	} else {
		s.model.SetText("")
	}
	s.models.SetOptions(nil)
	s.models.ClearSelected()
	s.models.Disable()
	s.filling = false
	s.say("")
	s.changed()
}

// say shows what an ask or a save said ("" takes it away); bad colours
// it as a problem.
func (s *llmSettingsDlg) say(text string) { s.sayAs(text, false) }

func (s *llmSettingsDlg) sayAs(text string, bad bool) {
	if text == "" {
		s.result.Hide()
		return
	}
	s.result.Importance = widget.MediumImportance
	if bad {
		s.result.Importance = widget.DangerImportance
	}
	s.result.SetText(text)
	s.result.Show()
}

// keepKey saves the key as typed for the chosen provider (empty takes
// the kept one away): the client reads the key from where it is kept,
// so asking the provider with a key just typed means keeping it first.
func (s *llmSettingsDlg) keepKey() error {
	p := s.preset()
	if strings.TrimSpace(s.key.Text) == "" {
		if err := llmKeyDelete(p.Name); err != nil {
			return err
		}
	} else if err := llmKeySet(p.Name, strings.TrimSpace(s.key.Text)); err != nil {
		return err
	}
	delete(s.keys, p.Name)
	return nil
}

// ask runs what asks the provider (Test, Fetch) off the UI goroutine,
// with the choice as it stands; done gets its answer on the UI
// goroutine, unless the dialog closed or the provider changed meanwhile.
func (s *llmSettingsDlg) ask(what string, run func(ctx context.Context, cfg llmConfig) error, done func(cfg llmConfig, err error)) {
	cfg := s.config(true)
	if cfg.Provider == llmNoProvider || cfg.BaseURL == "" {
		s.say(T("No provider to ask: the Markov fallback needs no connection. Choose a provider above to test or fetch its models."))
		return
	}
	if err := s.keepKey(); err != nil {
		s.sayAs(T("The key could not be kept: %v", err), true)
		return
	}
	s.seq++
	seq := s.seq
	s.fetch.Disable()
	s.test.Disable()
	s.say(what)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := run(ctx, cfg)
		uiDo(func() {
			if s.closed || seq != s.seq {
				return
			}
			s.fetch.Enable()
			s.test.Enable()
			done(cfg, err)
		})
	}()
}

// fetchModels asks the provider for its models and lists them.
func (s *llmSettingsDlg) fetchModels() {
	var names []string
	s.ask(T("Asking the provider for its models…"),
		func(ctx context.Context, cfg llmConfig) error {
			var err error
			names, err = newLLMClient(cfg).models(ctx)
			return err
		},
		func(cfg llmConfig, err error) {
			if err != nil {
				s.sayAs(T("Could not fetch %s's models: %v", cfg.Provider, err), true)
				return
			}
			if len(names) == 0 {
				s.sayAs(T("%s answered, but listed no models. Type a model's name instead.", cfg.Provider), true)
				return
			}
			s.filling = true
			s.models.SetOptions(names)
			s.models.Enable()
			for _, name := range names {
				if name == cfg.Model {
					s.models.SetSelected(name)
				}
			}
			s.filling = false
			s.say(TN(len(names), "%s offers %d model: choose it in the list, or type a name.", "%s offers %d models: choose one in the list, or type a name.", cfg.Provider, len(names)))
		})
}

// testConnection asks the provider whether it answers as chosen.
func (s *llmSettingsDlg) testConnection() {
	var class string
	s.ask(T("Testing the connection…"),
		func(ctx context.Context, cfg llmConfig) error {
			client := newLLMClient(cfg)
			if err := client.test(ctx); err != nil {
				return err
			}
			if cfg.Model == "" {
				return nil
			}
			// viability: does this model follow instructions,
			// or only continue text? (llm.go probe)
			var err error
			class, err = client.probe(ctx)
			return err
		},
		func(cfg llmConfig, err error) {
			if err != nil {
				s.sayAs(T("Could not reach %s: %v", cfg.Provider, err), true)
				return
			}
			if cfg.Model == "" {
				s.say(T("The connection works: %s answered. Choose a model before turning AI writing help on.", cfg.Provider))
				return
			}
			if class != "" {
				settings := GetSettings()
				settings.SetString(llmCapabilityPref, llmCapabilityStore(cfg.Provider, cfg.Model, class))
				settings.Save()
			}
			switch class {
			case "base":
				s.sayAs(T("The connection works, but %s does not follow instructions: it is a completion-only model. Ghost suggestions will use it by raw completion; New from a Writing Prompt needs an instruct model.", cfg.Model), true)
			case "unusable":
				s.sayAs(T("The connection works, but %s neither follows instructions nor continues a line cleanly. Choose another model.", cfg.Model), true)
			default:
				s.say(T("The connection works: %s answered, with %s as the model, and it follows instructions.", cfg.Provider, cfg.Model))
			}
		})
}

// saveSettings keeps the choice: every key touched here first (apart
// from settings.json, as ever), then the settings themselves. A failure
// is said in the dialog and it stays open.
func (s *llmSettingsDlg) saveSettings() {
	cfg := s.config(false)
	if cfg.Enabled && !cfg.Markov && cfg.Provider == llmNoProvider {
		s.sayAs(T("Turn the Markov fallback on, choose a provider, or turn AI writing help off."), true)
		return
	}
	if cfg.Enabled && !cfg.Markov && cfg.BaseURL == "" {
		s.sayAs(T("Choose a provider first, or turn AI writing help off."), true)
		return
	}
	if cfg.Enabled && !cfg.Markov && cfg.Model == "" {
		s.sayAs(T("Choose a model first — Fetch models lists the provider's — or turn AI writing help off."), true)
		return
	}
	s.keys[cfg.Provider] = s.key.Text // the one in sight, touched or not
	for provider, key := range s.keys {
		var err error
		if strings.TrimSpace(key) == "" {
			err = llmKeyDelete(provider)
		} else {
			err = llmKeySet(provider, strings.TrimSpace(key))
		}
		if err != nil {
			s.sayAs(T("The key for %s could not be kept: %v", provider, err), true)
			return
		}
	}
	settings := GetSettings()
	settings.SetBoolean(llmEnabledPref, cfg.Enabled)
	settings.SetBoolean(llmMarkovPref, cfg.Markov)
	settings.SetString(llmProviderPref, cfg.Provider)
	settings.SetString(llmBaseURLPref, cfg.BaseURL)
	settings.SetString(llmModelPref, cfg.Model)
	settings.SetString(llmGhostPref, cfg.Ghost)
	settings.SetBoolean(llmAdaptPref, cfg.Adaptation)
	if err := settings.Save(); err != nil {
		s.sayAs(T("The settings could not be saved: %v", err), true)
		return
	}
	if s.w.llm != nil {
		s.w.llm.clear() // a suggestion from the old settings goes
	}
	if cfg.Enabled && cfg.Provider == llmNoProvider {
		s.w.setStatus(T("AI writing help is on: Markov fallback"))
	} else if cfg.Enabled {
		s.w.setStatus(T("AI writing help is on: %s, %s", cfg.Provider, cfg.Model))
	} else {
		s.w.setStatus(T("AI writing help is off"))
	}
	s.close(true)
}

// close takes the dialog away and tells onDone, once.
func (s *llmSettingsDlg) close(saved bool) {
	if s.closed {
		return
	}
	s.closed = true
	s.d.Hide()
	if s.onDone != nil {
		s.onDone(saved)
	}
}

// llmTemplates are New from a Writing Prompt's shapes, as the list shows them;
// llmPromptMessages is given the English name, whatever the interface's
// language, so the ask to the model is the same.
var llmTemplates = []string{TL("Feature film"), TL("Short film"), TL("TV teaser"), TL("Stage play")}

// llmMarkdownTemplates are New from a Writing Prompt's shapes in a Markdown
// document: prose to draft or novelize from, not a script.
var llmMarkdownTemplates = []string{TL("Short story"), TL("Novel chapter"), TL("Essay or article"), TL("Outline and notes")}

// llmPromptTemplates is the shape list for the document kind.
func llmPromptTemplates(markdown bool) []string {
	if markdown {
		return llmMarkdownTemplates
	}
	return llmTemplates
}

// llmPromptState is what was typed in New from a Writing Prompt, kept while its
// settings are opened over it and it is made again.
type llmPromptState struct {
	template   int
	premise    string
	genre      string
	characters string
	preview    string
}

// llmPromptDlg is New from a Writing Prompt and its controls.
type llmPromptDlg struct {
	w        *MainWindow
	markdown bool // the document it was opened from: prose shapes, a Markdown result
	d        dialog.Dialog
	cfg      llmConfig
	ready    bool // cfg can be asked (llmUIConfigured)

	template   *widget.Select
	premise    *widget.Entry
	reroll     *widget.Button
	partReroll map[string]*widget.Button // reroll one part of a composed prompt (writing_prompt.go)
	parts      writingPromptParts        // the prompt as composed, when it was
	hasParts   bool
	start      *widget.Button
	genre      *widget.Entry
	characters *widget.Entry
	generate   *widget.Button
	settings   *widget.Button // to the AI settings, when not ready
	note       *bidiLabel     // what is sent where, or what is missing
	progress   *widget.ProgressBarInfinite
	preview    *widget.Entry // the outline and first scene, to read and edit
	result     *bidiLabel    // what Generate said, or its error
	accept     *widget.Button

	closed bool
	seq    int
	cancel context.CancelFunc // the ask under way, if any
	// the prompt's localisation (llm_prompt_lang.go): which ask
	// is current, and the line it put in the premise
	promptSeq     int
	localisedLine string
}

// newFromPrompt opens New from a Writing Prompt: a premise in, an outline and a
// first scene out, as a new script if the writer takes them.
func (w *MainWindow) newFromPrompt() { w.newFromPromptWith(llmPromptState{}) }

// newFromPromptWith is newFromPrompt with its fields as they were.
func (w *MainWindow) newFromPromptWith(state llmPromptState) {
	p := w.newLLMPromptDialog(state)
	showDialogSized(w.fyneWindow, p.d, 720, 860)
	w.fyneWindow.Canvas().Focus(p.premise)
}

// newLLMPromptDialog is the dialog for the settings now (not shown).
func (w *MainWindow) newLLMPromptDialog(state llmPromptState) *llmPromptDlg {
	p := &llmPromptDlg{w: w, markdown: w.markdown, cfg: llmConfigFrom(GetSettings())}
	var missing string
	p.ready, missing = llmUIConfigured(p.cfg)

	introText := T("One line to get started. Reroll until one catches — or reroll just its character, setting, complication, object or tone — tweak it as you like, then Start writing — it goes into the new script as a note at the top, yours to keep or delete. A model is asked only to put the line in your document's language when that differs from the interface's; expanding it with AI is under Advanced, if you want it.")
	kindLabel := T("Kind of script")
	if p.markdown {
		introText = T("One line to get started. Reroll until one catches — or reroll just its character, setting, complication, object or tone — tweak it as you like, then Start writing — it goes into the new document as a comment at the top, yours to keep or delete. A model is asked only to put the line in your document's language when that differs from the interface's; expanding it with AI is under Advanced, if you want it.")
		kindLabel = T("Kind of piece")
	}
	intro := wrappedLabel(introText)
	p.template = widget.NewSelect(trAll(llmPromptTemplates(p.markdown)), func(string) {})
	fyne.SetAccessibleLabel(p.template, kindLabel)
	p.template.SetSelectedIndex(min(max(state.template, 0), len(llmPromptTemplates(p.markdown))-1))

	p.premise = widget.NewMultiLineEntry()
	p.premise.SetPlaceHolder(T("A lighthouse keeper who has not spoken in ten years finds a child washed ashore who knows her name…"))
	p.premise.SetMinRowsVisible(4)
	fyne.SetAccessibleLabel(p.premise, T("Writing prompt"))
	p.premise.OnChanged = func(string) { p.changed() }

	seedPrompts := llmSeedPrompts(llmSeedText())
	var seedSelect *widget.Select
	if len(seedPrompts) > 0 {
		titles := make([]string, len(seedPrompts))
		for i, sp := range seedPrompts {
			titles[i] = sp.Title
		}
		seedSelect = widget.NewSelect(titles, func(title string) {
			for _, sp := range seedPrompts {
				if sp.Title == title {
					p.premise.SetText(sp.Text)
				}
			}
		})
		seedSelect.PlaceHolder = T("Writing prompts from your seed file")
		fyne.SetAccessibleLabel(seedSelect, T("Seed writing prompts"))
	}
	p.reroll = widget.NewButton(T("Reroll"), func() {
		var line string
		p.parts, line, p.hasParts = randomWritingPromptParts(seedPrompts, p.premise.Text)
		p.premise.SetText(line)
		p.localisePrompt(line)
	})
	// reroll one part of a composed prompt and keep the rest:
	// a button per slot, live only while the prompt shown is
	// the composed one unedited and its template has that slot
	p.partReroll = map[string]*widget.Button{}
	for _, slot := range []struct{ name, label string }{
		{"character", T("Character")},
		{"setting", T("Setting")},
		{"complication", T("Complication")},
		{"object", T("Object")},
		{"tone", T("Tone")},
	} {
		slot := slot
		b := widget.NewButton(slot.label, func() {
			line := p.parts.rerollPart(seedPrompts, slot.name)
			p.premise.SetText(line)
			p.localisePrompt(line)
		})
		fyne.SetAccessibleLabel(b, T("Reroll only the %s", slot.label))
		p.partReroll[slot.name] = b
	}
	p.start = widget.NewButton(T("Start writing"), p.startWriting)
	p.start.Importance = widget.HighImportance
	p.genre = widget.NewEntry()
	p.genre.SetPlaceHolder(T("Drama, folk horror, a comedy of manners… (empty: the model chooses)"))
	fyne.SetAccessibleLabel(p.genre, T("Genre"))
	p.characters = widget.NewEntry()
	p.characters.SetPlaceHolder(T("MARA, the keeper; JONAH, her brother… (empty: the model invents them)"))
	fyne.SetAccessibleLabel(p.characters, T("Characters"))

	p.generate = widget.NewButton(T("Generate outline and first scene"), p.generateNow)
	if p.markdown {
		p.generate.SetText(T("Generate outline and opening"))
	}
	p.generate.Importance = widget.HighImportance
	p.settings = widget.NewButton(T("Open AI Settings…"), p.openSettings)
	p.note = wrappedLabel("")
	if p.ready {
		line := llmPrivacyLine(p.cfg)
		if line == "" {
			if llmIsLocal(p.cfg.BaseURL) {
				line = T("Generating sends the premise, genre and characters above to %s on this machine; they stay on this machine.", p.cfg.Provider)
			} else {
				line = T("Generating sends the premise, genre and characters above to %s (%s), online.", p.cfg.Provider, p.cfg.Model)
			}
		}
		p.note.SetText(line)
		p.settings.Hide()
	} else {
		p.note.SetText(missing)
		p.note.Importance = widget.WarningImportance
	}

	p.progress = widget.NewProgressBarInfinite()
	p.progress.Hide()
	p.preview = widget.NewMultiLineEntry()
	p.preview.SetPlaceHolder(T("The outline and first scene appear here, to read and edit before they become a script."))
	if p.markdown {
		p.preview.SetPlaceHolder(T("The outline and opening appear here, to read and edit before they become a document."))
	}
	p.preview.SetMinRowsVisible(14)
	p.preview.TextStyle = fyne.TextStyle{Monospace: true}
	fyne.SetAccessibleLabel(p.preview, T("Outline and first scene"))
	p.preview.OnChanged = func(string) { p.changed() }
	p.result = wrappedLabel("")
	p.result.Hide()

	section := func(text string) fyne.CanvasObject {
		return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	outlineLabel := T("Outline and first scene")
	if p.markdown {
		outlineLabel = T("Outline and opening")
	}
	advancedBody := []fyne.CanvasObject{section(kindLabel), p.template}
	if seedSelect != nil {
		advancedBody = append(advancedBody, seedSelect)
	}
	advancedBody = append(advancedBody,
		section(T("Genre")), p.genre,
		section(T("Characters")), p.characters,
		hbox(p.generate, p.settings),
		p.note,
		p.progress,
		section(outlineLabel), p.preview,
		p.result,
	)
	advanced := widget.NewAccordion(widget.NewAccordionItem(
		T("Advanced: expand with AI"), container.NewVBox(advancedBody...)))
	body := container.NewVScroll(container.NewVBox(
		intro,
		section(T("Writing prompt")), p.premise,
		hbox(p.reroll, p.start),
		hbox(widget.NewLabel(T("Reroll only:")),
			p.partReroll["character"], p.partReroll["setting"],
			p.partReroll["complication"], p.partReroll["object"],
			p.partReroll["tone"]),
		advanced,
	))

	cancel := widget.NewButton(T("Cancel"), func() { p.close() })
	p.accept = widget.NewButton(T("Use as New Script"), p.acceptNow)
	if p.markdown {
		p.accept.SetText(T("Use as New Document"))
	}
	p.accept.Importance = widget.HighImportance
	p.d = dialog.NewCustomWithoutButtons(T("New from a Writing Prompt"), border(nil, w.dialogButtons(cancel, p.accept), nil, nil, body), w.fyneWindow)
	p.d.Resize(fitDialog(w.fyneWindow, 720, 860))
	p.d.SetOnClosed(func() { p.close() })

	if strings.TrimSpace(state.premise) == "" {
		var line string
		p.parts, line, p.hasParts = randomWritingPromptParts(seedPrompts, "")
		p.premise.SetText(line)
		defer p.localisePrompt(line)
	} else {
		p.premise.SetText(state.premise)
	}
	p.genre.SetText(state.genre)
	p.characters.SetText(state.characters)
	p.preview.SetText(state.preview)
	p.changed()
	return p
}

// localisePrompt asks the chosen model for the prompt in the
// document's language when that differs from the interface's
// (llm_prompt_lang.go): the built-in line is already in the
// premise, and the model's line replaces it only while the
// premise still holds that line untouched.
func (p *llmPromptDlg) localisePrompt(line string) {
	lang := p.w.docLanguage
	if !llmPromptLocaliseWanted(p.cfg, lang) {
		return
	}
	p.promptSeq++
	seq := p.promptSeq
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), llmPromptLocaliseTimeout)
		defer cancel()
		out, err := llmLocaliseWritingPrompt(ctx, p.cfg, line, lang, nil)
		if err != nil || out == "" {
			return
		}
		uiDo(func() {
			if p.closed || seq != p.promptSeq || p.premise.Text != line {
				return
			}
			p.localisedLine = out
			p.premise.SetText(out)
		})
	}()
}

// state is what is typed in the dialog now.
func (p *llmPromptDlg) state() llmPromptState {
	return llmPromptState{
		template:   max(p.template.SelectedIndex(), 0),
		premise:    p.premise.Text,
		genre:      p.genre.Text,
		characters: p.characters.Text,
		preview:    p.preview.Text,
	}
}

// changed keeps Generate and Use as New Script to what can be done:
// Generate needs AI writing help ready and a premise, and no ask under
// way; taking the result needs a result.
func (p *llmPromptDlg) changed() {
	if p.generate == nil || p.accept == nil {
		return
	}
	if p.ready && strings.TrimSpace(p.premise.Text) != "" && p.cancel == nil {
		p.generate.Enable()
	} else {
		p.generate.Disable()
	}
	if strings.TrimSpace(p.preview.Text) != "" && p.cancel == nil {
		p.accept.Enable()
	} else {
		p.accept.Disable()
	}
	if p.start != nil {
		if strings.TrimSpace(p.premise.Text) != "" {
			p.start.Enable()
		} else {
			p.start.Disable()
		}
	}
	// a part rerolls only while the prompt shown is the composed
	// one as rolled: a hand tweak is the writer's, not to be
	// silently rolled away, and a slot the template does not
	// use would change nothing
	for slot, b := range p.partReroll {
		if p.hasParts && (p.premise.Text == p.parts.line() || p.premise.Text == p.localisedLine) && p.parts.uses(slot) {
			b.Enable()
		} else {
			b.Disable()
		}
	}
}

// openSettings goes to the AI settings and comes back here with the
// fields as they were, ready or not as the settings now have it.
func (p *llmPromptDlg) openSettings() {
	state := p.state()
	p.close()
	p.w.showLLMSettingsThen(func(bool) { p.w.newFromPromptWith(state) })
}

// say shows what Generate said ("" takes it away); bad colours it as a
// problem. The dialog stays either way: an error is the writer's to
// read and retry from, not a crash.
func (p *llmPromptDlg) say(text string, bad bool) {
	if text == "" {
		p.result.Hide()
		return
	}
	p.result.Importance = widget.MediumImportance
	if bad {
		p.result.Importance = widget.DangerImportance
	}
	p.result.SetText(text)
	p.result.Show()
}

// generateNow asks the model, in the background: the dialog shows it is
// working, Cancel stops the ask and discards it, and the answer, cleaned
// of fences and preamble (llmCleanFountain), lands in the preview.
func (p *llmPromptDlg) generateNow() {
	if !p.ready || p.cancel != nil {
		return
	}
	template := llmPromptTemplates(p.markdown)[max(p.template.SelectedIndex(), 0)]
	msgs := llmPromptMessages(template, p.premise.Text, p.genre.Text, p.characters.Text)
	if p.markdown {
		msgs = llmMarkdownPromptMessages(template, p.premise.Text, p.genre.Text, p.characters.Text)
	}
	cfg := p.cfg
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	p.cancel = cancel
	p.seq++
	seq := p.seq
	p.progress.Show()
	p.progress.Start()
	p.say(T("Asking %s (%s) for an outline and a first scene…", cfg.Provider, cfg.Model), false)
	p.changed()
	go func() {
		text, err := newLLMClient(cfg).chat(ctx, msgs, 3000)
		uiDo(func() {
			cancel()
			if p.closed || seq != p.seq {
				return // cancelled, or a newer ask: this answer is nobody's
			}
			p.cancel = nil
			p.progress.Stop()
			p.progress.Hide()
			switch {
			case err != nil:
				p.say(T("The model could not be asked: %v", err), true)
			case llmCleanFountain(text) == "":
				p.say(T("The model sent back nothing that reads as a script. Try again, or say more in the premise."), true)
			default:
				p.preview.SetText(llmCleanFountain(text))
				p.say(T("Here it is. Edit it as you like, then Use as New Script — or Generate again for another."), false)
			}
			p.changed()
		})
	}()
}

// startWriting begins a new document from the writing prompt
// alone: the prompt at the top as a note, room to write under it.
func (p *llmPromptDlg) startWriting() {
	prompt := strings.TrimSpace(p.premise.Text)
	if prompt == "" {
		return
	}
	p.acceptText(writingPromptStartText(prompt, p.markdown),
		T("A new script from your writing prompt: it is noted at the top, and one Undo takes it out"),
		T("A new document from your writing prompt: it is noted at the top, and one Undo takes it out"))
}

// acceptNow makes the preview a new script, as New from Structure does
// (asking first about unsaved changes), but the text goes in as one
// undo step in the fresh document: createNewFile's empty script, then
// one grouped edit, so one Undo takes the whole outline and scene out
// again and leaves the empty script. SetText would forget the undo
// history instead, which is a template's way, not a generated draft's.
func (p *llmPromptDlg) acceptNow() {
	text := strings.TrimRight(p.preview.Text, "\n") + "\n"
	if strings.TrimSpace(text) == "" {
		return
	}
	p.acceptText(text,
		T("A new script from your premise: its outline and first scene are in, and one Undo takes them out"),
		T("A new document from your premise: its outline and opening are in, and one Undo takes them out"))
}

// acceptText makes text a new script or document, one undo step.
func (p *llmPromptDlg) acceptText(text, scriptStatus, docStatus string) {
	w := p.w
	start := func() {
		p.close()
		if p.markdown {
			defer w.scriptChange()()
			w.newDocument()
			w.cancelAutoSave()
			w.forgetUnsavedSource()
			w.setMarkdown(true)
			w.format = fileFormat{}
			w.textEditor.SetText("")
			w.currentFile, w.suggestedName, w.suggestedForm = "", "", notBundle
			w.plainBundle = ""
			w.setBundle(nil)
			w.setCarried(nil, "")
			w.textEditor.Edit(func(b *buffer.Buffer) {
				b.Group(func() {
					b.Replace(0, 0, text)
					b.SetCursor(0, false)
				})
			})
			w.hasChanges = true
			w.updateTitle()
			w.fyneWindow.Canvas().Focus(w.textEditor)
			w.setStatus(docStatus)
			return
		}
		w.createNewFile(true)
		w.textEditor.Edit(func(b *buffer.Buffer) {
			b.Group(func() {
				b.Replace(0, 0, text)
				b.SetCursor(0, false)
			})
		})
		w.hasChanges = true // a generated script, not saved yet
		w.updateTitle()
		w.fyneWindow.Canvas().Focus(w.textEditor)
		w.setStatus(scriptStatus)
	}
	if !w.hasChanges {
		start()
		return
	}
	showConfirmDialog(T("Unsaved Changes"), T("You have unsaved changes. Create a new file anyway?"), func(ok bool) {
		if ok {
			start()
		}
	}, w.fyneWindow)
}

// close takes the dialog away, stopping an ask under way: its answer,
// when it comes, is dropped.
func (p *llmPromptDlg) close() {
	if p.closed {
		return
	}
	p.closed = true
	p.seq++
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.progress.Stop()
	p.d.Hide()
}

// llmPromptMessages is the ask New from a Writing Prompt makes: a system message
// that holds the model to Fountain — a title page, the outline as
// sections and synopses, the first scene written in full where it
// belongs in the script — and the writer's premise, genre and
// characters as the user message. The template is llmTemplates' English
// name; an unknown one is asked as a feature film.
func llmPromptMessages(template, premise, genre, characters string) []llmMessage {
	shape := "Shape: a feature film in three acts. After the title page, write \"# Act One\", a synopsis of the opening, then the first scene in full; after it, the rest of the outline: \"##\" sections for the inciting incident and the first turning point, \"# Act Two\" with its midpoint and second turning point, \"# Act Three\" with its climax and resolution, each with its synopsis. Eight to twelve synopses in all."
	switch strings.ToLower(strings.TrimSpace(template)) {
	case "short film":
		shape = "Shape: a short film, one movement from beginning to end. After the title page, write \"# Beginning\", a synopsis of the opening, then the first scene in full; after it, \"# Middle\" and \"# End\" with their synopses. Five to seven synopses in all, and an ending that turns on one clear choice or image."
	case "tv teaser":
		shape = "Shape: a television episode's teaser and outline. After the title page, write \"# Teaser\", a synopsis of the cold open, then the teaser scene in full, ending on a hook; after it, \"# Act One\", \"# Act Two\" and \"# Act Three\" (or more acts, as the premise wants) with their synopses, each act ending on a turn or a cliffhanger, the last resolving the episode while leaving the series somewhere to go. Eight to twelve synopses in all."
	case "stage play":
		shape = "Shape: a stage play. After the title page, write \"# Act One\" and \"## Scene 1\", a synopsis of the opening, then the first scene in full: a forced scene heading for the place (for example \".A BARE STAGE - NIGHT\"), action lines as stage directions a company could stage, and dialogue that carries what a camera would show. After it, the rest of the outline as acts and scenes (\"# Act Two\", \"## Scene 1\", and so on), each with its synopsis. Six to ten synopses in all, in places a stage can hold."
	}
	system := "You are a screenwriter helping another writer start a script. " +
		"Answer with Fountain screenplay text only: no markdown, no code fences, no preamble, no explanation before or after. " +
		"Begin with a Fountain title page: \"Title:\" with a short title of your own from the premise, \"Credit: Written by\", \"Author: Your Name\", then a blank line. " +
		shape + " " +
		"A section is a line starting \"# \" or \"## \"; a synopsis is a line starting \"= \", one or two concrete sentences saying what happens and what changes, never a theme in the abstract. " +
		"The first scene is written in full where it belongs, after its synopsis: a scene heading (INT. or EXT., place, time of day), action in the present tense, character cues in capitals on their own line with dialogue under them, parentheticals sparingly. " +
		"Make the first scene playable and specific — people doing things, not descriptions of feelings — and end it on a turn, a question or an image that pulls the next scene in. Do not write the whole story: after the first scene, synopses only. " +
		"Use the characters named, with their names as given, and invent only the minor people a scene needs. " +
		"Keep faith with the premise; where it is silent, choose the concrete over the generic. " +
		"Write in the language of the premise."
	if strings.TrimSpace(genre) == "" {
		genre = "(not specified: choose the genre the premise asks for, and commit to it)"
	}
	if strings.TrimSpace(characters) == "" {
		characters = "(not specified: invent the few people the story needs, and name them in the synopses)"
	}
	user := "Kind of script: " + strings.TrimSpace(template) + "\n" +
		"Genre: " + strings.TrimSpace(genre) + "\n" +
		"Characters: " + strings.TrimSpace(characters) + "\n\n" +
		"Premise:\n" + strings.TrimSpace(premise)
	return []llmMessage{
		{Role: "system", Content: system},
		{Role: "user", Content: user},
	}
}

// llmCleanFountain is a model's answer as Fountain: code fences taken
// off (their contents kept, joined if there are several), a chat
// preamble or sign-off dropped, a bolded heading unbolded. A script that
// starts straight into action is kept as it is: only lines that plainly
// talk about the answer are dropped, never lines that could be the
// script's own.
func llmCleanFountain(s string) string {
	s = strings.TrimPrefix(s, "\ufeff")
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(s, "\n")

	if fenced, ok := llmFencedLines(lines); ok {
		lines = fenced
	}
	lines = llmTrimBlank(lines)
	for len(lines) > 0 && llmPreambleLine(lines[0]) {
		lines = llmTrimBlank(lines[1:])
	}
	for len(lines) > 0 && llmSignOffLine(lines[len(lines)-1]) {
		lines = llmTrimBlank(lines[:len(lines)-1])
	}
	for i, line := range lines {
		lines[i] = llmUnbold(line)
	}
	lines = llmTrimBlank(lines)
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// llmFencedLines is the contents of lines' code fences, joined with a
// blank line between them, if there are any. An unclosed fence keeps
// what follows it.
func llmFencedLines(lines []string) ([]string, bool) {
	var out []string
	in, found := false, false
	for _, line := range lines {
		if llmFenceLine(line) {
			if in && len(out) > 0 {
				out = append(out, "")
			}
			in, found = !in, true
			continue
		}
		if in {
			out = append(out, line)
		}
	}
	return out, found
}

func llmFenceLine(line string) bool {
	line = strings.TrimSpace(line)
	return strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~")
}

// llmTrimBlank takes blank lines off both ends.
func llmTrimBlank(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// llmPreambleLine tells whether line talks about the answer instead of
// being the script: "Here is…", "Sure!", a heading over the answer, and
// the like. A line that could be Fountain (llmFountainStart) never is.
func llmPreambleLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || llmFountainStart(trimmed) {
		return false
	}
	lower := strings.ToLower(trimmed)
	for _, start := range []string{
		"here is", "here's", "here you go", "sure", "certainly", "of course",
		"below is", "the following is", "i've written", "i have written",
		"i've created", "i have created",
	} {
		if strings.HasPrefix(lower, start) {
			return true
		}
	}
	// a label over the answer: "Fountain outline:", "Outline and first scene:"
	if strings.HasSuffix(trimmed, ":") {
		for _, word := range []string{"fountain", "outline", "script", "screenplay", "scene", "title page"} {
			if strings.Contains(lower, word) {
				return true
			}
		}
	}
	return false
}

// llmSignOffLine tells whether line is the model signing off after the
// script.
func llmSignOffLine(line string) bool {
	lower := strings.ToLower(strings.TrimSpace(line))
	for _, start := range []string{
		"let me know", "i hope this", "i hope you", "would you like",
		"feel free to", "happy writing", "good luck with",
	} {
		if strings.HasPrefix(lower, start) {
			return true
		}
	}
	return false
}

// llmFountainStart tells whether line plainly starts Fountain: a title
// page's key, a section, a synopsis, a scene heading, a transition, a
// note, a forced element. It keeps llmPreambleLine from eating the
// script's own first line.
func llmFountainStart(line string) bool {
	upper := strings.ToUpper(line)
	switch {
	case strings.HasPrefix(line, "#"), strings.HasPrefix(line, "= "),
		strings.HasPrefix(line, ">"), strings.HasPrefix(line, "[["),
		strings.HasPrefix(line, "/*"), strings.HasPrefix(line, "@"),
		strings.HasPrefix(line, "~"), strings.HasPrefix(line, "==="):
		return true
	case strings.HasPrefix(line, ".") && !strings.HasPrefix(line, "..") && line == upper:
		return true // a forced scene heading
	}
	for _, start := range []string{"INT.", "EXT.", "EST.", "INT/EXT", "I/E", "INT ", "EXT "} {
		if strings.HasPrefix(upper, start) {
			return true
		}
	}
	if key, _, ok := strings.Cut(line, ":"); ok {
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "title", "credit", "author", "authors", "draft date", "contact", "source", "copyright":
			return true
		}
	}
	return false
}

// llmUnbold takes markdown bold off a whole line that is Fountain under
// it ("**INT. HOUSE - DAY**"), and leaves every other line alone.
func llmUnbold(line string) string {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) > 4 && strings.HasPrefix(trimmed, "**") && strings.HasSuffix(trimmed, "**") {
		if inner := strings.TrimSpace(trimmed[2 : len(trimmed)-2]); llmFountainStart(inner) {
			return inner
		}
	}
	return line
}

// llmMarkdownPromptMessages is New from a Writing Prompt's ask in a Markdown
// document: an outline and an opening in Markdown, to draft or
// novelize from. The template is llmMarkdownTemplates' English name.
func llmMarkdownPromptMessages(template, premise, genre, characters string) []llmMessage {
	shape := "Shape: a short story. Begin with a \"# \" title of your own from the premise, then \"## Outline\" with five to eight \"- \" beats, each one or two concrete sentences saying what happens and what changes; then \"## Opening\" with the first scene written in full as prose, ending on a turn or an image that pulls the rest in. After the opening, beats only."
	switch strings.ToLower(strings.TrimSpace(template)) {
	case "novel chapter":
		shape = "Shape: a novel chapter. Begin with a \"# \" title, then \"## Outline\" with the chapter's beats as \"- \" items and a line on where the chapter sits in the book; then \"## Opening\" with the chapter's first pages written in full as prose, in a settled narrative voice, ending mid-movement. After the opening, beats only."
	case "essay or article":
		shape = "Shape: an essay or article. Begin with a \"# \" title, then \"## Outline\" with the argument's steps as \"- \" items, each naming its evidence or example; then \"## Opening\" with the first paragraphs written in full, opening on the concrete case the argument grows from. After the opening, steps only."
	case "outline and notes":
		shape = "Shape: an outline with working notes. Begin with a \"# \" title, then \"## Outline\" with \"### \" parts and \"- \" beats under them, then \"## Notes\" with what to research, decide or keep in mind, as \"- \" items. No written-out opening: the outline itself is the draft to work from."
	}
	system := "You are a writer helping another writer start a piece. " +
		"Answer with Markdown text only: no code fences around it, no preamble, no explanation before or after. " +
		shape + " " +
		"Use the characters named, with their names as given, and invent only the minor people a scene needs. " +
		"Keep faith with the premise; where it is silent, choose the concrete over the generic. " +
		"Write in the language of the premise."
	if strings.TrimSpace(genre) == "" {
		genre = "(not specified: choose the genre the premise asks for, and commit to it)"
	}
	if strings.TrimSpace(characters) == "" {
		characters = "(not specified: invent the few people the piece needs, and name them in the outline)"
	}
	user := "Kind of piece: " + strings.TrimSpace(template) + "\n" +
		"Genre: " + strings.TrimSpace(genre) + "\n" +
		"Characters: " + strings.TrimSpace(characters) + "\n\n" +
		"Premise:\n" + strings.TrimSpace(premise)
	return []llmMessage{
		{Role: "system", Content: system},
		{Role: "user", Content: user},
	}
}

// llmCleanMarkdown is a model's answer as Markdown: a fence around
// the whole of it taken off, a chat preamble or sign-off dropped.
// Headings and lists are the document's own and stay.
func llmCleanMarkdown(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if fenced, found := llmFencedLines(lines); found {
		lines = fenced
	}
	lines = llmTrimBlank(lines)
	for len(lines) > 0 && llmPreambleLine(lines[0]) && !strings.HasPrefix(strings.TrimSpace(lines[0]), "#") {
		lines = llmTrimBlank(lines[1:])
	}
	for len(lines) > 0 && llmSignOffLine(lines[len(lines)-1]) {
		lines = llmTrimBlank(lines[:len(lines)-1])
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}
