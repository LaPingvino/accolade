// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"strings"

	"github.com/LaPingvino/lexington/production"
)

// The breakdown in and out (docs/PRODUCTION.md §13): Final Draft's tags
// (FDX <TagData>), Beat's (the Tags and TagDefinitions of its data block
// at the script's end, read once when the script is opened) and Celtx's
// (a project's tagged spans, its departments as the standard categories)
// become tags anchored by their words, as Accolade's own; an FDX or a
// Celtx project is written with them. All of it is Lexington's
// (production.FDXBreakdown, BeatBreakdown, CeltxBreakdown, ExportTags);
// here is what Accolade adds: the export job, and the learned names.

// withBreakdown is an FDX or Celtx (format) export job with the
// breakdown: the scenes' lengths, and the tags when the script has a
// breakdown; in an FDX the cast from the cues among them, as Final Draft
// tags them (Celtx tags a part where the action names it, not its cues).
func (w *docFile) withBreakdown(j exportJob, text, format string) exportJob {
	j.sceneLengths = true
	if w.markdown {
		return j
	}
	f, bt, ps := w.breakdownFound(text)
	if len(f.Elements) == 0 {
		return j
	}
	scenes := j.scenes
	if scenes == nil {
		scenes = englishScenes
	}
	set, lineTags := production.ExportTags(f, bt, ps, langFor(scenes), learnedAliases(text), format == "fdx")
	j.breakdown, j.lineTags = set, lineTags
	return j
}

// learnedAliases are the characters' other names the adaptation block
// learned (ANNIE → ANNA).
func learnedAliases(text string) map[string]string {
	aliases := map[string]string{}
	for _, a := range learnedOf(text).Aliases {
		for _, n := range a.Names {
			aliases[strings.ToUpper(n)] = a.Cue
		}
	}
	return aliases
}
