// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/LaPingvino/lexington/production"

	"github.com/LaPingvino/lexington/celtx"
	"github.com/LaPingvino/lexington/cli"
	"github.com/LaPingvino/lexington/rules"
)

// Other programs' screenplays (Fade In, Trelby, KIT Scenarist, and what
// Lexington reads next) open, import and save through Lexington's own
// list of the formats it reads (cli.Inputs) and writes (cli.Formats):
// a format Lexington learns shows up here by itself. Fountain, Final
// Draft and PDF have ways in of their own (window.go's importFile; Final
// Draft 5–7's .fdr is one of these, but opens through importFile as its
// FDX), and Lexington's lex is no one's script.

// otherFormat is the other program's format a file is in, by its name.
func otherFormat(path string) (cli.InputFormat, bool) {
	f, ok := cli.InputFor(path)
	if !ok {
		return f, false
	}
	switch f.Key {
	case "fountain", "fdx", "pdf", "lex":
		return f, false
	}
	return f, true
}

// otherFormatExts are the other programs' formats' extensions.
func otherFormatExts() []string {
	var out []string
	for _, f := range cli.Inputs {
		if _, ok := otherFormat("x" + f.Exts[0]); ok {
			out = append(out, f.Exts...)
		}
	}
	return out
}

// otherSaveFormat is the other program's format Save As writes a file in,
// by its name: one Lexington reads and writes.
func otherSaveFormat(path string) (cli.Format, bool) {
	in, ok := otherFormat(path)
	if !ok {
		return cli.Format{}, false
	}
	return cli.FormatFor(in.Key)
}

// readOtherFormat reads another program's screenplay as Fountain text,
// written to be read in lang (the script's language).
func readOtherFormat(path string, lang rules.Language) (string, error) {
	sp, err := cli.ReadScreenplay(context.Background(), path, cli.Options{ConfigFile: lexingtonConfig()})
	if err != nil {
		return "", err
	}
	return writeFountain(sp, lang)
}

// readCeltx reads a Celtx project's first script as Fountain text written
// to be read in lang, with its tags (breakdown_io.go) as Accolade's and
// the format its kind is laid out in ("" the screenplay's): what
// Lexington reads of it (cli's readCeltx and celtxDefaults).
func readCeltx(path string, lang rules.Language) (string, production.Breakdown, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", production.Breakdown{}, "", err
	}
	p, err := celtx.Open(data)
	if err != nil {
		return "", production.Breakdown{}, "", fmt.Errorf(T("could not read the Celtx project: %w"), err)
	}
	sc, err := p.Script("")
	if err != nil {
		return "", production.Breakdown{}, "", fmt.Errorf(T("could not read the Celtx project: %w"), err)
	}
	s, set, byRow, err := p.Read(sc)
	if err != nil {
		return "", production.Breakdown{}, "", fmt.Errorf(T("could not read the Celtx project: %w"), err)
	}
	text, err := writeFountain(s, lang)
	if err != nil {
		return "", production.Breakdown{}, "", err
	}
	tags, _ := production.CeltxBreakdown(s, set, byRow, text, breakdownScript(text, englishScenes))
	return text, tags, sc.Format, nil
}

// saveOtherCopy is Save As to another program's format: the script
// written there through Lexington, the window going on with its own file
// (that program's format holds less than Fountain: writing it on every
// save would lose what it has no place for). It keeps all of it, what the
// program has no place for as Fountain's markers (writer.Roundtrip, the
// job's zero mode), so that the copy reads back whole; Export… writes a
// clean one (export_mode.go).
func (w *MainWindow) saveOtherCopy(path string, f cli.Format) {
	content := w.textEditor.Text()
	j := w.layoutJob()
	if f.Key == "celtx" { // its Cast, Props and Sound as Celtx's tags
		j = w.withBreakdown(j, content, f.Key)
	}
	noteOutput()
	if err := exportAs(content, path, f.Key, j); err != nil {
		w.setStatus(T("Could not save %s: %s", filepath.Base(path), err.Error()))
		return
	}
	keeps := T("this window")
	if w.currentFile != "" {
		keeps = filepath.Base(w.currentFile)
	}
	w.setStatus(T("Saved a copy as %s: %s; %s stays the script you write in", f.Name, filepath.Base(path), keeps))
}

// isOtherExt tells whether an extension is another program's format's.
func isOtherExt(ext string) bool {
	return slices.Contains(otherFormatExts(), strings.ToLower(ext))
}
