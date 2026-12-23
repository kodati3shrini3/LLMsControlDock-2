package main

import ( // import lists the packages this file uses.
	// fmt fills a found value into a translated pattern.
	"fmt"
	// regexp turns a sentence pattern into a matcher.
	"regexp"
	// strings cuts the dynamic part out of a note.
	"strings"
) // end of imports

// diskMeasuredPrefix and diskMeasuredSuffix surround the place name in the note "Measured on the disk of X. If Ollama runs ..."; the middle is data and stays as it is.
const (
	// diskMeasuredPrefix starts the note.
	diskMeasuredPrefix = "Measured on the disk of "
	// diskMeasuredSuffix ends the note.
	diskMeasuredSuffix = ". If Ollama runs in Docker or keeps its models on another disk, type the free space of that disk instead."
) // end of the constants

// localizeDiskNote translates the disk note, including the one with the place name in it.
func localizeDiskNote(lang, s string) string {
	// The note that carries the place name.
	if strings.HasPrefix(s, diskMeasuredPrefix) && strings.HasSuffix(s, diskMeasuredSuffix) {
		// The name between the two parts.
		where := strings.TrimSuffix(strings.TrimPrefix(s, diskMeasuredPrefix), diskMeasuredSuffix)
		// Fill it into the translated pattern; with no translation the English pattern is filled the same way.
		return fmt.Sprintf(tp(lang, diskMeasuredPrefix+"%v"+diskMeasuredSuffix), where)
	} // end of the place-name note
	// The other notes are fixed phrases.
	return tp(lang, s)
} // end of localizeDiskNote

// localizeGPU translates the graphics card line, keeping the name that was found.
func localizeGPU(lang, s string) string {
	// The line with a card name.
	if name, ok := strings.CutPrefix(s, "Found: "); ok {
		// Fill the name into the translated pattern.
		return fmt.Sprintf(tp(lang, "Found: %v"), name)
	} // end of the found line
	// The other lines are fixed phrases.
	return tp(lang, s)
} // end of localizeGPU

// localizeIcon translates the word and the tooltip of a state icon.
func localizeIcon(lang string, ic iconView) iconView {
	// The two texts.
	ic.Label, ic.Text = tp(lang, ic.Label), tp(lang, ic.Text)
	// Hand it back.
	return ic
} // end of localizeIcon

// localize translates what the Find LLM page builds in Go, just before the page is drawn; English stays as it is.
func (d *findPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The help bubbles are shared by all visitors, so a translated copy is made.
	tips := make(map[string]tipView, len(d.Tips))
	// Translate each.
	for k, t := range d.Tips {
		// One bubble.
		tips[k] = localizeTip(d.Lang, t)
	} // end of the bubble loop
	// Use the copy.
	d.Tips = tips
	// The ability boxes: their words and their bubbles.
	for i := range d.Abilities {
		// One box.
		d.Abilities[i].Label, d.Abilities[i].Tip = tp(d.Lang, d.Abilities[i].Label), localizeTip(d.Lang, d.Abilities[i].Tip)
	} // end of the abilities
	// The size and memory classes: the word and the number explanation.
	for _, list := range [][]findTick{d.Sizes, d.Contexts} {
		// One class list.
		for i := range list {
			// One box.
			list[i].Label, list[i].Range = tp(d.Lang, list[i].Label), tp(d.Lang, list[i].Range)
		} // end of the list
	} // end of the class lists
	// The fields of use.
	for i := range d.Domains {
		// One box.
		d.Domains[i].Label, d.Domains[i].Tip = tp(d.Lang, d.Domains[i].Label), tp(d.Lang, d.Domains[i].Tip)
	} // end of the fields
	// The notes and the graphics card line.
	d.DiskNote, d.MemNote, d.GPU = localizeDiskNote(d.Lang, d.DiskNote), tp(d.Lang, d.MemNote), localizeGPU(d.Lang, d.GPU)
	// The sentences built from the search.
	d.UpdatedNote, d.CopyNote, d.Error = localizeFindSentence(d.Lang, d.UpdatedNote), localizeFindSentence(d.Lang, d.CopyNote), localizeFindSentence(d.Lang, d.Error)
	// The note about the installed models, which may hold two sentences.
	d.InstalledNote = localizeInstalledNote(d.Lang, d.InstalledNote)
	// The problems with what was typed, in a copy so nothing shared changes.
	problems := make([]string, len(d.Problems))
	// Translate each.
	for i, p := range d.Problems {
		// One problem.
		problems[i] = localizeFindSentence(d.Lang, p)
	} // end of the problems
	// Use the copy.
	d.Problems = problems
	// The kept search is shared between visitors and languages, so the lists are copied before anything in them is translated.
	d.Results, d.CloudResults = append([]resultView(nil), d.Results...), append([]resultView(nil), d.CloudResults...)
	// The state icons and the sentences of the models and their versions.
	for _, list := range [][]resultView{d.Results, d.CloudResults} {
		// One list of models.
		for ri := range list {
			// The model's icon.
			list[ri].Icon = localizeIcon(d.Lang, list[ri].Icon)
			// The sentences of the model: the unavailable reason, the Ollama version note and the matched choices (copied, because the list is kept between requests).
			list[ri].Unavailable, list[ri].OllamaNote = localizeFindSentence(d.Lang, list[ri].Unavailable), localizeFindSentence(d.Lang, list[ri].OllamaNote)
			// A copy of the matched choices.
			because := make([]string, len(list[ri].Because))
			// Translate each.
			for bi, b := range list[ri].Because {
				// One choice.
				because[bi] = localizeFindSentence(d.Lang, b)
			} // end of the choices
			// Use the copy.
			list[ri].Because = because
			// The size table gets its own copy too.
			rows := append([]versionView(nil), list[ri].SizeRows...)
			// Translate each row.
			for i := range rows {
				// One row.
				localizeVersion(d.Lang, &rows[i])
			} // end of the rows
			// Use the copy.
			list[ri].SizeRows = rows
			// The versions get a copy as well.
			vers := append([]versionView(nil), list[ri].Versions...)
			// Translate each.
			for i := range vers {
				// One version.
				localizeVersion(d.Lang, &vers[i])
			} // end of the versions
			// Use the copy.
			list[ri].Versions = vers
			// Each version's icon; the version list is rebuilt with fresh icons at every draw, so translating in place is safe.
			for vi := range list[ri].Versions {
				// One version.
				list[ri].Versions[vi].Icon = localizeIcon(d.Lang, list[ri].Versions[vi].Icon)
			} // end of the versions
		} // end of the models
	} // end of the lists
} // end of localize

// findSentencePatterns are the sentences the Find LLM page builds from the search with values in them (%v marks a value). The order matters: a pattern that is a longer version of another comes first.
var findSentencePatterns = []string{
	"needs %v of disk space; you have %v free",
	"needs about %v of memory; you have %v",
	"its context length (%v) is not in the classes you ticked",
	"Needs Ollama %v or newer (the model page on ollama.com says so). Your Ollama is %v, so downloading it would fail with \"requires a newer version of Ollama\". Update Ollama first.",
	"Needs Ollama %v or newer (the model page on ollama.com says so). This monitor could not read the version of your Ollama, so it cannot say whether yours is new enough.",
	"Needs Ollama %v or newer (the model page says so); yours (%v) is new enough.",
	"details are not available right now (%v)",
	"Field of use: %v",
	"Name contains: %v",
	"Size %v (%v)",
	"A version fits %v free disk and %v memory",
	"A version fits %v free disk",
	"A version fits %v memory",
	"ollama.com could not be reached just now (%v). This is a saved copy of the library list from %v, so it may be out of date. The versions and sizes of each model cannot be checked now; open the official page of a model to see them.",
	"The installed models could not be read just now (%v), so installed versions are not marked.",
	"ollama.com shows labels this program does not know yet: %v (number of models). They cannot be ticked here and are not shown with the models. Please report them as an issue on the project page.",
	"The Ollama library could not be read just now: %v. No saved copy of the list exists yet (one is saved after each successful search), so nothing is shown rather than something that may be out of date.",
	"Installed \u00b7 %v tokens per second \u00b7 tested %v",
	"Installed \u00b7 embedding test saved %v (no answer speed for embedding models)",
	"Free disk space: %v",
	"Memory: %v",
	// The Settings page: values and problems built in Go.
	"saved: %v (used after a restart)",
	"the %v overrides the saved address",
	"Yes (%v)",
	"Check interval: use a whole number from %v to %v seconds.",
	"Check timeout: use a whole number from %v to %v seconds.",
	"Chart history: use a whole number from %v to %v minutes.",
	"%v: use a whole number.",
	"Ollama address: %v",
	"The settings could not be saved: %v",
	"\"%v\" is not a number between 0 and 100000",
	// The About page: a folder that does not exist yet, the share of the machine's memory, and the disk line.
	"not yet: %v",
	"about %v of the %v this computer has",
	"%v, on a disk with %v free",
	// The reason Ollama could not be reached, when it carries a status number.
	"the server answered with status %v, not 200; it may not be Ollama",
	// The Performance pages: result details, machine cells, history notes and the copy plan.
	"median of %v timed runs, model already loaded",
	"median of %v timed runs",
	"the same fixed text every time (version %v)",
	"the same fixed prompt every time (version %v)",
	"%v numbers",
	"warm (model loaded); cold: %v",
	"%v in, %v out",
	"%v in",
	"%v graphics card, %v processor and main memory",
	"The previous run was made on %v.",
	"%v (last minute)",
	"%v free of %v",
	"%v GB of %v GB",
	"%v busy",
	"memory %v",
	"the graphics card was %v busy before the test",
	"the processor load (%v) was above half of its %v cores before the test",
	"Results are saved in %v (numbers only; the last %v runs are kept).",
	"The results folder cannot be created below %v, so results are kept only until the monitor stops.",
	"The history file could not be opened (%v), so results are kept only until the monitor stops.",
	"The history file could not be read (%v), so results are kept only until the monitor stops.",
	"The result could not be saved to the file (%v), so it is kept only until the monitor stops.",
	"%v These results would be gone for good.",
	"A copy of these results is saved first, in %v, so they can still be looked at by hand (numbers only).",
	// The System check page: row texts, version and graphics-card verdicts, the problem explanations and the uninstall result.
	"%v found:",
	"%v logical (physical cores %v)",
	"%v logical (%v physical)",
	"could not be removed completely: %v",
	"tested in part: %v",
	"every feature was tested and worked; %v",
	"Ollama reported the version text %v, which this tool cannot read as a version number, so it is not judged.",
	"Ollama %v is a pre-release, so it is not judged. This tool was fully tested on %v.",
	"Ollama %v is a version this tool was tested with: every feature was tested and worked; %v",
	"Ollama %v was tested only in part: %v This tool was fully tested on %v or newer, so some features may not work here.",
	"Ollama %v is older than %v, the lowest version this tool was fully tested on, and was not tested itself. Some features may not work. A tested older version (0.21.2) did not show the model categories or run the speed test.",
	"Ollama %v is newer than any version this tool was tested with (the highest is %v). No problem is known, but it was not tested with this version.",
	"This program was built with %v, the Go version the project is developed and tested with.",
	"This program was built with %v; the project is developed and tested with Go %v. The program does not need Go to run.",
	"This build is %v: %v",
	"This build (%v/%v) is not one of the six builds this tool lists, so it is not judged.",
	"%v: the compute capability was not reported, so it cannot be judged against Ollama's published minimum (5.0 or higher).",
	"%v: compute capability %v is below the published minimum of 5.0.",
	"%v: compute capability %v is high enough, but the driver version was not reported (the published minimum is %v).",
	"%v: driver %v is older than the published minimum of %v for a card with compute capability %v.",
	"%v: compute capability %v is at least 5.0, and driver %v is at least %v.",
	"%v: Ollama lists Apple Metal as supported. It publishes no minimum for it.",
	"%v: Ollama supports AMD cards through the ROCm v7 driver stack (Linux and Windows). This tool does not judge AMD cards; check the card list on the GPU page.",
	"%v: not judged (Ollama publishes no minimum for this kind of card here).",
	"Nothing answered at %v. This tool works with Ollama only, so it can show nothing useful until Ollama runs.",
	// A Gear page sentence (settings.go and gear.go).
	"%v (not a usable value)",
	// A Gear page sentence (settings.go and gear.go).
	"up to %v words, each 1 to %v characters, one per line",
	// A Gear page sentence (settings.go and gear.go).
	"A stop word may have at most %v characters.",
	// A Gear page sentence (settings.go and gear.go).
	"At most %v stop words are allowed.",
	// A Gear page sentence (settings.go and gear.go).
	"Ollama answered the details request with status %v",
	// A Gear page sentence (settings.go and gear.go).
	"Ollama refused the change (status %v).",
	// A Load, Unload or Delete page sentence.
	"Ollama's default (%v)",
	// A Load, Unload or Delete page sentence.
	"Before deleting, a snapshot of its %v inference parameter(s) is saved in the history folder. After a restore, Restore, then View history, shows them.",
	// A Load, Unload or Delete page sentence.
	"Ollama answered the delete request with status %v",
	// A Load, Unload or Delete page sentence.
	"Ollama answered the load request with status %v",
	// A Load, Unload or Delete page sentence.
	"Ollama answered the unload request with status %v",
	// A Load, Unload or Delete page sentence.
	"Ollama refused both load requests (status %v and status %v)",
	// A Load, Unload or Delete page sentence.
	"Ollama refused both unload requests (status %v and status %v)",
	// A Load, Unload or Delete page sentence.
	"the folder for the deleted-models list could not be created: %v",
	// A Load, Unload or Delete page sentence.
	"the deleted-models list could not be encoded: %v",
	// A Load, Unload or Delete page sentence.
	"the deleted-models list could not be written: %v",
	// A Load, Unload or Delete page sentence.
	"the deleted-models list could not be protected: %v",
	// A Load, Unload or Delete page sentence.
	"the deleted-models list could not be replaced: %v",
	// A Re-test or Stop page sentence.
	"tested, but the result could not be saved: %v",
	"%v tested",
	"%v failed",
	"%v skipped",
	"%v waiting",
	"%v not started because \"Stop after this model\" button was pressed",
	"loading of %v (Ollama finishes the load by itself)",
	"a performance test of %v (Stop cancels it and unloads the model first)",
	"a re-test of the group %v (Stop cancels it and unloads the model first)",
	// A main page sentence: an event line, a chart text or a memory row.
	"Monitor started: Ollama offline (%v)",
	"Monitor started: Ollama online, %v installed, %v",
	"Ollama is back online (version %v)",
	"Ollama went offline: %v",
	"Ollama updated from %v to %v",
	"Model loaded: %v (%v)",
	"Model loaded: %v",
	"Model unloaded: %v",
	"Model unloaded early: %v, about %v before its timer ended.",
	"Ollama unloaded it to make room for %v. Ollama does this when it estimates that a new model needs more memory than is free, and its estimate can be much higher than the real use.",
	"Model installed: %v",
	"Model removed: %v",
	"%v loaded",
	"%v models",
	"%v minutes",
	"%v seconds",
	"State of Ollama in the last %v, in %v blocks of %v: %v blocks answered, %v blocks had a failed check, %v blocks have no check yet.",
	"No checks yet in the last %v.",
	"Ollama answered %v % of %v checks in the last %v; %v failed.",
	"No answer times: Ollama did not answer in the last %v.",
	"Answer time of Ollama's status check in the last %v, scale 0 to %v ms: lowest %v ms, highest %v ms, latest %v ms.",
	"%v % in GPU memory, %v % in processor memory",
	"unloads in %v",
	"Watching for %v so far.",
	// A Compare page sentence.
	"Every model gets the same fixed prompt, the same planned answer length (%v tokens), temperature 0 and the same random seed. One warm-up run is thrown away, and the middle value (median) of %v timed runs is kept. [1][3]",
	"A model is ranked only when nothing makes it unlike the rest of its group: the same precision as most of the group, a test made within %v hours of the newest one, the same Ollama version and context length, the whole model on the graphics card, a quiet machine, no other model loaded, a full-length answer and a saved character count. The last column gives the reasons. The %v-hour limit is this program's own rule.",
	"Only model in this group, so there is no like-for-like peer yet and it is shown without a rank. The nearest group is \"%v\"; models of different groups are not ranked against each other.",
	"%v: only one model, so there is nothing to rank yet.",
	"%v: no ranking yet, because fewer than two models can be compared like for like.",
	"%v embeds fastest in this group (%v), compared like for like with %v other %v.",
	"%v writes fastest in this group (%v characters per second), compared like for like with %v other %v.",
	"%v model(s) were tested with an older prompt version and cannot be compared with new tests; run their test again.",
	"%v model(s) were tested with an older prompt version and are left out; run their test again to include them.",
	"%v of the shown test(s) were made while the machine looked busy; their figures are probably too low.",
	"The figures come from %v. Each PDF or CSV you save here is written by the program into the folder %v; the browser asks for no place.",
	"different precision (%v-bit; most models here use %v)",
	"tested more than %v hours before the newest test in this group",
	"different Ollama version (%v; most use %v)",
	"different context length (%v; most use %v)",
	"the answer was shorter than the planned %v tokens",
	"%v-bit (%v)",
	"not recognised (%v)",
	"#%v, %v× slower",
	"%v% graphics card, %v% processor",
	"%v chars/s",
	"%v numbers",
	"No warranty and no liability. This software and these results are provided \"as is\", without warranty of any kind, express or implied. To the fullest extent permitted by applicable law, %v (%v), the developer (%v) and any contributors accept no liability for any loss, damage or decision arising from the use or misinterpretation of this software, these figures or any file made from them. Nothing here limits any liability that cannot be limited by law.",
	"Third parties. Names of benchmarks, models, products and publications belong to their owners. They are mentioned for reference only and do not mean that their owners endorse, or are connected with, this software or %v.",
}

// findSentenceMatchers are the patterns compiled once, in the same order.
var findSentenceMatchers = compileSentencePatterns(findSentencePatterns)

// compileSentencePatterns turns each pattern into a regular expression where every %v matches a value.
func compileSentencePatterns(patterns []string) []*regexp.Regexp {
	// One matcher per pattern.
	out := make([]*regexp.Regexp, len(patterns))
	// Build each.
	for i, p := range patterns {
		// Quote everything, then let each %v match a value (QuoteMeta leaves % and v alone).
		out[i] = regexp.MustCompile("(?s)^" + regexp.QuoteMeta(p[:0]) + replaceValues(regexp.QuoteMeta(p)) + "$")
	} // end of the pattern loop
	// The matchers.
	return out
} // end of compileSentencePatterns

// replaceValues puts a value matcher where each %v stands.
func replaceValues(quoted string) string {
	// Plain replacement is enough, because the quoted text holds no other regular expression syntax of this shape.
	return regexp.MustCompile(`%v`).ReplaceAllString(quoted, "(.+?)")
} // end of replaceValues

// localizeFindSentence translates one built sentence: a fixed phrase as it is, a sentence with values by its pattern (the values are translated too when they are phrases, such as a size word).
func localizeFindSentence(lang, s string) string {
	// English and empty text stay.
	if lang == defaultLang || s == "" {
		// Unchanged.
		return s
	} // end of the quick exit
	// A fixed phrase.
	if hasPhrase(lang, s) {
		// Translated.
		return tp(lang, s)
	} // end of the fixed phrase
	// A sentence with values.
	for i, re := range findSentenceMatchers {
		// Try the pattern.
		m := re.FindStringSubmatch(s)
		// No match: next.
		if m == nil {
			// Next pattern.
			continue
		} // end of the match check
		// The values, each translated when it is itself a phrase, a date or an update age.
		args := make([]any, 0, len(m)-1)
		// Walk them.
		for _, v := range m[1:] {
			// Keep the value when nothing applies.
			args = append(args, localizeFindValue(lang, v))
		} // end of the values
		// Fill the translated pattern.
		return fmt.Sprintf(tp(lang, findSentencePatterns[i]), args...)
	} // end of the pattern loop
	// Nothing matched: keep the English.
	return s
} // end of localizeFindSentence

// localizeFindValue translates a value inside a sentence when it is a known phrase, a date or an error text with its own pattern.
func localizeFindValue(lang, v string) string {
	// A date such as "2 Jan 2006 15:04 MST".
	if w := localizeWhen(lang, v); w != v {
		// Written in the language.
		return w
	} // end of the date check
	// A known phrase or a nested sentence.
	return localizeFindSentence(lang, v)
} // end of localizeFindValue

// ageRe recognises the update words of ollama.com such as "3 months ago".
var ageRe = regexp.MustCompile(`^(\d+) (second|minute|hour|day|week|month|year)s? ago$`)

// ageWords holds the unit words per language: singular and plural, and the way the phrase is built ("vor %d %s").
var ageWords = map[string]struct {
	// Pattern is the phrase with the number and the unit.
	Pattern string
	// One and Many are the unit in singular and plural, by English unit.
	One, Many map[string]string
}{
	// German.
	"de": {"vor %d %s",
		map[string]string{"second": "Sekunde", "minute": "Minute", "hour": "Stunde", "day": "Tag", "week": "Woche", "month": "Monat", "year": "Jahr"},
		map[string]string{"second": "Sekunden", "minute": "Minuten", "hour": "Stunden", "day": "Tagen", "week": "Wochen", "month": "Monaten", "year": "Jahren"}},
	// French.
	"fr": {"il y a %d %s",
		map[string]string{"second": "seconde", "minute": "minute", "hour": "heure", "day": "jour", "week": "semaine", "month": "mois", "year": "an"},
		map[string]string{"second": "secondes", "minute": "minutes", "hour": "heures", "day": "jours", "week": "semaines", "month": "mois", "year": "ans"}},
}

// localizeAge writes the update words of ollama.com in the language; words it does not know stay as they are.
func localizeAge(lang, s string) string {
	// Only the languages with a table.
	w, ok := ageWords[lang]
	// None.
	if !ok {
		// Unchanged.
		return s
	} // end of the language check
	// The expected shape.
	m := ageRe.FindStringSubmatch(s)
	// Another shape: keep it.
	if m == nil {
		// Unchanged.
		return s
	} // end of the shape check
	// The number and the unit.
	n, unit := atoiOr0(m[1]), m[2]
	// One takes the singular.
	word := w.Many[unit]
	// Singular.
	if n == 1 {
		// The singular word.
		word = w.One[unit]
	} // end of the singular check
	// The phrase.
	return fmt.Sprintf(w.Pattern, n, word)
} // end of localizeAge

// localizeVersion translates the texts of one version (the reason, the installed note and the age).
func localizeVersion(lang string, v *versionView) {
	// The three texts.
	v.Reason, v.Note, v.Age = localizeFindSentence(lang, v.Reason), localizeFindSentence(lang, v.Note), localizeAge(lang, v.Age)
} // end of localizeVersion

// localizeInstalledNote translates the note that may hold two sentences (the unreadable installed models, then the unknown labels).
func localizeInstalledNote(lang, s string) string {
	// The first sentence ends with this text when a second sentence follows.
	const mid = "so installed versions are not marked. "
	// Two sentences.
	if i := strings.Index(s, mid); i >= 0 {
		// Translate each and join them.
		return localizeFindSentence(lang, s[:i+len(mid)-1]) + " " + localizeFindSentence(lang, s[i+len(mid):])
	} // end of the split
	// One sentence.
	return localizeFindSentence(lang, s)
} // end of localizeInstalledNote
