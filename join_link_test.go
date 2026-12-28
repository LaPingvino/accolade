// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LaPingvino/accolade/internal/collab"
)

// Every form of a shared script's link and key reads back as its key
// (and the follow link as a viewer's); garbage is refused.
func TestParseJoin(t *testing.T) {
	key, _ := collab.NewKey()
	ks := key.String()
	for _, c := range []struct {
		arg    string
		follow bool
	}{
		{shareLink(key), false},
		{followLink(key), true},
		{appLink(key), false},
		{appLink(key) + followFlag, true},
		{"accolade:join?k=" + ks, false},
		{"accolade://join?k=" + ks, false},
		{"accolade://join/#k=" + ks, false},
		{"accolade://join/?k=" + ks + "&follow", true},
		{"ACCOLADE://Join#k=" + ks, false},
		{"  " + appLink(key) + "\n", false},
		{ks, false},
		{"(" + shareLink(key) + ").", false},
	} {
		k, follow, err := parseJoin(c.arg)
		if err != nil || k != key || follow != c.follow {
			t.Errorf("parseJoin(%q) = %v, follow %v, %v", c.arg, k == key, follow, err)
		}
	}
	for _, bad := range []string{
		"", "hello", "film.fountain", "accolade:", "accolade://", "accolade://join",
		"accolade://join#k=", "accolade://join#k=" + ks[:20], "accolade://open#k=" + ks,
		"accolade://joinx#k=" + ks, "accolade:evil?k=" + ks, "https://example.com/#k=zz",
		ks[:42], ks[:30] + "!" + ks[31:],
	} {
		if _, _, err := parseJoin(bad); err == nil {
			t.Errorf("parseJoin(%q) took it", bad)
		}
	}
	if !strings.HasPrefix(appLink(key), "accolade://join#k=") {
		t.Errorf("appLink %q", appLink(key))
	}
}

// Where a file would go: links join, a key alone joins unless a file has
// its name, files stay files.
func TestIsJoinArg(t *testing.T) {
	key, _ := collab.NewKey()
	ks := key.String()
	none := func(string) bool { return false }
	all := func(string) bool { return true }
	for _, c := range []struct {
		arg    string
		exists func(string) bool
		want   bool
	}{
		{shareLink(key), none, true},
		{followLink(key), all, true},
		{appLink(key), all, true},
		{"accolade:anything", none, true}, // refused by parseJoin, never a file
		{ks, none, true},
		{ks, all, false}, // a file of that name: the file
		{"film.fountain", none, false},
		{"lapingvino.github.io/accolade/#k=" + ks, none, true},
		{"draft#k=1.fountain", all, false},
		{"https://example.com/film.fountain", none, false},
		{"/home/a/" + ks, none, false},
		{ks[:42] + ".", none, false},
		{"-" + ks[1:], none, true}, // a dash first: one key in 64
		{"-" + ks[1:], all, false},
		{"-" + ks[1:42], none, false},
		{"", none, false},
	} {
		if got := isJoinArg(c.arg, c.exists); got != c.want {
			t.Errorf("isJoinArg(%q) = %v", c.arg, got)
		}
	}
}

// A launcher's file:// URL is the file's path.
func TestFileArg(t *testing.T) {
	for in, want := range map[string]string{
		"file:///home/a%20b/x.fountain":     filepath.FromSlash("/home/a b/x.fountain"),
		"file://localhost/tmp/y.fountain":   filepath.FromSlash("/tmp/y.fountain"),
		"FILE:///C:/Users/j/z.fountain":     filepath.FromSlash("C:/Users/j/z.fountain"),
		"file://otherhost/x.fountain":       "file://otherhost/x.fountain",
		"x.fountain":                        "x.fountain",
		"https://example.com/x.fountain":    "https://example.com/x.fountain",
		"accolade://join#k=file:///nothing": "accolade://join#k=file:///nothing",
	} {
		if got := fileArg(in); got != want {
			t.Errorf("fileArg(%q) = %q, want %q", in, got, want)
		}
	}
}

// The command line's join: --join and its link in each form, alone, next
// to --tui, a key starting with a dash, a link where the file would go;
// Lexington's options and files untouched.
func TestJoinArgs(t *testing.T) {
	key, _ := collab.NewKey()
	link := shareLink(key)
	dashKey := "-" + key.String()[1:]
	none := func(string) bool { return false }
	for _, c := range []struct {
		args []string
		rest []string
		join startJoin
	}{
		{nil, []string{}, startJoin{}},
		{[]string{"film.fountain"}, []string{"film.fountain"}, startJoin{}},
		{[]string{"--join"}, []string{}, startJoin{on: true}},
		{[]string{"-join"}, []string{}, startJoin{on: true}},
		{[]string{"--join", link}, []string{}, startJoin{true, link}},
		{[]string{"--join=" + link}, []string{}, startJoin{true, link}},
		{[]string{"--join", "--tui"}, []string{"--tui"}, startJoin{on: true}},
		{[]string{"--tui", "--join", link}, []string{"--tui"}, startJoin{true, link}},
		{[]string{"--join", dashKey}, []string{}, startJoin{true, dashKey}},
		{[]string{"--join", "garbage"}, []string{}, startJoin{true, "garbage"}},
		{[]string{link}, []string{}, startJoin{true, link}},
		{[]string{"--tui", appLink(key)}, []string{"--tui"}, startJoin{true, appLink(key)}},
		{[]string{"a.fountain", key.String()}, []string{"a.fountain"}, startJoin{true, key.String()}},
		{[]string{"accolade:garbage"}, []string{}, startJoin{true, "accolade:garbage"}},
		{[]string{"file:///tmp/a%20b.fountain"}, []string{filepath.FromSlash("/tmp/a b.fountain")}, startJoin{}},
		{[]string{"-i", key.String(), "-o", "x.pdf"}, []string{"-i", key.String(), "-o", "x.pdf"}, startJoin{}},
		// one key in 64 starts with a dash: alone it joins all the same
		{[]string{dashKey}, []string{}, startJoin{true, dashKey}},
		{[]string{"a.fountain", dashKey}, []string{"a.fountain"}, startJoin{true, dashKey}},
		{[]string{"--tui", dashKey}, []string{"--tui"}, startJoin{true, dashKey}},
		{[]string{"-i", dashKey, "-o", "x.pdf"}, []string{"-i", dashKey, "-o", "x.pdf"}, startJoin{}},
		{[]string{"-x"}, []string{"-x"}, startJoin{}},
	} {
		rest, j := joinArgs(c.args, none)
		if !slices.Equal(rest, c.rest) || j != c.join {
			t.Errorf("joinArgs(%q) = %q, %+v; want %q, %+v", c.args, rest, j, c.rest, c.join)
		}
	}
}

// The desktop file opens Accolade's own links, files as URLs; Windows' installer registers the scheme.
func TestDesktopFileHandlesLinks(t *testing.T) {
	// files by path (%F: a file on a network share opens as the file
	// manager mounted it); the link in its own, hidden entry (%u)
	for file, wants := range map[string][]string{
		"packaging/linux/accolade.desktop":      {"\nExec=accolade %F\n", "text/x-fountain;"},
		"packaging/linux/accolade-link.desktop": {"\nExec=accolade %u\n", "MimeType=x-scheme-handler/accolade;", "NoDisplay=true"},
	} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(b), "\r\n", "\n") // a Windows checkout's line ends
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s has no %q", file, want)
			}
		}
	}
	b, _ := os.ReadFile("packaging/windows/accolade.iss")
	for _, want := range []string{`Software\Classes\accolade"; ValueType: string; ValueName: "URL Protocol"`, `Software\Classes\accolade\shell\open\command`, `Software\Classes\accolade"; ValueType: string; ValueName: ""; ValueData: "URL:Accolade shared script"; Flags: uninsdeletekey`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("accolade.iss has no %q", want)
		}
	}
}
