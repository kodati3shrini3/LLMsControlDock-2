package main

import ( // import lists the packages this file uses.
	// strings joins the translated parts.
	"strings"
) // end of imports

// localize turns the texts the Re-test page builds in Go into the chosen language, just before the page is drawn; the English builders stay untouched.
func (d *retestPage) localize() {
	// The title as shown starts as the English name of the group.
	d.TitleView = d.Title
	// English needs nothing more.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The group name (for example the size class) and the sentences built in Go.
	d.TitleView, d.Counts, d.Detail = tp(d.Lang, d.Title), d.localCounts(), localizeFindSentence(d.Lang, d.Detail)
	// The rows are a copy, because the list may be shared with the running job.
	rows := make([]retestRow, len(d.Rows))
	// Go through them.
	for i, r := range d.Rows {
		// Only the words change: the model name stays.
		r.Last, r.CharsKnown, r.Will = tp(d.Lang, r.Last), tp(d.Lang, r.CharsKnown), tp(d.Lang, r.Will)
		// The note is a phrase or a failure text.
		r.Note = localizeFindSentence(d.Lang, r.Note)
		// Keep it.
		rows[i] = r
	} // end of the rows
	// Use the copy.
	d.Rows = rows
} // end of localize

// localize turns the texts the Modelfile page builds in Go into the chosen language, just before the page is drawn.
func (d *modelfilePage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The failure text; the Modelfile text itself is Ollama's and stays as it is.
	d.Detail = localizeFindSentence(d.Lang, d.Detail)
} // end of localize

// localize turns the list of running work on the Stop page into the chosen language, just before the page is drawn.
func (d *controlPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// A copy, because the list belongs to the tracker.
	work := make([]string, len(d.Work))
	// Go through the items.
	for i, w := range d.Work {
		// Translate the sentence; the model and group names inside it stay.
		work[i] = localizeFindSentence(d.Lang, w)
	} // end of the items
	// Use the copy.
	d.Work = work
} // end of localize

// localize turns the notice on the Comparison saved page into the chosen language, just before the page is drawn.
func (d *savedPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The short notice is a fixed phrase.
	d.NoticeShort = tp(d.Lang, d.NoticeShort)
} // end of localize

// localCounts writes the summary sentence in the chosen language: each part is translated on its own and the parts are joined as in English.
func (d *retestPage) localCounts() string {
	// No parts (an old-style page): translate the whole sentence as before.
	if len(d.CountParts) == 0 {
		// The whole sentence.
		return localizeFindSentence(d.Lang, d.Counts)
	} // end of the no-parts check
	// The translated parts.
	out := make([]string, len(d.CountParts))
	// Translate each.
	for i, part := range d.CountParts {
		// A part with its number.
		out[i] = localizeFindSentence(d.Lang, part)
	} // end of the part loop
	// Joined, with a full stop.
	return strings.Join(out, ", ") + "."
} // end of localCounts
