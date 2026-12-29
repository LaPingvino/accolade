// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// LanguageTool, for advanced checking, only when the writer asks
// and only after its settings say where the text goes: the
// public API (api.languagetool.org, free, 20KB a request, no
// automated requests — a check is one explicit ask) or the
// writer's own server. Off by default; nothing is sent while
// writing. https://languagetool.org

const (
	ltEnabledPref = "languagetool-enabled"
	ltBasePref    = "languagetool-base-url"
	ltLangPref    = "languagetool-language"
	ltPublicBase  = "https://api.languagetool.org/v2"
	ltMaxBytes    = 20000 // the public API's per-request limit
)

type ltMatch struct {
	Message      string
	Offset       int // in runes of the text sent
	Length       int
	Replacements []string
}

// languageToolCheck sends text to base+"/check" (form POST, as
// the API asks) and returns its matches. Text over the public
// limit is refused before sending, whoever the server is: a
// screenplay is checked in pieces the writer chooses, not whole.
func languageToolCheck(ctx context.Context, base, language, text string) ([]ltMatch, error) {
	if len(text) > ltMaxBytes {
		return nil, errors.New(T("That is more text than one LanguageTool check takes (20KB). Select a scene or a passage and check that."))
	}
	if strings.TrimSpace(text) == "" {
		return nil, errors.New(T("There is no text to check."))
	}
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		base = ltPublicBase
	}
	if language == "" {
		language = "auto"
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	form := url.Values{"text": {text}, "language": {language}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/check", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, errors.New(T("The LanguageTool address could not be used."))
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(T("Could not reach LanguageTool: %s"), err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(T("LanguageTool answered %s."), resp.Status)
	}
	var reply struct {
		Matches []struct {
			Message      string `json:"message"`
			Offset       int    `json:"offset"`
			Length       int    `json:"length"`
			Replacements []struct {
				Value string `json:"value"`
			} `json:"replacements"`
		} `json:"matches"`
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		return nil, errors.New(T("LanguageTool answered in a shape Accolade could not read."))
	}
	var out []ltMatch
	for _, m := range reply.Matches {
		match := ltMatch{Message: m.Message, Offset: m.Offset, Length: m.Length}
		for _, r := range m.Replacements {
			match.Replacements = append(match.Replacements, r.Value)
		}
		out = append(out, match)
	}
	return out, nil
}
