// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/LaPingvino/accolade/internal/prose"
)

// chameleonStory is the sample's source, Chekhov's chameleon.
func chameleonStory(t *testing.T) string {
	b, err := os.ReadFile("examples/a-chameleon.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Links written for whole passages, as Accolade has always written them,
// still name whole passages: no old link narrows to its quoted words.
func TestWholeLinksStayWhole(t *testing.T) {
	for _, src := range []string{sourceStory, chameleonStory(t)} {
		ps := passagesOf(src)
		lm := newLinkMatcher(ps)
		for i := range ps {
			if !ps[i].linkable() {
				continue
			}
			for _, j := range []int{i, min(i+2, len(ps)-1)} {
				if !ps[j].linkable() {
					continue
				}
				d, unique := fragmentFor(lm, wholeSpan(i, j))
				if !unique {
					continue
				}
				mt := lm.matchRef(linkRef{Dir: d})
				if mt.Kind != linkFound || mt.span() != wholeSpan(i, j) {
					t.Fatalf("%d-%d: %+v finds %+v", i, j, d, mt)
				}
			}
		}
	}
}

// Any span of words, inside one passage or over several, is written as a
// link that finds exactly it again.
func TestPartSpansRoundTrip(t *testing.T) {
	ps := passagesOf(chameleonStory(t))
	lm := newLinkMatcher(ps)
	st := sourceTextOf(ps)
	tried, unique := 0, 0
	for i := range ps {
		n := len(st.words[i])
		if n < 4 {
			continue
		}
		for _, sp := range []srcSpan{
			{First: i, From: 1, Last: i, To: n - 1}, // inside one
			{First: i, From: 0, Last: i, To: n / 2}, // its first half
			{First: i, From: n / 2, Last: i},        // its second half
			{First: i, From: 2, Last: min(i+3, len(ps)-1), To: 0},
		} {
			if !ps[sp.Last].linkable() || len(st.words[sp.Last]) == 0 {
				continue
			}
			tried++
			d, ok := fragmentFor(lm, sp)
			if !ok {
				continue
			}
			unique++
			mt := lm.matchRef(linkRef{Dir: d})
			if mt.Kind != linkFound || mt.span() != sp {
				t.Fatalf("%+v: %+v finds %+v", sp, d, mt)
			}
			if strings.ContainsAny(d.Start+d.End, "\n") {
				t.Fatalf("%+v: a term over lines: %+v", sp, d)
			}
		}
	}
	if tried == 0 || unique < tried*9/10 {
		t.Fatalf("%d of %d spans told apart", unique, tried)
	}
}

// The pane's text and spans map onto each other both ways.
func TestSourceTextSpans(t *testing.T) {
	ps := passagesOf(sourceStory)
	st := sourceTextOf(ps)
	r := []rune(st.text)
	p := 2 // "She opened the door to the garden…"
	if !strings.HasPrefix(string(r[st.at[p]:]), "She opened") {
		t.Fatalf("passage %d at %d: %q", p, st.at[p], string(r[st.at[p]:st.at[p]+20]))
	}
	// "the door" selected
	a := st.at[p] + strings.Index(ps[p].shown(), "the door")
	sp, ok := st.spanOf(a, a+len("the door"))
	if !ok || sp != (srcSpan{First: p, From: 2, Last: p, To: 4}) {
		t.Fatalf("the door: %+v %v", sp, ok)
	}
	if s, e := st.offsets(sp); string(r[s:e]) != "the door" {
		t.Fatalf("back: %q", string(r[s:e]))
	}
	// a selection from inside a word to past a passage's end: from that word, to the end
	sp, _ = st.spanOf(a+2, st.at[p+1]-1)
	if sp != (srcSpan{First: p, From: 2, Last: p}) {
		t.Fatalf("to the end: %+v", sp)
	}
	// all of two passages: whole
	sp, _ = st.spanOf(st.at[p], st.at[p+1]+st.runes[p+1])
	if !sp.whole() || sp.First != p || sp.Last != p+1 {
		t.Fatalf("whole: %+v", sp)
	}
	// a cursor: its word
	if sp, ok := st.spanOf(a+1, a+1); !ok || sp.From != 2 || sp.To != 3 {
		t.Fatalf("cursor: %+v", sp)
	}
}

// Links belong to the part of the script they are written in, and a
// section's covers what is inside it.
func TestAdaptTree(t *testing.T) {
	script := `# Act One [[from: #:~:text=She opened,answered.]]

= The garden at night.

= Anna hears someone. [[from: #:~:text=Who's there]]

INT. HOUSE - NIGHT

[[from: #:~:text=garden and stepped]]

Anna waits.

# Act Two

EXT. GARDEN - DAY

Nothing linked.
`
	links := parseLinks(script)
	tr := adaptTreeOf(script, nil, links)
	kinds := map[string]nodeKind{}
	for _, n := range tr.nodes {
		if len(n.Links) > 0 {
			kinds[n.Text] = n.Kind
		}
	}
	if kinds["Act One"] != nodeSection || kinds["Anna hears someone."] != nodeBeat || kinds["INT. HOUSE - NIGHT"] != nodeScene {
		t.Fatalf("owners: %v", kinds)
	}
	act := tr.at(0)
	if got := len(tr.under(act)); got != 3 {
		t.Fatalf("act one holds %d links", got)
	}
	scene := tr.at(8)
	if tr.nodes[scene].Kind != nodeScene || tr.linkedAbove(scene) != act {
		t.Fatalf("scene %+v, above %d", tr.nodes[scene], tr.linkedAbove(scene))
	}
	garden := tr.at(15)
	if tr.nodes[garden].Text != "EXT. GARDEN - DAY" || tr.linkedAbove(garden) != -1 {
		t.Fatalf("garden: %+v", tr.nodes[garden])
	}
	// the outline shows the beat's words, not its link
	for _, it := range outlineOf(script, nil) {
		for _, lo := range it.Loose {
			if strings.Contains(lo.Text, "[[") {
				t.Fatalf("beat text with its link: %q", lo.Text)
			}
		}
	}
}

// A synopsis edited on a card keeps its link.
func TestSetSynopsisKeepsLink(t *testing.T) {
	script := "INT. HOUSE - NIGHT\n= Old words. [[from: #:~:text=She opened]]\n\nAction.\n"
	got := setSynopsis(script, nil, 0, "New words.")
	if !strings.Contains(got, "= New words. [[from: #:~:text=She opened]]") {
		t.Fatalf("%q", got)
	}
}

// Start a Screenplay on real novels: each chapter's section is linked to
// exactly its chapter, or not at all (never to another stretch), quickly.
func TestChapterLinksOnNovels(t *testing.T) {
	for _, name := range []string{"christmas-carol", "jane-eyre"} {
		b, err := os.ReadFile("testdata/adapt-bench/" + name + "/source.md")
		if err != nil {
			t.Fatal(err)
		}
		ps := passagesOf(string(b))
		start := time.Now()
		hs := sourceHeadings(ps)
		took := time.Since(start)
		lm := newLinkMatcher(ps)
		k, linked := 0, 0
		for i, p := range ps {
			if p.Kind != prose.Heading || p.Plain == "" {
				continue
			}
			h := hs[k]
			k++
			j := i
			for j+1 < len(ps) && !(ps[j+1].Kind == prose.Heading && max(ps[j+1].Level, 1) <= max(p.Level, 1)) {
				j++
			}
			if h.Link == "" {
				continue
			}
			linked++
			refs := fragmentRefs(strings.TrimSuffix(strings.TrimPrefix(h.Link, "[[from: "), "]]"))
			if mt := lm.matchRef(refs[0]); mt.Kind != linkFound || mt.span() != wholeSpan(i, j) {
				t.Errorf("%s: %q links %+v, its chapter is %d–%d", name, h.Text, mt, i, j)
			}
		}
		t.Logf("%s: %d of %d headings linked to their chapters, in %v (%d passages)", name, linked, len(hs), took, len(ps))
		if linked < len(hs)*9/10 || took > 5*time.Second {
			t.Errorf("%s: %d of %d linked, %v", name, linked, len(hs), took)
		}
	}
}
