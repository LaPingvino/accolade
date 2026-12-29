// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Downloadable dictionaries, for the web (no system hunspell
// there) and desktops without one: wooorm/dictionaries' hunspell
// files, fetched only when the writer asks, licence shown before
// the download and kept beside the files. Each dictionary keeps
// its original licence (the collection itself is MIT); nothing
// is bundled with Accolade. Stored in the config folder's
// dictionaries/ — in the browser, browser storage — where
// spellLanguages finds them first.

type spellCatalogueEntry struct {
	Code, Name, Licence string
}

var spellCatalogue = []spellCatalogueEntry{
	{"en", "English", "MIT AND BSD"},
	{"en-GB", "English (United Kingdom)", "MIT AND BSD"},
	{"nl", "Dutch", "BSD-3-Clause OR CC-BY-3.0"},
	{"pt-PT", "Portuguese (Portugal)", "GPL-2.0 OR LGPL-2.1 OR MPL-1.1"},
	{"pt", "Portuguese (Brazil)", "LGPL-3.0 OR MPL-2.0"},
	{"de", "German", "GPL-2.0 OR GPL-3.0"},
	{"fr", "French", "MPL-2.0"},
	{"es", "Spanish", "GPL-3.0 OR LGPL-3.0 OR MPL-1.1"},
	{"it", "Italian", "GPL-3.0"},
	{"eo", "Esperanto", "GPL-2.0"},
	{"ca", "Catalan", "GPL-2.0 OR LGPL-2.1"},
	{"da", "Danish", "GPL-2.0 OR LGPL-2.1 OR MPL-1.1"},
	{"sv", "Swedish", "LGPL-3.0"},
	{"pl", "Polish", "GPL-3.0 OR LGPL-3.0 OR MPL-2.0"},
	{"ru", "Russian", "BSD-3-Clause"},
	{"uk", "Ukrainian", "GPL-3.0"},
	{"tr", "Turkish", "MIT"},
	{"fa", "Persian", "Apache-2.0"},
	{"he", "Hebrew", "AGPL-3.0"},
	{"ko", "Korean", "GPL-2.0 OR LGPL-2.1 OR MPL-1.1"},
}

func (c spellCatalogueEntry) dicURL() string {
	return "https://raw.githubusercontent.com/wooorm/dictionaries/main/dictionaries/" + c.Code + "/index.dic"
}
func (c spellCatalogueEntry) affURL() string {
	return "https://raw.githubusercontent.com/wooorm/dictionaries/main/dictionaries/" + c.Code + "/index.aff"
}
func (c spellCatalogueEntry) licenceURL() string {
	return "https://raw.githubusercontent.com/wooorm/dictionaries/main/dictionaries/" + c.Code + "/license"
}

// spellDownload fetches one catalogue dictionary (.dic, .aff and
// its licence) into the config dictionaries folder, atomically
// per file. lang is the stored name (en, pt-PT, …), which
// spellLanguages then lists.
func spellDownload(ctx context.Context, c spellCatalogueEntry) error {
	dir := filepath.Join(getConfigDir(), "dictionaries")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range []struct{ url, name string }{
		{c.dicURL(), c.Code + ".dic"},
		{c.affURL(), c.Code + ".aff"},
		{c.licenceURL(), c.Code + ".license"},
	} {
		data, err := spellFetch(ctx, f.url)
		if err != nil {
			if strings.HasSuffix(f.name, ".license") {
				continue // a missing licence file must not lose the dictionary; the catalogue names it
			}
			return err
		}
		if err := writeFileAtomic(filepath.Join(dir, f.name), data); err != nil {
			return err
		}
	}
	return nil
}

func spellFetch(ctx context.Context, url string) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(T("Could not download the dictionary: %s"), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(T("Could not download the dictionary: the server answered %s."), resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}
