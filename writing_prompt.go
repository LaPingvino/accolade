// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"math/rand/v2"
	"strings"
	"unicode"
)

// Writing prompts: one random line to get started (Joop,
// 2026-12-29: "much much simpler, just random line each time
// helps get started, reroll"). A writing prompt is the writer's
// premise seed — never an instruction to a model; what Accolade
// says to a model internally is not a user-facing label. The
// lines and fragments below are Accolade's own, under its
// licence. Most prompts are composed: a template with slots —
// character, setting, complication, object, tone — filled from
// the fragment pools, so the combinations run to millions and a
// part can be rerolled on its own; the whole lines below still
// join in. A seed file's sections join them too: a section
// titled Characters, Settings, Complications, Objects, Tones or
// Templates contributes its lines as fragments for that slot
// (the writer's own, weighted to come up often), a line with
// {character} and the like in it is a template, and any other
// section is a whole prompt line as before.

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

// The fragment pools a prompt is composed from. Characters are
// singular noun phrases with their article, settings phrases of
// place, complications whole clauses, objects noun phrases with
// their article, tones kinds of story: each fits its slot in
// every template below, whatever the others rolled.

var writingPromptCharacters = []string{
	TL("a lighthouse keeper who has not spoken in ten years"),
	TL("a night-bus driver on the last route out of town"),
	TL("a translator who dreams in a language she does not speak"),
	TL("a beekeeper whose bees have started spelling words"),
	TL("a cartographer hired to map a town that rearranges itself at night"),
	TL("a wedding singer who has lost her voice"),
	TL("an apprentice clockmaker with one day to repair the tower clock"),
	TL("a museum night guard who talks to the paintings"),
	TL("a retired acrobat who is now afraid of heights"),
	TL("a soup-kitchen cook who can taste what people regret"),
	TL("a ferry captain making one last crossing"),
	TL("a bookseller with a shelf for books not yet written"),
	TL("a town crier who has lost his voice"),
	TL("an archivist who found a photograph of next year"),
	TL("a gardener growing the only tree of its kind"),
	TL("an interpreter who hears sentences nobody said"),
	TL("a violin maker searching for her own instrument"),
	TL("a bridge keeper who collects a toll of stories"),
	TL("a radio host who takes calls from the past"),
	TL("a chess player in a thirty-year game by post"),
	TL("a blacksmith who shoes horses for a travelling circus"),
	TL("a school caretaker who knows every child's hiding place"),
	TL("a weather forecaster who is always right a day too late"),
	TL("a locksmith who can open any door except one"),
	TL("a midwife in a village where no child has been born for years"),
	TL("a postman who delivers letters forty years late"),
	TL("a choir conductor with a choir of fifty years' standing"),
	TL("an innkeeper whose guest book records what travellers run from"),
	TL("a seed-vault watchman who talks to the seeds"),
	TL("a pair of rival bakers sharing one oven"),
	TL("a pair of estranged brothers who inherit a boat neither can sail alone"),
	TL("a young mapmaker drawing her grandmother's garden, not to scale"),
	TL("a diviner with a rod, newly arrived in a dry village"),
	TL("a theatre director in a town where theatre was banned"),
	TL("a dog who walks home across three towns"),
	TL("a grandmother who has kept every train ticket of her life"),
	TL("a harbourmaster who logs ships that never arrive"),
	TL("a sign-language interpreter at a silent film festival"),
	TL("a candlemaker in a town that has just got electricity"),
	TL("a night watchman at a botanical garden"),
}

var writingPromptSettings = []string{
	TL("in a harbour town where the ferry has stopped coming"),
	TL("in a village with one shop, one secret, and winter coming"),
	TL("at a crossroads inn on the old pilgrim road"),
	TL("in a town split by a river, in the week it freezes"),
	TL("on the last train of the night, stopped between stations"),
	TL("in a market town on the morning of the fair"),
	TL("at a lighthouse being automated after a hundred years"),
	TL("in a mountain village cut off by the first snow"),
	TL("in a city where every street was renamed in one night"),
	TL("at a small theatre that seats forty, if nobody breathes out"),
	TL("in a garden that grows one impossible tree"),
	TL("on an island with more goats than people"),
	TL("in a railway station where the departure board lies"),
	TL("at a wedding where the band has lost its singer"),
	TL("in a library open only at night"),
	TL("in a valley where the church bells ring underwater"),
	TL("at a border crossing that moved in the night"),
	TL("in a fishing port where the boats come home empty"),
	TL("in a school where the caretaker knows every hiding place"),
	TL("on a bridge where the toll is one story"),
	TL("in a town where theatre was banned a century ago"),
	TL("at a seed vault at the end of the world"),
	TL("in a street that appears on no map"),
	TL("in a village where everyone sings, except one person"),
	TL("at a fairground that arrives a week early"),
	TL("in a house with a room that is only there on Tuesdays"),
	TL("on a night bus whose stops are not on the route"),
	TL("in a bakery that opens before dawn and closes when the bread runs out"),
	TL("at a harbour where a ship answers the light with one of its own"),
	TL("in a town that rearranges itself every night"),
}

var writingPromptComplications = []string{
	TL("the ferry does not come"),
	TL("a letter arrives forty years late"),
	TL("the river freezes and the two banks are one town again"),
	TL("one painting changes a little every night"),
	TL("the tower clock starts gaining time"),
	TL("a stranger arrives with a divining rod the week the well runs dry"),
	TL("the fence between two feuding neighbours falls down in a storm"),
	TL("a child washes ashore knowing everyone's name"),
	TL("the same passenger keeps appearing at stops that are not on the route"),
	TL("a photograph of next year's parade turns up in the archive"),
	TL("the bees begin spelling words with their flight"),
	TL("a voice on the radio is twenty years younger and familiar"),
	TL("the last train stops between stations and the passengers start telling the truth"),
	TL("an instrument is heard playing in a street that does not exist"),
	TL("the harvest festival must be saved with one day's notice"),
	TL("the most important announcement of the year must be made by someone who has lost their voice"),
	TL("a map turns out to be accurate in every detail except one street"),
	TL("two old rivals are forced to share the last of something"),
	TL("the guest book gains an entry in handwriting nobody recognises"),
	TL("a new song must be learned by heart by Sunday"),
	TL("the toll owed is the last story anyone will ever tell"),
	TL("electricity arrives in a town that has always lived by candlelight"),
	TL("the border moves overnight and half the village wakes in another country"),
	TL("a ship answers the light with a light of its own"),
	TL("the well runs dry in the same week as the wedding"),
	TL("every clock in town stops at a different time"),
	TL("a book that has not been written yet appears on the shelf, finished"),
	TL("the snow cuts the road for exactly one week"),
	TL("a stranger knows the words to a song that was never written down"),
	TL("the dog comes home after three years, wearing a collar with a new name"),
	TL("the departure board starts listing trains to places that closed years ago"),
	TL("a room appears in the house that was not there yesterday"),
	TL("the choir's oldest singer announces she will sing one last time"),
	TL("the map of the garden is not to scale, and something in it is moving"),
	TL("an old game by post receives its final move"),
	TL("the seeds in the vault begin to sprout in the dark"),
}

var writingPromptObjects = []string{
	TL("a brass key that fits no lock in town"),
	TL("a letter addressed to someone who still lives at the address"),
	TL("a photograph of next year's parade"),
	TL("a violin with a name carved inside it"),
	TL("a guest book full of other people's secrets"),
	TL("a map that is not to scale"),
	TL("a divining rod that points at people, not water"),
	TL("a train ticket dated forty years ago"),
	TL("a jar of honey that tastes of a particular summer"),
	TL("a clock that gains a minute every day"),
	TL("a boat that needs two people to sail it"),
	TL("a shelf of books that have not been written yet"),
	TL("a toll receipt for one story, unpaid"),
	TL("a song nobody remembers writing"),
	TL("a seed that should not sprout for a hundred years"),
	TL("a lighthouse logbook with one page missing"),
	TL("a wedding ring found in a loaf of bread"),
	TL("a chess move sealed in an envelope for thirty years"),
	TL("a key to a room that is only there on Tuesdays"),
	TL("a bell that rings underwater"),
	TL("a recipe written in a hand nobody knows"),
	TL("a ferry ticket for a crossing that never happened"),
	TL("a cutting from the only tree of its kind"),
	TL("a radio that picks up last year's broadcasts"),
	TL("a fence post carved with forty years of initials"),
	TL("a candle that burns blue near a lie"),
	TL("a departure board that lies"),
	TL("a collar with a new name on it"),
	TL("an oven that two rivals must share"),
	TL("a story owed to the bridge keeper"),
}

var writingPromptTones = []string{
	TL("a quiet comedy"),
	TL("a folk tale"),
	TL("a gentle mystery"),
	TL("a story told backwards"),
	TL("a winter's tale"),
	TL("a comedy of manners"),
	TL("a small epic"),
	TL("a ghost story with no ghost in it"),
	TL("a love story between enemies"),
	TL("a tale of one week"),
	TL("a story in letters"),
	TL("a fable for grown-ups"),
	TL("a slow-burning secret"),
	TL("a celebration that goes wrong"),
	TL("a homecoming"),
	TL("a story about learning one new thing"),
}

// writingPromptTemplates are the shapes a composed prompt takes:
// {character}, {character2}, {setting}, {complication},
// {object} and {tone} are the slots, capitalised where the
// template starts a sentence with one. A seed file's own
// templates use the same slots.
var writingPromptTemplates = []string{
	TL("{Character} {setting}, but {complication}."),
	TL("{Setting}, {character} finds {object} — and {complication}."),
	TL("When {complication}, {character} {setting} must decide what {object} is for."),
	TL("{Tone}: {character} {setting}, and {object} changes everything."),
	TL("{Character} and {character2} meet {setting}, the week {complication}."),
	TL("All {character} wants is {object}. Then {complication}."),
	TL("What does {character} do when {complication} {setting}?"),
	TL("{Object} turns up {setting}, and {character} is the only one who knows why."),
	TL("{Character} has one week {setting} before everything changes: {complication}."),
	TL("It begins with {object} {setting}, and with {character}, who should have left it alone."),
	TL("{Complication} — and {character} {setting} is the only one who noticed."),
	TL("By the time {complication}, {character} {setting} has already promised {object} to the wrong person."),
	TL("{Character} keeps {object} {setting}, and tells nobody. Then {complication}."),
	TL("A story about {character} {setting}, {object}, and the week {complication}."),
}

// writingPromptIntN is rand/v2's global IntN (seeded by the
// runtime, safe beside other goroutines); a test swaps in a
// seeded source's IntN for a repeatable roll.
var writingPromptIntN = rand.IntN

// writingPromptParts is one composed prompt before it is a line:
// the template and the fragment in each slot, kept apart so one
// part can be rerolled and the rest stay (the dialog's Reroll
// only row). Fragments are kept as written (the English the pools
// hold, or the seed file's own words); line translates.
type writingPromptParts struct {
	template     string
	character    string
	character2   string
	setting      string
	complication string
	object       string
	tone         string
}

// line is the parts as one prompt line: the template in the
// interface's language, its slots filled with the fragments in
// theirs (a seed fragment, unknown to the translations, stands
// as the writer wrote it), capitalised where the template asks.
func (p writingPromptParts) line() string {
	cap := func(s string) string {
		r := []rune(T(s))
		if len(r) > 0 {
			r[0] = unicode.ToUpper(r[0])
		}
		return string(r)
	}
	return strings.NewReplacer(
		"{character2}", T(p.character2), "{Character2}", cap(p.character2),
		"{character}", T(p.character), "{Character}", cap(p.character),
		"{setting}", T(p.setting), "{Setting}", cap(p.setting),
		"{complication}", T(p.complication), "{Complication}", cap(p.complication),
		"{object}", T(p.object), "{Object}", cap(p.object),
		"{tone}", T(p.tone), "{Tone}", cap(p.tone),
	).Replace(T(p.template))
}

// uses reports whether the template has the slot in it, so a
// reroll of that part would change the line.
func (p writingPromptParts) uses(slot string) bool {
	return strings.Contains(p.template, "{"+slot+"}") ||
		strings.Contains(p.template, "{"+strings.ToUpper(slot[:1])+slot[1:]+"}")
}

// writingPromptPools is every pool a prompt can draw from: the
// built-in fragments, and the seed file's own joined in — slot
// sections' lines as fragments, lines with slots in them as
// templates, other sections as whole lines. The writer's own
// fragments are weighted (seedWeight copies), so a seed file of
// a dozen characters is not drowned by the built-in forty.
type writingPromptPoolSet struct {
	templates, characters, settings, complications, objects, tones []string
	whole                                                          []string // seed sections that are whole prompt lines
}

const writingPromptSeedWeight = 4

func writingPromptPools(seed []llmSeedPrompt) writingPromptPoolSet {
	pools := writingPromptPoolSet{
		templates:     append([]string{}, writingPromptTemplates...),
		characters:    append([]string{}, writingPromptCharacters...),
		settings:      append([]string{}, writingPromptSettings...),
		complications: append([]string{}, writingPromptComplications...),
		objects:       append([]string{}, writingPromptObjects...),
		tones:         append([]string{}, writingPromptTones...),
	}
	add := func(pool *[]string, frags []string) {
		for _, f := range frags {
			for i := 0; i < writingPromptSeedWeight; i++ {
				*pool = append(*pool, f)
			}
		}
	}
	for _, sp := range seed {
		lines := seedFragmentLines(sp.Text)
		switch seedPromptSlot(sp.Title) {
		case "character":
			add(&pools.characters, lines)
		case "setting":
			add(&pools.settings, lines)
		case "complication":
			add(&pools.complications, lines)
		case "object":
			add(&pools.objects, lines)
		case "tone":
			add(&pools.tones, lines)
		case "template":
			add(&pools.templates, lines)
		default:
			// a line with slots in it is a template wherever
			// it stands; the rest of the section is a whole
			// prompt, its first line as before
			whole := ""
			for _, l := range lines {
				if strings.Contains(l, "{") && strings.Contains(l, "}") {
					add(&pools.templates, []string{l})
				} else if whole == "" {
					whole = l
				}
			}
			if whole == "" && len(lines) == 0 {
				whole = strings.TrimSpace(sp.Title)
			}
			if whole != "" {
				pools.whole = append(pools.whole, whole)
			}
		}
	}
	return pools
}

// seedPromptSlot is the slot a seed section's title names, "" for
// a section that is a whole prompt. The names a writer would
// naturally head a list with, singular or plural.
func seedPromptSlot(title string) string {
	switch strings.ToLower(strings.TrimSpace(title)) {
	case "character", "characters", "people", "cast":
		return "character"
	case "setting", "settings", "place", "places", "location", "locations":
		return "setting"
	case "complication", "complications", "twist", "twists", "problem", "problems":
		return "complication"
	case "object", "objects", "thing", "things", "prop", "props":
		return "object"
	case "tone", "tones", "genre", "genres", "mood", "moods":
		return "tone"
	case "template", "templates":
		return "template"
	}
	return ""
}

// seedFragmentLines is a seed section's lines as fragments: one
// per line, list marks taken off, blanks and overlong lines left
// out (a fragment is a phrase, not a paragraph).
func seedFragmentLines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(
			strings.TrimPrefix(line, "- "), "* "), "• "))
		if line == "" || len([]rune(line)) > 200 {
			continue
		}
		out = append(out, line)
		if len(out) >= 100 {
			break
		}
	}
	return out
}

func pickPromptFragment(pool []string, not string) string {
	for tries := 0; tries < 16; tries++ {
		if f := pool[writingPromptIntN(len(pool))]; f != not {
			return f
		}
	}
	for _, f := range pool {
		if f != not {
			return f
		}
	}
	return pool[0]
}

// randomWritingPromptParts is one prompt and, when it was
// composed, its parts: a seed file's whole line half the time
// when there are any (the writer's own prompts first, as
// before), else a composed prompt, with a built-in whole line
// now and then for the shapes composition does not make. Never
// the same line as last when there is a choice.
func randomWritingPromptParts(seed []llmSeedPrompt, last string) (writingPromptParts, string, bool) {
	pools := writingPromptPools(seed)
	for tries := 0; tries < 16; tries++ {
		switch {
		case len(pools.whole) > 0 && writingPromptIntN(2) == 0:
			if line := pickPromptFragment(pools.whole, last); line != last {
				return writingPromptParts{}, line, false
			}
		case writingPromptIntN(4) == 0:
			if line := T(pickPromptFragment(writingPromptLines, last)); line != last {
				return writingPromptParts{}, line, false
			}
		default:
			parts := writingPromptParts{
				template:     pickPromptFragment(pools.templates, ""),
				character:    pickPromptFragment(pools.characters, ""),
				character2:   pickPromptFragment(pools.characters, ""),
				setting:      pickPromptFragment(pools.settings, ""),
				complication: pickPromptFragment(pools.complications, ""),
				object:       pickPromptFragment(pools.objects, ""),
				tone:         pickPromptFragment(pools.tones, ""),
			}
			if parts.character2 == parts.character {
				parts.character2 = pickPromptFragment(pools.characters, parts.character)
			}
			if line := parts.line(); line != last {
				return parts, line, true
			}
		}
	}
	return writingPromptParts{}, T(writingPromptLines[0]), false
}

// rerollPart rolls one slot again — character, setting,
// complication, object or tone — keeping the template and every
// other part, and gives the new line. The fragment rolled is
// never the one it replaces when the pool has another.
func (p *writingPromptParts) rerollPart(seed []llmSeedPrompt, slot string) string {
	pools := writingPromptPools(seed)
	switch slot {
	case "character":
		p.character = pickPromptFragment(pools.characters, p.character)
		if p.character2 == p.character {
			p.character2 = pickPromptFragment(pools.characters, p.character)
		}
	case "setting":
		p.setting = pickPromptFragment(pools.settings, p.setting)
	case "complication":
		p.complication = pickPromptFragment(pools.complications, p.complication)
	case "object":
		p.object = pickPromptFragment(pools.objects, p.object)
	case "tone":
		p.tone = pickPromptFragment(pools.tones, p.tone)
	}
	return p.line()
}

// randomWritingPrompt is one prompt line (randomWritingPromptParts
// without the parts, for the empty document's ghost).
func randomWritingPrompt(seed []llmSeedPrompt, last string) string {
	_, line, _ := randomWritingPromptParts(seed, last)
	return line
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
