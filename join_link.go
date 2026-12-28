// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/LaPingvino/accolade/internal/collab"
)

// Joining from outside (Joop, 2026-12-07: "a --join cli command for gui
// and tui, so you can immediately join a shared session, and maybe
// recognize it also when reading a link instead of a file, so you can
// assign a protocol link with the program properly"):
//
//   - accolade --join <link|key> joins at once, in the window or the
//     terminal; --join alone asks for the link;
//   - a shared script's link where a file would go joins instead of
//     opening a file: the web link (https://…#k=…), Accolade's own link
//     (accolade://join#k=…) or a key alone, when no file has its name;
//   - accolade:// is registered as Accolade's own link with the system
//     (packaging/), so the "Open in Accolade" link that sharing offers
//     beside the web link opens here.
//
// There is no single running Accolade to hand a link to: each start is a
// process of its own, so a link opened while Accolade runs joins in a
// new window (or terminal).

// appScheme is Accolade's own link scheme.
const appScheme = "accolade"

// appLink is the "Open in Accolade" link for a key: the web link's key
// and its flags (&follow) under Accolade's own scheme.
func appLink(k collab.Key) string { return appScheme + "://join#k=" + k.String() }

// appLinkRE is Accolade's own join link: accolade:join or
// accolade://join, a slash or not, and the key after ?k= or #k=.
var appLinkRE = regexp.MustCompile(`(?i)^accolade:(//)?join/?[?#]k=`)

// parseJoin reads a shared script's key from what a writer gives to
// join it: the web link, Accolade's own link or the key alone, and
// whether it is the follow-only viewer's link. An accolade: link must be
// a join link with a whole key; the rest is collab.ParseKey's (which
// ignores what a chat adds around a link).
func parseJoin(arg string) (collab.Key, bool, error) {
	arg = strings.TrimSpace(arg)
	if hasScheme(arg, appScheme) && !appLinkRE.MatchString(arg) {
		return collab.Key{}, false, errors.New(T("This accolade: link is not a shared script's link"))
	}
	k, err := collab.ParseKey(arg)
	if err != nil {
		return k, false, err
	}
	return k, isFollowLink(arg), nil
}

// isJoinArg reports whether arg, where a file would go, is a shared
// script to join: anything under accolade: (a broken one is refused by
// parseJoin, never opened as a file), a web link with the key (#k=), or
// a key alone when no file of that name exists (exists).
func isJoinArg(arg string, exists func(string) bool) bool {
	switch {
	case hasScheme(arg, appScheme):
		return true
	case hasScheme(arg, "https") || hasScheme(arg, "http"):
		return strings.Contains(arg, "#k=") || strings.Contains(arg, "?k=")
	case strings.Contains(arg, "#k="): // a link without its https:// (as before)
		return exists == nil || !exists(arg)
	case isBareKey(arg):
		return exists == nil || !exists(arg)
	}
	return false
}

// isBareKey reports whether arg is a key alone. One in 64 starts with a
// dash (base64url), and is a key all the same: no flag is that long.
func isBareKey(arg string) bool {
	if len(arg) != len(collab.Key{}.String()) || strings.ContainsAny(arg, " \t\r\n") {
		return false
	}
	_, err := collab.ParseKey(arg)
	return err == nil
}

// hasScheme reports whether s is a URL with the scheme (any case).
func hasScheme(s, scheme string) bool {
	return len(s) > len(scheme) && s[len(scheme)] == ':' && strings.EqualFold(s[:len(scheme)], scheme)
}

// fileArg is the path a file:// URL names (a desktop launcher's %U may
// pass files so); any other argument stays as it is.
func fileArg(arg string) string {
	if !hasScheme(arg, "file") {
		return arg
	}
	u, err := url.Parse(arg)
	if err != nil || u.Path == "" || (u.Host != "" && u.Host != "localhost") {
		return arg
	}
	p := u.Path
	if len(p) > 2 && p[0] == '/' && p[2] == ':' { // /C:/Users/…: Windows' drive
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

// startJoin is a join asked for on the command line: --join and its link
// ("" asks for it), or a link where the file would go.
type startJoin struct {
	on   bool
	link string
}

// joinArgs takes the join out of the command line: --join <link>,
// --join=<link>, --join alone (before --tui, --gui or nothing), or else
// the first argument that is a shared script's link (isJoinArg; not
// among Lexington's options). The
// link after --join is taken whatever it looks like: a key may start
// with a dash. The rest of args stays as it was, files with file://
// made paths.
func joinArgs(args []string, exists func(string) bool) ([]string, startJoin) {
	var j startJoin
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--join" || a == "-join":
			j.on = true
			if i+1 < len(args) && !frontFlag(args[i+1]) {
				i++
				j.link = args[i]
			}
		case strings.HasPrefix(a, "--join=") || strings.HasPrefix(a, "-join="):
			j.on = true
			_, j.link, _ = strings.Cut(a, "=")
		default:
			rest = append(rest, fileArg(a))
		}
	}
	if j.on {
		return rest, j
	}
	for _, a := range rest { // Lexington's command line: its own arguments
		if strings.HasPrefix(a, "-") && !frontFlag(a) && !isBareKey(a) {
			return rest, j
		}
	}
	for i, a := range rest {
		if isJoinArg(a, exists) {
			return append(rest[:i:i], rest[i+1:]...), startJoin{on: true, link: a}
		}
	}
	return rest, j
}

// frontFlag reports whether a is --tui or --gui (which --join never
// takes as its link).
func frontFlag(a string) bool {
	switch a {
	case "--tui", "-tui", "--gui", "-gui":
		return true
	}
	return false
}
