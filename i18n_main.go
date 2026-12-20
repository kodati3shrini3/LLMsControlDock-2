// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// fmt fills a number into a translated phrase.
	"fmt"
	// regexp recognises the count words and dates that Go code writes in English.
	"regexp"
	// strings splits and compares text.
	"strings"
) // end of imports

// phrasePrefix marks the catalogue keys whose key is the English text itself; these translate texts that Go code builds in English (headings, tooltips, tags, state words).
const phrasePrefix = "p:"

// tp returns the translation of an English phrase made by Go code; a phrase without a translation stays English, so a gap never breaks a page.
func tp(lang, english string) string {
	// English needs no lookup.
	if lang == defaultLang {
		// Unchanged.
		return english
	} // end of the English check
	// Look the phrase up in the chosen language.
	if s, ok := catalogue[lang][phrasePrefix+english]; ok && s != "" {
		// Found.
		return s
	} // end of the lookup
	// Not translated: keep the English text.
	return english
} // end of tp

// hasPhrase says whether the phrase has a translation in the language (used by the tests).
func hasPhrase(lang, english string) bool {
	// Look the key up.
	s, ok := catalogue[lang][phrasePrefix+english]
	// It must exist and not be empty.
	return ok && s != ""
} // end of hasPhrase

// localizeTip translates the heading, the three parts and the labels of one help bubble; the "also known as" task names are the official Hugging Face names and stay as they are.
func localizeTip(lang string, t tipView) tipView {
	// Titles and parts.
	t.Title, t.Plain, t.Example, t.Decide = tp(lang, t.Title), tp(lang, t.Plain), tp(lang, t.Example), tp(lang, t.Decide)
	// The labels in front of the parts.
	t.LblExample, t.LblDecide, t.LblAlso = tr(lang, "tip.example"), tr(lang, "tip.decide"), tr(lang, "tip.also")
	// Hand it back.
	return t
} // end of localizeTip

// countRe recognises the count text "7 models".
var countRe = regexp.MustCompile(`^(\d+) models$`)

// localizeCount translates "1 model" and "N models".
func localizeCount(lang, s string) string {
	// The singular.
	if s == "1 model" {
		// Translated.
		return tp(lang, s)
	} // end of the singular
	// The plural, with its number.
	if m := countRe.FindStringSubmatch(s); m != nil {
		// Fill the number into the translated pattern.
		return fmt.Sprintf(tp(lang, "%d models"), atoiOr0(m[1]))
	} // end of the plural
	// Anything else stays.
	return s
} // end of localizeCount

// atoiOr0 turns digits into a number; the regular expression guarantees digits.
func atoiOr0(s string) int {
	// Build the number digit by digit.
	n := 0
	// Each digit.
	for _, r := range s {
		// Shift and add.
		n = n*10 + int(r-'0')
	} // end of the loop
	// Done.
	return n
} // end of atoiOr0

// windowRe recognises the history length "30 minutes".
var windowRe = regexp.MustCompile(`^(\d+) minutes$`)

// localizeWindow translates the chart history length ("1 minute", "N minutes").
func localizeWindow(lang, s string) string {
	// The singular.
	if s == "1 minute" {
		// Translated.
		return tp(lang, s)
	} // end of the singular
	// The plural.
	if m := windowRe.FindStringSubmatch(s); m != nil {
		// Fill the number into the translated pattern.
		return fmt.Sprintf(tp(lang, "%d minutes"), atoiOr0(m[1]))
	} // end of the plural
	// Anything else stays.
	return s
} // end of localizeWindow

// monthNames holds the short month names per language, January first.
var monthNames = map[string][12]string{
	// German.
	"de": {"Jan.", "Feb.", "März", "Apr.", "Mai", "Juni", "Juli", "Aug.", "Sept.", "Okt.", "Nov.", "Dez."},
	// French.
	"fr": {"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."},
} // end of monthNames

// englishMonths are the short names Go writes.
var englishMonths = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

// whenRe recognises "2 Jan 2006 15:04 MST".
var whenRe = regexp.MustCompile(`^(\d{1,2}) ([A-Z][a-z]{2}) (\d{4}) (.+)$`)

// localizeWhen writes the date of a deleted model in the language ("2. Dez. 2026 15:04 CET" in German); the time and the zone stay as they are.
func localizeWhen(lang, s string) string {
	// English stays.
	names, ok := monthNames[lang]
	// No names for this language.
	if !ok {
		// Unchanged.
		return s
	} // end of the language check
	// Split the English date.
	m := whenRe.FindStringSubmatch(s)
	// Not the expected shape: leave it.
	if m == nil {
		// Unchanged.
		return s
	} // end of the shape check
	// Find the month.
	for i, en := range englishMonths {
		// A match.
		if en == m[2] {
			// German writes the day with a dot.
			day := m[1]
			// Add the dot.
			if lang == "de" {
				// "2." for the second.
				day += "."
			} // end of the German dot
			// Put the date together.
			return day + " " + names[i] + " " + m[3] + " " + m[4]
		} // end of the match
	} // end of the month loop
	// Unknown month: leave it.
	return s
} // end of localizeWhen

// localizeTags translates the tags under a model name.
func localizeTags(lang string, tags []string) []string {
	// Nothing to do.
	if len(tags) == 0 {
		// Unchanged.
		return tags
	} // end of the empty check
	// Make a new list, so the original (shared with the history) is never changed.
	out := make([]string, len(tags))
	// Translate each.
	for i, t := range tags {
		// One tag.
		out[i] = tp(lang, t)
	} // end of the loop
	// Hand it back.
	return out
} // end of localizeTags

// localizeTable translates the table of installed models: headings, bubbles, groups, tags, state words, timers and the greyed rows of deleted models.
func localizeTable(lang string, v tableView) tableView {
	// English needs nothing.
	if lang == defaultLang {
		// Unchanged.
		return v
	} // end of the English check
	// Columns: title, lines and bubble.
	cols := make([]columnView, len(v.Columns))
	// Translate each.
	for i, c := range v.Columns {
		// Lines: a special split for the long headings, otherwise the translated title on one line.
		lines := []string{tp(lang, c.Title)}
		// The long headings carry their own line break, written with a bar.
		if raw := tp(lang, "lines:"+c.Title); raw != "lines:"+c.Title {
			// Split at the bar.
			lines = strings.Split(raw, "|")
		} // end of the line check
		// Keep the English title for the lookup of the tip (already done by the builder), translate the visible parts.
		cols[i] = columnView{Title: tp(lang, c.Title), Lines: lines, Tip: localizeTip(lang, c.Tip)}
	} // end of the column loop
	// Replace the columns.
	v.Columns = cols
	// The bubble of "How models are grouped".
	v.GroupedTip = localizeTip(lang, v.GroupedTip)
	// Groups.
	groups := make([]groupView, len(v.Groups))
	// Translate each.
	for gi, g := range v.Groups {
		// Heading, count and bubble.
		ng := groupView{Heading: tp(lang, g.Heading), CountText: localizeCount(lang, g.CountText), Tip: localizeTip(lang, g.Tip)}
		// Rows.
		for _, r := range g.Rows {
			// Tags, state word and timer words.
			r.Tags, r.StateWord, r.Timer = localizeTags(lang, r.Tags), tp(lang, r.StateWord), tp(lang, r.Timer)
			// The "last modified" cell can say "unknown".
			if len(r.Cells) > 7 {
				// Copy the cells first, so the original is not changed.
				cells := append([]string(nil), r.Cells...)
				// Translate the one cell.
				cells[7] = tp(lang, cells[7])
				// Use the copy.
				r.Cells = cells
			} // end of the cells check
			// Keep the row.
			ng.Rows = append(ng.Rows, r)
		} // end of the row loop
		// Keep the group.
		groups[gi] = ng
	} // end of the group loop
	// Replace the groups.
	v.Groups = groups
	// Deleted rows: tags and the date.
	del := make([]deletedRow, len(v.Deleted))
	// Translate each.
	for i, d := range v.Deleted {
		// Tags and date.
		d.Tags, d.WhenText = localizeTags(lang, d.Tags), localizeWhen(lang, d.WhenText)
		// Keep it.
		del[i] = d
	} // end of the loop
	// Replace the deleted rows.
	v.Deleted = del
	// Hand it back.
	return v
} // end of localizeTable

// localize translates, in place, the texts of the main page that Go code builds in English.
func (d *pageData) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Unchanged.
		return
	} // end of the English check
	// Where the Ollama address came from, and the company line.
	d.AddressSource, d.CompanyAILine = tp(d.Lang, d.AddressSource), tp(d.Lang, d.CompanyAILine)
	// The table of installed models.
	d.Table = localizeTable(d.Lang, d.Table)
	// The bubbles of the monitoring headings.
	d.HealthTip, d.EventsTip, d.ChartsTip, d.DetailsTip = localizeTip(d.Lang, d.HealthTip), localizeTip(d.Lang, d.EventsTip), localizeTip(d.Lang, d.ChartsTip), localizeTip(d.Lang, d.DetailsTip)
	// "none since this monitor started".
	d.Health.LastOK = localizeWhen(d.Lang, tp(d.Lang, d.Health.LastOK))
	// The time the monitor started, written with the language's month name.
	d.Events.Started = localizeWhen(d.Lang, d.Events.Started)
	// The chart history length.
	d.Charts.WindowText = localizeWindow(d.Lang, d.Charts.WindowText)
	// The event lines, the chart texts and the memory rows.
	d.Events, d.Charts, d.Memory = localizeEvents(d.Lang, d.Events), localizeCharts(d.Lang, d.Charts), localizeMemory(d.Lang, d.Memory)
	// The notice at the top is one more event row, translated the same way, on a copy.
	if d.Notice != nil {
		// A view of one row.
		one := localizeEvents(d.Lang, eventsView{Rows: []eventRow{*d.Notice}})
		// Keep the translated copy.
		d.Notice = &one.Rows[0]
	} // end of the notice check
	// The offline reason, the table error and the hint of the desktop icon.
	d.Reason, d.TableError, d.DesktopHint = localizeFindSentence(d.Lang, d.Reason), localizeFindSentence(d.Lang, d.TableError), localizeFindSentence(d.Lang, d.DesktopHint)
} // end of localize
