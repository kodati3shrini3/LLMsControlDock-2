package main

import (
	// Regexp reads the "(slower)" and "(faster)" ending of a change text.
	"regexp"
	// Strings splits the machine cells into their pieces.
	"strings"
)

// changeWordRe finds the value and the word of a change text such as "-18.0% (slower)".
var changeWordRe = regexp.MustCompile(`^(.+) \((slower|faster)\)$`)

// localizeMachineCell translates one table cell of the performance page: a whole sentence, or a list of pieces such as "NVIDIA Test GPU, 50% busy, memory 1 GiB".
func localizeMachineCell(lang, s string) string {
	// English needs nothing.
	if lang == defaultLang || s == "" {
		// Hand it back.
		return s
	} // end of the English check
	// A change such as "-18.0% (slower)" keeps its number and gets the word in the chosen language.
	if m := changeWordRe.FindStringSubmatch(s); m != nil {
		// Put the value and the translated word together.
		return m[1] + " (" + tp(lang, m[2]) + ")"
	} // end of the change check
	// Try the whole text first.
	if got := localizeFindSentence(lang, s); got != s {
		// It was a known sentence.
		return got
	} // end of the whole-text check
	// Otherwise translate piece by piece.
	parts := strings.Split(s, ", ")
	// Go through the pieces.
	for i, part := range parts {
		// A piece that is not known stays as it is.
		parts[i] = localizeFindSentence(lang, part)
	} // end of the pieces
	// Put the cell together again.
	return strings.Join(parts, ", ")
} // end of localizeMachineCell

// localize turns the texts the Performance pages build in Go into the chosen language; the English builders stay untouched.
func (d *perfPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The plain texts.
	d.Duration, d.BusyReason = tp(d.Lang, d.Duration), localizeFindSentence(d.Lang, d.BusyReason)
	// The copy plan, the save note and the detail of an error.
	d.CopyPlan, d.SaveNote, d.Detail = localizeFindSentence(d.Lang, d.CopyPlan), localizeFindSentence(d.Lang, d.SaveNote), localizeFindSentence(d.Lang, d.Detail)
	// The groups are copied, because the rows and the tips are shared.
	groups := make([]perfGroup, len(d.Groups))
	// Go through them.
	for i, g := range d.Groups {
		// The heading, the note and the help bubble.
		g.Title, g.Note, g.Tip = tp(d.Lang, g.Title), localizeFindSentence(d.Lang, g.Note), localizeTip(d.Lang, g.Tip)
		// The column headings.
		cols := make([]string, len(g.Cols))
		// Go through them.
		for j, c := range g.Cols {
			// A heading is a phrase.
			cols[j] = tp(d.Lang, c)
		} // end of the columns
		// Use the copy.
		g.Cols = cols
		// The rows.
		rows := make([]perfRow, len(g.Rows))
		// Go through them.
		for j, r := range g.Rows {
			// The label and the help bubble.
			r.Label, r.Tip = tp(d.Lang, r.Label), localizeTip(d.Lang, r.Tip)
			// The cells.
			cells := make([]string, len(r.Cells))
			// Go through them.
			for k, c := range r.Cells {
				// A cell is a sentence, a list of pieces or a plain value.
				cells[k] = localizeMachineCell(d.Lang, c)
			} // end of the cells
			// Use the copy.
			r.Cells = cells
			// Keep the row.
			rows[j] = r
		} // end of the rows
		// Use the copy.
		g.Rows = rows
		// Keep the group.
		groups[i] = g
	} // end of the groups
	// Use the copy.
	d.Groups = groups
	// The history table: headings are phrases, cells are numbers or the busy word.
	cols := make([]string, len(d.HistoryCols))
	// Go through the headings.
	for i, c := range d.HistoryCols {
		// Translate each.
		cols[i] = tp(d.Lang, c)
	} // end of the headings
	// Use the copy.
	d.HistoryCols = cols
	// The history rows.
	rows := make([][]string, len(d.HistoryRows))
	// Go through them.
	for i, row := range d.HistoryRows {
		// Translate each cell.
		cells := make([]string, len(row))
		// Go through the cells.
		for j, c := range row {
			// Numbers stay, the busy word is translated.
			cells[j] = tp(d.Lang, c)
		} // end of the cells
		// Keep the row.
		rows[i] = cells
	} // end of the rows
	// Use the copy.
	d.HistoryRows = rows
	// The "what you lose" table.
	sums := make([]perfSummary, len(d.Summaries))
	// Go through them.
	for i, sm := range d.Summaries {
		// Only the speed has words.
		sm.Speed = localizeFindSentence(d.Lang, sm.Speed)
		// Keep it.
		sums[i] = sm
	} // end of the summaries
	// Use the copy.
	d.Summaries = sums
} // end of localize
