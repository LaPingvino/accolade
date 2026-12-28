// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package help

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// WriteSite writes every page and cheat sheet as a web page into dir
// (<slug>.html; index.html the contents), for the given version of
// Accolade: what the browser version publishes at /help/. Every
// interface language gets its own folder (dir/<tag>/), translated
// where a translation exists and visibly English where not yet.
func WriteSite(dir, version string) error {
	for _, lang := range SiteLanguages {
		d := dir
		if lang != "en" {
			d = filepath.Join(dir, lang)
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
		for _, slug := range append(append([]string{}, pageSlugs...), cheatSlugs...) {
			p, _ := GetIn(slug, lang)
			page, err := HTMLIn(p, version, false, lang)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(d, slug+".html"), page, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// FountainSheetBody is the cheat sheet's body HTML, for the site
// generator's /fountain/ pages in every language.
func FountainSheetBody() (string, error) {
	p := must("cheat-fountain")
	body, err := Body(p)
	if err != nil {
		return "", err
	}
	body = helpHrefRE.ReplaceAllString(body, `href="../help/$1"`)
	if i := strings.Index(body, "<h2"); i >= 0 {
		body = body[i:]
	}
	return body, nil
}

var helpHrefRE = regexp.MustCompile(`href="([a-z0-9-]+\.html[^"]*)"`)

// WriteFountainCheatSheet writes dir/index.html: the Fountain cheat
// sheet as its own page (published at /fountain/, beside /help/),
// made from the same cheat-fountain.md the app and the help show, so
// it cannot drift from them. Its links to help pages go up and over.
func WriteFountainCheatSheet(dir, version string) error {
	p := must("cheat-fountain")
	body, err := Body(p)
	if err != nil {
		return err
	}
	body = helpHrefRE.ReplaceAllString(body, `href="../help/$1"`)
	// The sheet's own heading and intro are the page's hero instead.
	if i := strings.Index(body, "<h2"); i >= 0 {
		body = body[i:]
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	page := fmt.Sprintf(fountainPage, body, html.EscapeString(version))
	return os.WriteFile(filepath.Join(dir, "index.html"), []byte(page), 0o644)
}

// fountainPage is the /fountain/ page in the landing page's Material
// styling (site/index.html; keep the colour roles in step).
const fountainPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Fountain cheat sheet · Accolade</title>
<meta name="description" content="Fountain syntax on one page: scene headings, dialogue, transitions, emphasis and notes, with examples. From Accolade, the Fountain screenplay editor.">
<link rel="icon" href="../web/icon-192.png">
<style>
:root{color-scheme:light dark;--primary:#1d5fa8;--on-primary:#fff;--secondary-container:#ffddc7;--on-secondary-container:#3d1500;
--surface:#f7f9fc;--surface-container:#eef2f7;--surface-container-high:#e6ecf3;--on-surface:#1a1c1e;--on-surface-variant:#44474e;
--outline:#74777f;--outline-variant:#c4c6cf;--elev1:0 1px 2px rgba(0,0,0,.18),0 1px 3px 1px rgba(0,0,0,.1)}
@media (prefers-color-scheme:dark){:root{--primary:#a8c7fa;--on-primary:#0a305f;--secondary-container:#7a2e00;--on-secondary-container:#ffddc7;
--surface:#12141a;--surface-container:#1d2027;--surface-container-high:#282c35;--on-surface:#e3e6eb;--on-surface-variant:#c4c6cf;
--outline:#8b919c;--outline-variant:#44474e;--elev1:0 1px 2px rgba(0,0,0,.4),0 1px 3px 1px rgba(0,0,0,.25)}}
*{box-sizing:border-box}
body{margin:0;background:var(--surface);color:var(--on-surface);font:400 1rem/1.5 Roboto,system-ui,"Segoe UI",Arial,sans-serif}
.appbar{position:sticky;top:0;background:var(--surface);box-shadow:var(--elev1)}
.appbar-inner{max-width:70rem;margin:0 auto;padding:0 1.5rem;height:4rem;display:flex;align-items:center;gap:1rem}
.mark{display:inline-flex;align-items:center;justify-content:center;width:2.25rem;height:2.25rem;border-radius:.5rem;background:var(--primary);color:var(--on-primary);font-size:1.25rem;font-weight:500}
.appbar .brand{display:inline-flex;align-items:center;gap:1rem;text-decoration:none;color:var(--on-surface);margin-right:auto}
.appbar .title{font-size:1.375rem;font-weight:500}
.appbar nav{display:flex;gap:.25rem}
.appbar nav a{color:var(--on-surface-variant);text-decoration:none;font-size:.875rem;font-weight:500;padding:.5rem .75rem;border-radius:999px;white-space:nowrap}
.appbar nav a:hover{background:var(--surface-container-high);color:var(--on-surface)}
@media (max-width:36rem){.appbar nav a.hide-small{display:none}}
.hero{background:var(--surface-container);padding:2.5rem 1.5rem}
.hero-inner{max-width:67rem;margin:0 auto}
.chip{display:inline-flex;align-items:center;height:2rem;padding:0 .875rem;border-radius:.5rem;background:var(--secondary-container);color:var(--on-secondary-container);font-size:.875rem;font-weight:500}
h1{font-size:clamp(2.25rem,6vw,3.5625rem);line-height:1.12;font-weight:400;margin:1rem 0 .75rem}
.tagline{font-size:1.25rem;line-height:1.75rem;color:var(--on-surface-variant);margin:0 0 1.5rem;max-width:46rem}
.actions{display:flex;flex-wrap:wrap;gap:.75rem}
.actions a,.actions button{display:inline-flex;align-items:center;height:2.75rem;padding:0 1.5rem;border-radius:999px;font:500 .9375rem Roboto,system-ui,sans-serif;text-decoration:none;cursor:pointer}
.actions .primary{background:var(--primary);color:var(--on-primary);border:0;box-shadow:var(--elev1)}
.actions .outlined{border:1px solid var(--outline);color:var(--primary);background:transparent}
main{max-width:70rem;margin:0 auto;padding:1rem 1.5rem 3rem}
.sheet{background:var(--surface-container);border-radius:1rem;box-shadow:var(--elev1);padding:1.5rem 2rem;margin-top:1.5rem}
@media (min-width:60rem){.sheet{columns:2;column-gap:3rem}}
.sheet h2{font-size:1.375rem;line-height:1.75rem;font-weight:500;margin:1.25rem 0 .5rem;break-after:avoid}
.sheet h2:first-child{margin-top:0}
.sheet ul{margin:0;padding-left:1.25rem}
.sheet li{margin:.35rem 0;break-inside:avoid}
.sheet p{color:var(--on-surface-variant)}
code{font-family:ui-monospace,Menlo,Consolas,monospace;font-size:.92em;background:var(--surface-container-high);padding:.05em .35em;border-radius:.3em}
a{color:var(--primary)}
footer{max-width:70rem;margin:0 auto;padding:0 1.5rem 3rem;color:var(--on-surface-variant);font-size:.875rem}
.apps{margin-top:2.5rem}.apps h2{font-size:1.75rem;line-height:2.25rem;font-weight:400;margin:0 0 .5rem}
.apps .grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(15rem,1fr));gap:1rem;margin-top:1rem}
.apps .card{background:var(--surface-container);border-radius:1rem;box-shadow:var(--elev1);padding:1.25rem}
.apps .card h3{margin:0 0 .5rem;font-size:1.125rem;font-weight:500}
.apps .card p{margin:0;color:var(--on-surface-variant);font-size:.9375rem}
@media print{.apps{display:none}}
@media print{:root{--surface:#fff;--surface-container:#fff;--on-surface:#000;--on-surface-variant:#333}
.appbar,.actions,footer{display:none}.hero{padding:0 0 1rem;background:#fff}main{padding:0}
.sheet{box-shadow:none;padding:0;columns:2}body{font-size:10.5pt}}
</style>
</head>
<body>
<div class="appbar"><div class="appbar-inner">
<a class="brand" href="../" aria-label="Accolade home"><span class="mark" aria-hidden="true">A</span><span class="title">Accolade</span></a>
<nav>
<a href="../web/">Web version</a>
<a href="../#download">Download</a>
<a class="hide-small" href="../help/">Help</a>
<a class="hide-small" href="https://github.com/LaPingvino/accolade">GitHub</a>
</nav>
</div></div>
<header class="hero"><div class="hero-inner">
<span class="chip">Cheat sheet</span>
<h1>Fountain syntax</h1>
<p class="tagline">One line per element. Blank lines matter: most elements need one before them. Print it and keep it beside the script.</p>
<div class="actions">
<button class="primary" type="button" onclick="window.print()">Print this sheet</button>
<a class="outlined" href="../help/fountain.html">Full Fountain reference</a>
<a class="outlined" href="../web/">Try Accolade in your browser</a>
</div>
</div></header>
<main>
<div class="sheet">
%s
</div>
<section class="apps">
<h2>Apps that speak Fountain</h2>
<p class="tagline" style="font-size:1rem;line-height:1.5rem">A script in Fountain is yours to move: these write it too.</p>
<div class="grid">
<div class="card"><h3><a href="../">Accolade</a></h3><p>This one: Fountain-first, native, terminal and browser, structure and production beside the script.</p></div>
<div class="card"><h3><a href="https://porcupine.oli.digital/">Porcupine</a></h3><p>A free screenwriting web app: automatic formatting as you type, no account, scripts stored locally as Fountain, PDF export.</p></div>
<div class="card"><h3><a href="https://marketplace.visualstudio.com/items?itemName=piersdeseilligny.betterfountain">Better Fountain</a></h3><p>Screenwriting inside Visual Studio Code: Fountain highlighting, autocomplete, live preview, PDF and statistics. Free and open source.</p></div>
<div class="card"><h3><a href="https://fountain.io/apps/">More at fountain.io</a></h3><p>The Fountain apps directory: editors, importers, converters and editor extensions that support the format.</p></div>
</div>
</section>
</main>
<footer>From Accolade %s, the Fountain screenplay editor · <a href="../">Accolade</a> · <a href="../help/">Help</a> · <a href="../help/cheat-fountain.html">This sheet in the help</a></footer>
</body>
</html>
`
