// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/versions"
)

// The revision chain over history.toml (the versions model is
// Lexington's; the chain is Accolade's): the official line's sent-out
// versions, each after the ones it is based on; another line's set no
// colour until its line is made official.
func TestRevisionChainOfficialLine(t *testing.T) {
	m := memExtras{}
	for _, id := range []string{"w", "b", "p", "x"} {
		m["assets/drafts/"+id+"/text.fountain"] = []byte("INT. HOUSE - DAY\n\n" + strings.Repeat(id+" acts.\n\n", 3))
	}
	const file = `version = 1
official = "me"
[[versions]]
id = "w"
kind = "sent"
line = "me"
colour = "White"
date = 2026-11-01T10:00:00Z
snapshot = "assets/drafts/w/text.fountain"
[[versions]]
id = "x"
kind = "sent"
line = "office"
colour = "Goldenrod"
parents = ["w"]
date = 2026-11-02T10:00:00Z
snapshot = "assets/drafts/x/text.fountain"
[[versions]]
id = "p"
kind = "sent"
line = "me"
colour = "Pink"
parents = ["b"]
date = 2026-11-04T10:00:00Z
snapshot = "assets/drafts/p/text.fountain"
[[versions]]
id = "b"
kind = "sent"
line = "me"
colour = "Blue"
parents = ["w"]
date = 2026-11-03T10:00:00Z
snapshot = "assets/drafts/b/text.fountain"
`
	m[versions.HistoryName] = []byte(file)
	sets := func() []string {
		t.Helper()
		c, err := readRevisionChain(m)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, is := range c.issues {
			out = append(out, is.set.Name)
		}
		return out
	}
	// Pink is kept before Blue in the file, but based on it
	if got := sets(); !reflect.DeepEqual(got, []string{"White", "Blue", "Pink"}) {
		t.Errorf("sets %v", got)
	}
	is, _ := versions.ReadIssues(m)
	if len(is) != 3 || is[2].ID != "p" {
		t.Errorf("issues %v", is)
	}
	// the office's line made official
	m[versions.HistoryName] = []byte(strings.Replace(file, `official = "me"`, `official = "office"`, 1))
	if got := sets(); !reflect.DeepEqual(got, []string{"Goldenrod"}) {
		t.Errorf("the office's sets %v", got)
	}
	// none named: two lines sent out, so it says which to name
	m[versions.HistoryName] = []byte(strings.Replace(file, `official = "me"`, ``, 1))
	if _, err := readRevisionChain(m); err == nil || !strings.Contains(err.Error(), "official =") {
		t.Errorf("no official line named: %v", err)
	}
	// re-based: Blue after Pink now
	m[versions.HistoryName] = []byte(strings.Replace(strings.Replace(file, `parents = ["b"]`, `parents = ["w"]`, 1), `parents = ["w"]
date = 2026-11-03`, `parents = ["p"]
date = 2026-11-03`, 1))
	if got := sets(); !reflect.DeepEqual(got, []string{"White", "Pink", "Blue"}) {
		t.Errorf("re-based: %v", got)
	}
}
