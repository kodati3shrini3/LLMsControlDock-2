package main

import (
	// Regexp recognises the day and time of an older event line.
	"regexp"
	// Strings builds the date again.
	"strings"
)

// otherDayRe recognises "2 Jan 15:04:05 CET", the time of an event from an earlier day.
var otherDayRe = regexp.MustCompile(`^(\d{1,2}) ([A-Z][a-z]{2}) (\d{2}:\d{2}:\d{2} .+)$`)

// localizeEventTime writes the day of an older event line in the language ("2. Jan. 15:04:05 CET" in German); a time of today stays as it is.
func localizeEventTime(lang, s string) string {
	// The parts of the older form.
	m := otherDayRe.FindStringSubmatch(s)
	// The time of today has no day.
	names, ok := monthNames[lang]
	// Not the older form, or no names for this language.
	if m == nil || !ok {
		// Unchanged.
		return s
	} // end of the shape check
	// Find the month.
	for i, en := range englishMonths {
		// A match.
		if en == m[2] {
			// German writes the day with a dot.
			day := m[1]
			// Add it.
			if lang == "de" {
				// "2." for the second.
				day += "."
			} // end of the German dot
			// The day, the month and the time.
			return strings.Join([]string{day, names[i], m[3]}, " ")
		} // end of the month match
	} // end of the months
	// Unknown month: unchanged.
	return s
} // end of localizeEventTime

// localizeEvents translates the lines of the event log on a copy, because the rows belong to the log's view.
func localizeEvents(lang string, v eventsView) eventsView {
	// The rows as a copy.
	rows := make([]eventRow, len(v.Rows))
	// Go through them.
	for i, r := range v.Rows {
		// The time and the sentence; the symbol stays.
		r.Time, r.Text = localizeEventTime(lang, r.Time), localizeFindSentence(lang, r.Text)
		// The bold lead-in and the reason sentence, when the line has them.
		r.Label, r.Reason = localizeFindSentence(lang, r.Label), localizeFindSentence(lang, r.Reason)
		// Keep it.
		rows[i] = r
	} // end of the rows
	// Use the copy.
	v.Rows = rows
	// Hand it back.
	return v
} // end of localizeEvents

// localizeNotice translates the row of the notice on a copy; nil stays nil.
func localizeNotice(lang string, row *eventRow) *eventRow {
	// No notice, nothing to translate.
	if row == nil {
		// Unchanged.
		return nil
	} // end of the nil check
	// A view of one row.
	one := localizeEvents(lang, eventsView{Rows: []eventRow{*row}})
	// The translated copy.
	return &one.Rows[0]
} // end of localizeNotice

// localizeCharts translates the summary and the texts read out for the charts.
func localizeCharts(lang string, v chartsView) chartsView {
	// The summary may end with a second sentence about how long the monitor has been watching.
	head, tail, _ := strings.Cut(v.Summary, " Watching for ")
	// Translate the first sentence.
	summary := localizeFindSentence(lang, head)
	// And the second one, when there is one.
	if tail != "" {
		// Put the cut words back before translating.
		summary += " " + localizeFindSentence(lang, "Watching for "+tail)
	} // end of the second sentence
	// The summary and the two alternative texts.
	v.Summary, v.StateAlt, v.AnswerAlt = summary, localizeFindSentence(lang, v.StateAlt), localizeFindSentence(lang, v.AnswerAlt)
	// Hand it back.
	return v
} // end of localizeCharts

// localizeMemory translates the memory section on a copy.
func localizeMemory(lang string, v memView) memView {
	// The message when there is no list.
	v.Message = localizeFindSentence(lang, v.Message)
	// The rows as a copy.
	rows := make([]memRow, len(v.Rows))
	// Go through them.
	for i, r := range v.Rows {
		// The size note, the place and the timer; the name stays.
		r.Size, r.Where, r.Timer = localizeFindSentence(lang, r.Size), localizeFindSentence(lang, r.Where), localizeFindSentence(lang, r.Timer)
		// Keep it.
		rows[i] = r
	} // end of the rows
	// Use the copy.
	v.Rows = rows
	// Hand it back.
	return v
} // end of localizeMemory
