// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"encoding/xml"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// upstreamMimeTypes are the types shared-mime-info already knows for
// extensions Open reads: named in the desktop file, not redefined in
// Accolade's own mime XML.
var upstreamMimeTypes = map[string]string{
	".pdf":      "application/pdf",
	".txt":      "text/plain",
	".md":       "text/markdown",
	".markdown": "text/markdown",
	".opml":     "text/x-opml+xml",
	".toml":     "application/toml",
	".html":     "text/html",
	".htm":      "text/html",
}

// A format Open learns must show up in the file associations too, or a
// file manager offers only the other program for it (a .fdr showed
// only Final Draft). This keeps the code's open extensions, the
// shared-mime-info XML, the desktop entry, the Windows installer's
// Open With list and FyneApp.toml's CanOpen list (which fyne package
// writes into the tarball's generated desktop file) in step.
func TestPackagingMimeTypesCoverOpenExtensions(t *testing.T) {
	var info struct {
		Types []struct {
			Type  string `xml:"type,attr"`
			Globs []struct {
				Pattern string `xml:"pattern,attr"`
			} `xml:"glob"`
		} `xml:"mime-type"`
	}
	b, err := os.ReadFile("packaging/linux/accolade-fountain.xml")
	if err != nil {
		t.Fatal(err)
	}
	if err := xml.Unmarshal(b, &info); err != nil {
		t.Fatal(err)
	}
	globbed := map[string]string{} // extension -> type
	var ownTypes []string
	for _, mt := range info.Types {
		ownTypes = append(ownTypes, mt.Type)
		for _, g := range mt.Globs {
			globbed[strings.TrimPrefix(g.Pattern, "*")] = mt.Type
		}
	}

	desktop, err := os.ReadFile("packaging/linux/accolade.desktop")
	if err != nil {
		t.Fatal(err)
	}
	declared := declaredMimeTypes(string(desktop))
	if len(declared) == 0 {
		t.Fatal("accolade.desktop declares no MimeType")
	}
	for _, mt := range ownTypes {
		if !slices.Contains(declared, mt) {
			t.Errorf("mime XML defines %s but accolade.desktop does not declare it", mt)
		}
	}
	for _, mt := range declared {
		if slices.Contains(ownTypes, mt) {
			continue
		}
		if !slices.Contains(slices.Collect(maps.Values(upstreamMimeTypes)), mt) {
			t.Errorf("accolade.desktop declares %s, defined neither in the mime XML nor upstream", mt)
		}
	}

	fyneApp, err := os.ReadFile("FyneApp.toml")
	if err != nil {
		t.Fatal(err)
	}
	canOpen := canOpenMimeTypes(string(fyneApp))
	if !slices.Equal(canOpen, declared) {
		t.Errorf("FyneApp.toml CanOpen MimeTypes %v do not match accolade.desktop MimeType %v", canOpen, declared)
	}

	iss, err := os.ReadFile("packaging/windows/accolade.iss")
	if err != nil {
		t.Fatal(err)
	}

	// .lex opens as a screenplay format too; it joins baseOpenExtensions
	// with that work, and its association is ready either way.
	exts := slices.Concat(baseOpenExtensions, []string{".lex"})
	for _, ext := range exts {
		mt, own := globbed[ext]
		if !own {
			var ok bool
			mt, ok = upstreamMimeTypes[ext]
			if !ok {
				t.Errorf("Open reads %s but no mime type covers it", ext)
				continue
			}
		}
		if !slices.Contains(declared, mt) {
			t.Errorf("Open reads %s (%s) but accolade.desktop does not declare it", ext, mt)
		}
		if _, generic := upstreamMimeTypes[ext]; !generic &&
			!strings.Contains(string(iss), `Software\Classes\`+ext+`\OpenWithProgids`) {
			t.Errorf("Open reads %s but the Windows installer has no Open With for it", ext)
		}
	}
}

// mimeList splits a ;-separated mime list, dropping whitespace:
// on a Windows checkout the line ends \r\n, and an unstripped \r
// after the trailing ; read as a mime type of its own.
func mimeList(rest string) []string {
	return strings.FieldsFunc(strings.Trim(strings.TrimSpace(rest), `"`),
		func(r rune) bool { return r == ';' || r == ' ' || r == '\t' || r == '\r' })
}

// declaredMimeTypes is the desktop entry's MimeType= list.
func declaredMimeTypes(desktop string) []string {
	var declared []string
	for _, line := range strings.Split(desktop, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "MimeType="); ok {
			declared = mimeList(rest)
		}
	}
	return declared
}

// canOpenMimeTypes is FyneApp.toml's [CanOpen] MimeTypes list.
func canOpenMimeTypes(fyneApp string) []string {
	var canOpen []string
	for _, line := range strings.Split(fyneApp, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "MimeTypes = "); ok {
			canOpen = mimeList(rest)
		}
	}
	return canOpen
}

// The packaging files as a Windows checkout delivers them: CRLF
// line endings must not leak \r into the mime lists (it read as a
// declared type defined nowhere, failing Test on windows-latest).
func TestPackagingMimeTypesCRLF(t *testing.T) {
	desktop := "[Desktop Entry]\r\nMimeType=text/x-fountain;application/x-fdr;\r\n"
	if got, want := declaredMimeTypes(desktop),
		[]string{"text/x-fountain", "application/x-fdr"}; !slices.Equal(got, want) {
		t.Errorf("declaredMimeTypes CRLF: got %q, want %q", got, want)
	}
	fyneApp := "[CanOpen]\r\nMimeTypes = \"text/x-fountain;application/x-fdr;\"\r\n"
	if got, want := canOpenMimeTypes(fyneApp),
		[]string{"text/x-fountain", "application/x-fdr"}; !slices.Equal(got, want) {
		t.Errorf("canOpenMimeTypes CRLF: got %q, want %q", got, want)
	}
}
