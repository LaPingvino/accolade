// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"

	"github.com/LaPingvino/accolade/docs/help"
)

// The Ex Commands help page, made from the ex table (ex_table.go), so it
// lists every command the ':' line runs. The app shows it live
// (helpPage); docs/help/ex.md is the same, for the web pages, written by
// TestExHelp with UPDATE_HELP=1.

// exHelpPage is the page.
func exHelpPage() string {
	t := exCommands()
	var b strings.Builder
	b.WriteString("# Ex Commands\n\n")
	b.WriteString("With vim's or helix's keys (Preferences > Look & Keys > Editor keys), **:** opens the command line at the window's foot; in the terminal (accolade --tui) the same line is there with any keys. " +
		"This page is made from Accolade's own table of its commands, so none is missing, and a command's options are listed with it, so they can be read here without Tab; `:help` opens it, `:h` and a command's name at that command's part.\n\n")
	b.WriteString("## Finding a command\n\n")
	b.WriteString("- As you type, a list above the line shows the commands it may be, each with what it does: those it begins first, then those with its letters in order (`:lsh` finds `:link-selection-here`). An empty line lists the most useful ones.\n" +
		"- **Tab** writes the chosen one in and goes on to the next; **Shift+Tab** back. A command alone in the list is taken, and what it takes listed: scene headings for `:scene`, elements for `:element`, formats for `:export`, files and folders for `:w` and `:e`, a menu's items for a command with a submenu (`:theme`, `:recent`).\n" +
		"- **Up** and **Down** choose without writing it in; **Enter** runs the line as typed, or the one chosen. On an empty line **Up** goes back through the commands run before.\n" +
		"- **Esc** closes the line. On a phone, tap a row: it is completed, and run if it wants nothing more.\n" +
		"- Every name can be shortened to a beginning no other name has, and vim's abbreviations work as in vim (`:s`, `:d`, `:co`); the list shows them as `s[ubstitute]`.\n\n")
	b.WriteString("## Ranges\n\n")
	b.WriteString("Line commands take a range of lines before their name; without one they act on the cursor's line (`:g`, `:v` and `:w` on all).\n\n" +
		"- `12` a line, `.` the cursor's, `$` the last, `%` all of them, `'<,'>` the lines last selected in visual mode\n" +
		"- `/pattern/` the next line that matches, `?pattern?` the one before; each with `+n` or `-n` after it\n" +
		"- `from,to` the lines between; `:12` alone goes to line 12\n" +
		"- After `'<,'>` (':' from a visual or multiple selection) the list offers the line commands and every command that applies to the selection: the case commands, bold, italic and underline, `:element`, `:heading`, `:tag`, Fix Lines within the selection, the structural moves of its units\n" +
		"- Patterns are vim's: `\\(` `\\)` groups, `\\|` or, `\\<` `\\>` a word's ends, `\\c` any case; `\\v` takes Go's syntax as it is\n")
	groups := []string{exGroupLines, exGroupMoves, exGroupProd, exGroupFiles, exGroupWriting, exGroupHelp}
	for _, g := range groups {
		fmt.Fprintf(&b, "\n## %s\n\n", g)
		for _, c := range t.cmds {
			if c.group == g {
				b.WriteString(exHelpLine(c))
			}
		}
		if g == exGroupMoves {
			b.WriteString("\nMoves are named `move-…-up` and `move-…-down`, so `:mo` lists them all; jumps `go-…`, `next-…` and `previous-…`.\n")
		}
		if g == exGroupProd {
			b.WriteString("\nScenes are named by their labels, in the script's order: a scene's number as written (`5`, `12A`, `I-1-A`), or in a script without numbers its place (`1`, `2`, `3`…; `(3)` names the third scene in a numbered one); `#Name` a section by the start of its heading; `.` the cursor's scene, `$` the last. `X..Y` runs from X to Y in the script's order (Y before X is an error, never swapped). Tab completes the labels and the words.\n")
		}
		if g == exGroupWriting {
			var names []string
			for _, el := range toolbarElements {
				names = append(names, "`"+exElementName(el)+"`")
			}
			b.WriteString("\nThe elements: " + strings.Join(names, ", ") + ".\n")
		}
		if g == exGroupHelp {
			var names []string
			for _, p := range append(help.Pages(), help.Cheats()...) {
				names = append(names, "`"+p.Slug+"`")
			}
			b.WriteString("\nThe pages: " + strings.Join(names, ", ") + ".\n")
		}
	}
	b.WriteString("\n## " + exGroupMenus + "\n\nEvery command of the menus, the ribbon and the palette, by a name made from its label (Link Selection Here is `:link-selection-here`), shorter for the common ones. Where it lives is said after it.\n")
	var menus []string
	byMenu := map[string][]*exCmd{}
	for _, c := range t.cmds {
		if c.group != exGroupMenus {
			continue
		}
		m := exHelpSection(c)
		if _, ok := byMenu[m]; !ok {
			menus = append(menus, m)
		}
		byMenu[m] = append(byMenu[m], c)
	}
	for _, m := range menus {
		fmt.Fprintf(&b, "\n### %s\n\n", m)
		for _, c := range byMenu[m] {
			b.WriteString(exHelpLine(c))
		}
	}
	return b.String()
}

// exHelpSection is the heading c is under: its group, or for a registry
// command its menu.
func exHelpSection(c *exCmd) string {
	if c.group != exGroupMenus {
		return c.group
	}
	if hs := homesOf(c.id); len(hs) > 0 {
		m, _, _ := strings.Cut(hs[0], " > ")
		return m
	}
	return "Elsewhere"
}

// withMarkdown is e for a Markdown document.
func withMarkdown(e cmdEnv) cmdEnv {
	e.markdown = true
	return e
}

// exHelpLine is a command's line: its name (with its abbreviation), what
// follows it, what it does, and where it applies.
func exHelpLine(c *exCmd) string {
	name := c.name
	if c.short != "" && c.short != c.name {
		name = c.short + "[" + strings.TrimPrefix(c.name, c.short) + "]"
	}
	line := "- **:" + name + "**"
	if c.usage != "" {
		line += " `" + c.usage + "`"
	}
	line += " — " + c.desc
	if opts := exOptions(c); opts != "" {
		line += ". Options: " + opts
	}
	if rc := commands().byID[c.id]; rc != nil && !c.line() && contextualHome(c.id) != "" {
		line += " (while the " + contextualHome(c.id) + " tab is there)" // its rules look at that context alone
	} else if rc != nil && !c.line() {
		var notes []string
		// a contextual tab's: in the view's env (else every command of it
		// read as "not in the browser")
		base, view := cmdEnv{}, ""
		for _, v := range []struct {
			e    cmdEnv
			note string
		}{{cmdEnv{strips: true}, "while the stripboard is in front"}, {cmdEnv{preview: true}, "while a preview is shown"},
			{cmdEnv{preview: true, livePreview: true}, "while a Live Preview is shown"}, {cmdEnv{blocks: true}, "in a format with buttons of its own"}} {
			if !rc.applies(cmdEnv{}) && !rc.applies(cmdEnv{markdown: true}) && view == "" &&
				(rc.applies(v.e) || rc.applies(withMarkdown(v.e))) {
				base, view = v.e, v.note
			}
		}
		sp, md := rc.applies(base), rc.applies(withMarkdown(base))
		switch {
		case sp && !md:
			notes = append(notes, "screenplay")
		case md && !sp:
			notes = append(notes, "Markdown")
		}
		if view != "" {
			notes = append(notes, view)
		}
		inBrowser := base
		inBrowser.browser = true
		if !rc.applies(inBrowser) && !rc.applies(withMarkdown(inBrowser)) {
			notes = append(notes, "not in the browser")
		}
		if len(notes) > 0 {
			line += " (" + strings.Join(notes, "; ") + ")"
		}
	}
	return line + "\n"
}

// exOptions is what c takes after its name, readable without Tab: a
// choice command's options from the same list completion offers, and
// for a dynamic argument what it is. The page is the same on every
// machine (docs/help/ex.md is it, checked by TestExHelp), so where
// completion offers the machine's own — its lexington.toml formats and
// languages, its paper — the page lists Lexington's defaults; one's
// own still complete, they are just not printed here.
func exOptions(c *exCmd) string {
	if rc := commands().byID[c.id]; rc != nil && rc.choices != nil && !c.line() {
		choices := rc.choices(&docFile{})
		switch c.id {
		case "set.newFormat", "format.scriptFormat":
			choices = formatChoices(defaultLex())
		case "set.newLanguage", "format.language":
			choices = languageChoicesIn(defaultLex())
		case "page.paper":
			choices = paperChoicesIn(defaultLex())
		}
		var opts []string
		for _, o := range choices {
			switch {
			case o.value == "":
				opts = append(opts, T(o.label))
			case T(o.label) == o.value:
				opts = append(opts, "`"+o.value+"`")
			default:
				opts = append(opts, "`"+o.value+"` ("+T(o.label)+")")
			}
		}
		return strings.Join(opts, ", ")
	}
	switch c.arg {
	case argFile:
		return "a file's path"
	case argScene:
		return "a scene's number or heading, or a section's heading"
	case argElement:
		var names []string
		for _, el := range toolbarElements {
			names = append(names, "`"+exElementName(el)+"`")
		}
		return strings.Join(names, ", ")
	case argHeading:
		return "`0` (normal text) to `6`"
	case argExport:
		var ids []string
		for _, f := range exportFormatList() {
			ids = append(ids, "`"+f.id+"`")
		}
		// pandoc's formats are named whether or not pandoc is on this
		// machine: completion offers them where it is, the page says
		// what they need (else the page differed by machine)
		md := func(list []mdExportFormat) string {
			var m []string
			for _, f := range list {
				m = append(m, "`"+f.id+"`")
			}
			return strings.Join(m, ", ")
		}
		return strings.Join(ids, ", ") + "; a Markdown document: " + md(builtinMarkdownExports) +
			"; with pandoc: " + md(pandocMarkdownExports)
	case argHelp:
		return "a command's name or a help page (the pages are listed under Help below)"
	case argCategory:
		return "a breakdown category's name, as the script's breakdown has them"
	case argSide:
		var names []string
		for _, k := range sideKinds() {
			names = append(names, "`"+sideName(k.id)+"`")
		}
		return strings.Join(names, ", ") + ", `off`"
	case argUnlock:
		return "`keep` (the numbers stay in the script), `remove` (the numbers the lock wrote go)"
	case argItems:
		// a list command's items are the script's or the machine's own:
		// say what they are, Tab and the command's own list show them
		switch c.id {
		case "file.recent":
			return "a recent file, or `Clear List`"
		case "file.openSample":
			return "a sample script's name"
		case "file.newStructure", "write.insertStructure":
			var names []string
			for _, s := range structureTemplates {
				names = append(names, s.name)
			}
			return strings.Join(names, ", ")
		case "versions.since":
			return "`My Last Sent-Out Version`, or a version's name"
		case "chars.scenes":
			return "a character's name"
		case "revision.take":
			return "an alternative reading, or `Keep Reading`"
		case "revision.beats":
			return "a beat's place, as the list shows them"
		case "session.follow":
			return "who is here, by name"
		}
		return "its menu's items"
	}
	return ""
}

// contextualHome is the contextual ribbon tab id lives on first (Preview,
// Fix-Up, Title Page: contextual.go), "" if none.
func contextualHome(id string) string {
	hs := homesOf(id)
	if len(hs) == 0 {
		return ""
	}
	m, _, _ := strings.Cut(hs[0], " > ")
	if t, ok := tabOf(m); ok && t.contextual {
		return m
	}
	return ""
}
