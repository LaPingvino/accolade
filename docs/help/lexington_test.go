// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package help

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/LaPingvino/lexington/cli"
)

// The Lexington page and cheat sheet are made from Lexington's own flags
// (cli.Help: its flags by the topics of its help) and formats
// (cli.Formats), between their marks (<!-- flags --> … <!-- /flags -->).
// The test fails when they are not what Lexington has; UPDATE_HELP=1
// writes them again:
//
//	UPDATE_HELP=1 go test -run TestLexingtonPages ./docs/help/

// flagsMarkdown is the flags as the page (or, short, the cheat sheet)
// has them: by Lexington's help topics, in its order.
func flagsMarkdown(topics []cli.HelpTopic, short bool) string {
	var b strings.Builder
	for _, t := range topics {
		if len(t.Flags) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n### %s\n\n", t.Title)
		for _, f := range t.Flags {
			name := "-" + f.Name
			if f.Kind != "" && !short {
				name += " " + f.Kind
			}
			usage := f.Usage
			if short {
				usage = firstSentence(usage)
			} else if f.Default != "" {
				usage += fmt.Sprintf(" (default %q)", f.Default)
			}
			fmt.Fprintf(&b, "- `%s` — %s\n", name, usage)
		}
	}
	return b.String()
}

// firstSentence is s up to its first full stop outside parentheses;
// a long one ends at its first colon or semicolon, with "…".
func firstSentence(s string) string {
	cut := func(stops string) string {
		depth := 0
		for i, r := range s {
			switch {
			case r == '(':
				depth++
			case r == ')':
				depth--
			case depth == 0 && strings.ContainsRune(stops, r) && (i+1 == len(s) || s[i+1] == ' '):
				return strings.TrimSpace(s[:i+1])
			}
		}
		return s
	}
	first := cut(".")
	if len(first) > 110 {
		if short := cut(":;"); len(short) < len(first) {
			return strings.TrimRight(short, ":;") + " …"
		}
	}
	return first
}

// formatsMarkdown is Lexington's output formats.
func formatsMarkdown() string {
	var own, other []string
	for _, f := range cli.Formats {
		item := fmt.Sprintf("%s (`%s`)", f.Name, f.Key)
		if f.Needs == "" {
			own = append(own, item)
		} else {
			other = append(other, fmt.Sprintf("%s, with %s", item, f.Needs))
		}
	}
	return "\n- **Its own:** " + strings.Join(own, ", ") + ".\n" +
		"- **With other programs installed:** " + strings.Join(other, "; ") + ".\n"
}

var regionRE = func(mark string) *regexp.Regexp {
	return regexp.MustCompile(`(?s)<!-- ` + mark + ` -->.*?<!-- /` + mark + ` -->`)
}

// fill puts body between mark's marks in text.
func fill(text, mark, body string) string {
	return regionRE(mark).ReplaceAllLiteralString(text, "<!-- "+mark+" -->\n"+body+"\n<!-- /"+mark+" -->")
}

func TestLexingtonPages(t *testing.T) {
	topics := cli.Help()
	var flags []cli.HelpFlag
	for _, t := range topics {
		flags = append(flags, t.Flags...)
	}
	if len(flags) < 30 {
		t.Fatalf("only %d flags in cli.Help", len(flags))
	}
	for _, p := range []struct {
		file  string
		fills map[string]string
	}{
		{"lexington.md", map[string]string{"flags": flagsMarkdown(topics, false), "formats": formatsMarkdown()}},
		{"cheat-lexington.md", map[string]string{"flags": flagsMarkdown(topics, true)}},
	} {
		b, err := os.ReadFile(p.file)
		if err != nil {
			t.Fatal(err)
		}
		want := string(b)
		for mark, body := range p.fills {
			if !regionRE(mark).MatchString(want) {
				t.Fatalf("%s has no <!-- %s --> marks", p.file, mark)
			}
			want = fill(want, mark, body)
		}
		if os.Getenv("UPDATE_HELP") != "" {
			if err := os.WriteFile(filepath.Join(".", p.file), []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if string(b) != want {
			t.Errorf("%s is not what Lexington's flags make: UPDATE_HELP=1 go test -run TestLexingtonPages ./docs/help/", p.file)
		}
		for _, f := range flags {
			if !strings.Contains(string(b), "`-"+f.Name) {
				t.Errorf("%s does not list -%s", p.file, f.Name)
			}
		}
	}
}

// The examples on the page are Lexington's flags and values: each one's
// flags parse, and the ones that need no file of their own run.
func TestLexingtonExamples(t *testing.T) {
	page := must("lexington").Markdown
	var cmds []string
	for _, l := range strings.Split(page, "\n") {
		if strings.HasPrefix(l, "lexington ") {
			cmds = append(cmds, l)
		}
	}
	if len(cmds) < 7 {
		t.Fatalf("only %d examples", len(cmds))
	}
	dir := t.TempDir()
	script := "Title: Test\n\nINT. HOUSE - DAY\n\nRain.\n\nANNA\nHello.\n\nEXT. GARDEN - NIGHT\n\nWind.\n\nANNA\nBye.\n"
	if err := os.WriteFile(filepath.Join(dir, "script.fountain"), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	ran := 0
	for _, c := range cmds {
		args := strings.Fields(strings.TrimPrefix(c, "lexington "))
		needs := ""
		for i := range args {
			if i > 0 && args[i-1] == "-i" && args[i] != "script.fountain" {
				needs = args[i]
			}
			if i > 0 && (args[i-1] == "-i" || args[i-1] == "-o" || args[i-1] == "-lock") {
				args[i] = filepath.Join(dir, args[i])
			}
		}
		if needs != "" {
			continue // an FDX or a PDF of its own: the flags are the same as above
		}
		if code := cli.Main(context.Background(), args); code != 0 {
			t.Errorf("%q: exit %d", c, code)
		}
		ran++
	}
	if ran < 6 {
		t.Errorf("ran %d examples", ran)
	}
}
