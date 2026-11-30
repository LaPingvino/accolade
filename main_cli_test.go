// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import "testing"

// accolade serve --celtx-render and accolade check go to Lexington's
// command line, as options do; a file to open does not.
func TestCLIArgs(t *testing.T) {
	for args, want := range map[string]bool{
		"serve --celtx-render": true, "check x.fountain": true, "--celtx-render": true, "-i x -o y.pdf": true,
		"script.fountain": false, "-": false, "": false,
	} {
		var a []string
		for _, f := range splitFields(args) {
			a = append(a, f)
		}
		if got := cliArgs(a); got != want {
			t.Errorf("%q: %v, want %v", args, got, want)
		}
	}
}

func splitFields(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ' ' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
