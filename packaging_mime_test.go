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
	var declared []string
	for _, line := range strings.Split(string(desktop), "\n") {
		if rest, ok := strings.CutPrefix(line, "MimeType="); ok {
			declared = strings.FieldsFunc(rest, func(r rune) bool { return r == ';' })
		}
	}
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
	var canOpen []string
	for _, line := range strings.Split(string(fyneApp), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "MimeTypes = "); ok {
			canOpen = strings.FieldsFunc(strings.Trim(rest, `"`), func(r rune) bool { return r == ';' })
		}
	}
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
