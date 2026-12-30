// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"math/rand"
	"strings"
	"time"
)

// Writing prompts: one random line to get started (Joop,
// 2026-12-29: "much much simpler, just random line each time
// helps get started, reroll"). A writing prompt is the writer's
// premise seed — never an instruction to a model; what Accolade
// says to a model internally is not a user-facing label. The
// lines below are Accolade's own, under its licence; a seed
// file's sections join them when the writer has one.

// writingPromptLines are the built-in prompts, one line each.
var writingPromptLines = []string{
	TL("A lighthouse keeper who has not spoken in ten years finds a child washed ashore who knows her name."),
	TL("Two rival bakers must share one oven on the morning of the town fair."),
	TL("A night-bus driver keeps meeting the same passenger at stops that are not on the route."),
	TL("The last lighthouse on the coast is being automated, and its keeper has one week to teach the machine."),
	TL("A translator discovers the poem she is translating is describing her own street."),
	TL("An old dog walks home across three towns, and everyone it meets knows whose it is."),
	TL("A wedding band loses its singer an hour before the ceremony, in a village where everyone sings."),
	TL("The ferry does not come. The island has one shop, one secret, and winter coming."),
	TL("A cartographer is hired to map a town that rearranges itself every night."),
	TL("Two estranged brothers inherit a boat neither of them can sail alone."),
	TL("A radio host takes a call from herself, twenty years younger."),
	TL("The museum's night guard notices one painting changes a little every night."),
	TL("A beekeeper's bees start spelling words with their flight, or so the village believes."),
	TL("An apprentice clockmaker must repair the tower clock before the festival, and it is gaining time."),
	TL("A letter arrives forty years late, and the addressee still lives at the address."),
	TL("Two chess players have played the same game by post for thirty years. One of them has died."),
	TL("A small theatre company performs in a town where theatre was banned a century ago."),
	TL("The river froze, and for one week the two banks are one town again."),
	TL("A gardener grows the only tree of its kind, and everyone wants a cutting."),
	TL("An interpreter at a summit hears a sentence nobody said."),
	TL("A child trades places with the school caretaker for a day, and neither wants to trade back."),
	TL("The last train of the night stops between stations, and the passengers start telling the truth."),
	TL("A violin maker hears her own instrument played in a street she has never visited."),
	TL("Two neighbours have feuded over a fence for decades; the fence falls down in a storm."),
	TL("A lighthouse, a storm, and a ship that answers the light with one of its own."),
	TL("An archivist finds a photograph of next year's parade, with herself in it."),
	TL("A soup kitchen cook can tell, from one spoonful, what the eater most regrets."),
	TL("The village well runs dry the same week a stranger arrives with a divining rod."),
	TL("A retired acrobat teaches the mayor's daughter to walk the wire between the church towers."),
	TL("Two lighthouse keepers on neighbouring rocks signal each other a story, one flash at a time."),
	TL("A bookseller keeps one shelf for books that have not been written yet, and it is filling up."),
	TL("An old ferry captain makes one last crossing with the passengers of forty years ago."),
	TL("A beekeeper, a blacksmith and a baker must save the harvest festival with one day's notice."),
	TL("The town crier loses his voice on the day of the most important announcement of his life."),
	TL("A young cartographer's first map is of her grandmother's garden, and it is not to scale."),
	TL("Two rival lighthouse families, one light, and a winter that will not end."),
	TL("A night watchman in a seed vault talks to the seeds, and one night something answers."),
	TL("An innkeeper at a crossroads keeps a guest book where travellers write what they are running from."),
	TL("A choir that has sung together for fifty years must learn one new song, by heart, by Sunday."),
	TL("The bridge keeper collects a toll of one story from everyone who crosses, and is owed a last one."),
}

var writingPromptRand = rand.New(rand.NewSource(time.Now().UnixNano()))

// randomWritingPrompt is one prompt line: from the seed file's
// sections when there are any (half the time), else a built-in
// line, never the same as last when there is a choice.
func randomWritingPrompt(seed []llmSeedPrompt, last string) string {
	for tries := 0; tries < 8; tries++ {
		var line string
		if len(seed) > 0 && writingPromptRand.Intn(2) == 0 {
			sp := seed[writingPromptRand.Intn(len(seed))]
			line = strings.TrimSpace(sp.Text)
			if i := strings.IndexByte(line, '\n'); i >= 0 {
				line = strings.TrimSpace(line[:i])
			}
			if line == "" {
				line = sp.Title
			}
		} else {
			line = writingPromptLines[writingPromptRand.Intn(len(writingPromptLines))]
		}
		if line != "" && line != last {
			return line
		}
	}
	return writingPromptLines[0]
}

// writingPromptStartText is a new document begun from a writing
// prompt: the prompt kept at the top as a comment the writer can
// delete, then room to write. Screenplay: a synopsis under a
// section; Markdown: an HTML comment and a heading space.
func writingPromptStartText(prompt string, markdown bool) string {
	prompt = strings.TrimSpace(prompt)
	if markdown {
		return "<!-- Writing prompt: " + prompt + " -->\n\n# \n\n"
	}
	return "# Act One\n\n= " + prompt + "\n\nINT. \n"
}
