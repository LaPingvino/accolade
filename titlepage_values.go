// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"
	"time"

	"github.com/LaPingvino/lexington/fountain"

	"github.com/LaPingvino/accolade/internal/editor/buffer"
)

// The title page as Title Page… edits it, apart from how it is asked:
// the window's dialog (title_page_dialog.go) and the terminal's form
// (tui_forms.go) fill these values, and one code writes them in.

// titlePageValues are Title Page…'s fields.
type titlePageValues struct {
	title, credit, author, source, draftDate string
	name, address, phone, email              string // address: lines
	include, contact, date                   bool   // the page at all; contact; draft date
	template                                 string // its template's key ("" the standard one)
}

// titlePageValuesOf are the fields as Title Page… opens on text: the
// settings' (the writer's name and contact), then the script's own title
// page if it has one.
func titlePageValuesOf(w *docFile, text string) titlePageValues {
	v := titlePageValues{credit: T("Written by"), draftDate: time.Now().Format("January 2, 2006"),
		include: true, contact: true, date: true, template: w.titleTemplate()}
	if s := w.settings; s != nil {
		v.title, v.author = s.GetString("title-page-title"), s.GetString("title-page-author")
		v.name, v.address = s.GetString("contact-name"), s.GetString("contact-address")
		v.phone, v.email = s.GetString("contact-phone"), s.GetString("contact-email")
	}
	v.fromScript(text, fountain.NewDialect(w.lex().Language(w.language)))
	if v.title == "" {
		v.title = T("UNTITLED SCREENPLAY")
	}
	return v
}

// fromScript takes the script's title page's fields, if it has one.
func (v *titlePageValues) fromScript(text string, d *fountain.Dialect) {
	lines := strings.Split(text, "\n")
	fields := titleFields(lines[:titlePageEnd(lines)], d)
	if len(fields) == 0 {
		return
	}
	v.title, v.author, v.source, v.name, v.address, v.phone, v.email = "", "", "", "", "", "", ""
	v.credit, v.draftDate = "", ""
	v.date, v.contact = false, false
	for _, f := range fields {
		value := strings.TrimSpace(strings.Join(append([]string{f.value}, f.more...), " "))
		switch strings.ToLower(f.std) {
		case "title":
			v.title = value
		case "credit":
			v.credit = value
		case "author", "authors":
			v.author = value
		case "source":
			v.source = value
		case "draft date":
			v.draftDate, v.date = value, true
		case "contact":
			v.contact = true
			var address []string
			for i, c := range append([]string{f.value}, f.more...) {
				switch {
				case c == "":
				case strings.Contains(c, "@"):
					v.email = c
				case isPhone(c):
					v.phone = c
				case i <= 1 && v.name == "":
					v.name = c
				default:
					address = append(address, c)
				}
			}
			v.address = strings.Join(address, "\n")
		}
	}
}

// text is the title page the fields make.
func (v titlePageValues) text() string {
	var lines []string
	add := func(key, value string) {
		if value != "" {
			lines = append(lines, key+": "+value)
		}
	}
	add("Title", v.title)
	add("Credit", v.credit)
	add("Author", v.author)
	add("Source", v.source)
	if v.date {
		add("Draft date", v.draftDate)
	}
	if v.contact {
		var contact []string
		if v.name != "" {
			contact = append(contact, v.name)
		}
		for _, l := range strings.Split(v.address, "\n") {
			if strings.TrimSpace(l) != "" {
				contact = append(contact, strings.TrimSpace(l))
			}
		}
		for _, c := range []string{v.phone, v.email} {
			if c != "" {
				contact = append(contact, c)
			}
		}
		if len(contact) > 0 {
			lines = append(lines, "Contact:")
			for _, c := range contact {
				lines = append(lines, "    "+c)
			}
		}
	}
	return strings.Join(lines, "\n")
}

// fullText is the title page written into script: the fields', then the
// script's fields Title Page… does not edit (Copyright, Logline, ...), as
// they are.
func (v titlePageValues) fullText(script string, d *fountain.Dialect) string {
	text := v.text()
	lines := strings.Split(script, "\n")
	for _, f := range titleFields(lines[:titlePageEnd(lines)], d) {
		if !dialogField[strings.ToLower(f.std)] {
			text += "\n" + strings.Join(f.raw, "\n")
		}
	}
	return text
}

// writeTitlePage puts v's title page in s's script in place of the one
// it has (one undo step), keeps the writer's name and contact for the
// next, and makes v's template the title page's.
func writeTitlePage(s session, v titlePageValues) {
	if !v.include {
		return
	}
	e, w := s.scriptEditor(), s.doc()
	current := e.Text()
	page := v.fullText(current, s.dialect())
	lines := strings.Split(current, "\n")
	end := titlePageEnd(lines)
	// the old title page (and the blank lines after it) replaced, as one
	// step that undo takes back
	oldEnd := len([]rune(strings.Join(lines[:end], "\n")))
	if end > 0 && end < len(lines) {
		oldEnd++ // the line break before the script
	}
	if end == 0 { // no title page: the blank lines before the script go
		oldEnd = len(current) - len(strings.TrimLeft(current, "\n"))
	}
	e.Edit(func(b *buffer.Buffer) {
		b.Group(func() {
			b.Replace(0, oldEnd, page+"\n\n")
			b.SetCursor(0, false)
		})
	})
	if st := w.settings; st != nil {
		st.SetString("title-page-title", v.title)
		st.SetString("title-page-author", v.author)
		st.SetString("contact-name", v.name)
		st.SetString("contact-address", v.address)
		st.SetString("contact-phone", v.phone)
		st.SetString("contact-email", v.email)
	}
	setTitleTemplateIn(s, v.template)
	w.hasChanges = true
}

// setTitleTemplateIn makes key the title page's template, as the front
// end keeps it.
func setTitleTemplateIn(s session, key string) {
	if w, ok := s.(*MainWindow); ok {
		w.setTitleTemplate(key)
		return
	}
	d := s.doc()
	p := d.pageSetup()
	if p.titleTemplate == key {
		return
	}
	p.titleTemplate = key
	if err := d.storePageSetup(p); err != nil {
		s.setStatus(err.Error())
	}
}
