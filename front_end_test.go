// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import "testing"

// accolade starts in the terminal only when it was started in one and
// there is no display to open the window on (or one that refuses), or
// --tui says so; --gui, a pipe, a launcher always get the window.
func TestChooseTUI(t *testing.T) {
	env := func(kv ...string) func(string) string {
		m := map[string]string{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return func(k string) string { return m[k] }
	}
	works := func() bool { return true }
	refused := func() bool { return false }
	for _, c := range []struct {
		name      string
		e         frontEnv
		tui, says bool
	}{
		{"linux desktop", frontEnv{goos: "linux", getenv: env("DISPLAY", ":0"), terminal: true, displayWorks: works}, false, false},
		{"wayland", frontEnv{goos: "linux", getenv: env("WAYLAND_DISPLAY", "wayland-0"), terminal: true, displayWorks: works}, false, false},
		{"ssh, no display", frontEnv{goos: "linux", getenv: env("SSH_TTY", "/dev/pts/1"), terminal: true}, true, true},
		{"freebsd console", frontEnv{goos: "freebsd", getenv: env(), terminal: true}, true, true},
		{"forwarding refused", frontEnv{goos: "linux", getenv: env("DISPLAY", "localhost:10.0"), terminal: true, displayWorks: refused}, true, true},
		{"--gui", frontEnv{goos: "linux", getenv: env(), terminal: true, gui: true}, false, false},
		{"--tui on a desktop", frontEnv{goos: "linux", getenv: env("DISPLAY", ":0"), terminal: true, tui: true, displayWorks: works}, true, false},
		{"piped, no display", frontEnv{goos: "linux", getenv: env(), terminal: false}, false, true},
		{"launcher", frontEnv{goos: "linux", getenv: env("DISPLAY", ":0"), terminal: false, displayWorks: works}, false, false},
		{"macOS desktop", frontEnv{goos: "darwin", getenv: env(), terminal: true}, false, false},
		{"macOS over ssh", frontEnv{goos: "darwin", getenv: env("SSH_CONNECTION", "10.0.0.2 5000 10.0.0.1 22"), terminal: true}, true, true},
		{"macOS over ssh with X", frontEnv{goos: "darwin", getenv: env("SSH_TTY", "/dev/ttys001", "DISPLAY", "localhost:10.0"), terminal: true}, false, false},
		{"windows over ssh, piped", frontEnv{goos: "windows", getenv: env("SSH_TTY", "x"), terminal: false}, false, true},
		{"plan 9, in rio", frontEnv{goos: "plan9", getenv: env(), terminal: true, displayWorks: works}, false, false},
		{"plan 9, no screen", frontEnv{goos: "plan9", getenv: env(), terminal: true, displayWorks: refused}, true, true},
		{"windows desktop", frontEnv{goos: "windows", getenv: env(), terminal: true}, false, false},
	} {
		tui, say := chooseTUI(c.e)
		if tui != c.tui || (say != "") != c.says {
			t.Errorf("%s: terminal %v, says %q; want %v, saying %v", c.name, tui, say, c.tui, c.says)
		}
	}
	if args, gui := withoutFlag([]string{"--gui", "film.fountain"}, "--gui", "-gui"); !gui || len(args) != 1 || args[0] != "film.fountain" {
		t.Errorf("--gui: %v %v", args, gui)
	}
}
