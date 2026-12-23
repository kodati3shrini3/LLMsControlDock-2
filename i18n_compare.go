package main

import (
	// Regexp recognises the rank cell "#2, 1.5× slower".
	"regexp"
	// Strings splits and joins the reasons.
	"strings"
)

// colonFor is the colon with the space the language puts around it: French has a non-breaking space before it.
func colonFor(lang string) string {
	// French.
	if lang == "fr" {
		// A non-breaking space, then the colon and a space.
		return "\u00a0: "
	} // end of the French case
	// German and English.
	return ": "
} // end of colonFor

// splitReasons cuts a list of reasons at "; " but not inside brackets, because a reason may hold "; " itself.
func splitReasons(s string) []string {
	// The pieces.
	var out []string
	// The depth of the brackets and the start of the piece.
	depth, start := 0, 0
	// Walk the text.
	for i := 0; i < len(s); i++ {
		// Count the brackets.
		switch s[i] {
		case '(':
			// One deeper.
			depth++
		case ')':
			// One less.
			depth--
		case ';':
			// A cut only outside brackets and before a space.
			if depth == 0 && i+1 < len(s) && s[i+1] == ' ' {
				// Keep the piece.
				out = append(out, s[start:i])
				// The next piece starts after the space.
				start = i + 2
			} // end of the cut check
		} // end of the character switch
	} // end of the walk
	// The last piece.
	return append(out, s[start:])
} // end of splitReasons

// localizeReasons translates a list of reasons joined by "; ".
func localizeReasons(lang, s string) string {
	// Each reason by itself.
	parts := splitReasons(s)
	// Translate them.
	for i, p := range parts {
		// A phrase or a pattern.
		parts[i] = localizeFindSentence(lang, p)
	} // end of the parts
	// Join them again.
	return strings.Join(parts, "; ")
} // end of localizeReasons

// rankRe recognises the bare rank "#3".
var rankRe = regexp.MustCompile(`^#(\d+)$`)

// localizeCmpCell translates one cell of a comparison table.
func localizeCmpCell(lang, s string) string {
	// The fairness cell with a tick or a warning in front.
	for _, p := range []string{"⚠ No: ", "No: "} {
		// The words after the mark.
		if rest, ok := strings.CutPrefix(s, p); ok {
			// The mark, the word, the colon and the reasons.
			return strings.TrimSuffix(p, "No: ") + tp(lang, "No") + colonFor(lang) + localizeReasons(lang, rest)
		} // end of the prefix check
	} // end of the fairness prefixes
	// The busy cell with its reason.
	if rest, ok := strings.CutPrefix(s, "yes: "); ok {
		// The word, the colon and the reason.
		return tp(lang, "yes") + colonFor(lang) + localizeFindSentence(lang, rest)
	} // end of the busy check
	// A size label with the estimate note after it, such as "not reported (class estimated from memory use)".
	if size, ok := strings.CutSuffix(s, " (class estimated from memory use)"); ok {
		// The size label and the note are translated separately.
		return localizeFindSentence(lang, size) + " (" + tp(lang, "class estimated from memory use") + ")"
	} // end of the estimate check
	// A bare rank.
	if m := rankRe.FindStringSubmatch(s); m != nil && lang == "fr" {
		// French writes "n° 3".
		return "n°\u00a0" + m[1]
	} // end of the rank check
	// Everything else is a phrase or a pattern.
	return localizeFindSentence(lang, s)
} // end of localizeCmpCell

// localizeFinding translates a finding: a sentence, or "Group title: sentence".
func localizeFinding(lang, s string) string {
	// A phrase or a pattern.
	if out := localizeFindSentence(lang, s); out != s {
		// Done.
		return out
	} // end of the direct check
	// The title, then the sentence.
	if title, rest, ok := strings.Cut(s, ": "); ok {
		// Translate both parts.
		return tp(lang, title) + colonFor(lang) + localizeFindSentence(lang, rest)
	} // end of the cut check
	// Unknown text stays.
	return s
} // end of localizeFinding

// longMonths holds the month names in full, English first, then German and French.
var longMonths = map[string][]string{
	// English, as the reference date is written.
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	// German.
	"de": {"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
	// French.
	"fr": {"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
}

// longDateRe recognises "27 October 2026".
var longDateRe = regexp.MustCompile(`^(\d{1,2}) ([A-Z][a-z]+) (\d{4})$`)

// localizeLongDate writes "27 October 2026" in the language ("27. Oktober 2026" in German); another shape stays.
func localizeLongDate(lang, s string) string {
	// The parts.
	m := longDateRe.FindStringSubmatch(s)
	// Another shape stays.
	if m == nil || longMonths[lang] == nil {
		// Unchanged.
		return s
	} // end of the shape check
	// Find the month.
	for i, en := range longMonths["en"] {
		// A match.
		if en == m[2] {
			// German writes the day with a dot.
			day := m[1]
			// Add it.
			if lang == "de" {
				// "27." for the twenty-seventh.
				day += "."
			} // end of the German dot
			// The date in the language.
			return day + " " + longMonths[lang][i] + " " + m[3]
		} // end of the month match
	} // end of the months
	// Unknown month: unchanged.
	return s
} // end of localizeLongDate

// localize turns the texts the Compare page builds in Go into the chosen language, just before the page is drawn; the English builders and the downloads stay untouched.
func (d *comparePage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The date the references were read.
	d.RefsChecked = localizeLongDate(d.Lang, d.RefsChecked)
	// The sentences at the top and the notes.
	d.NoticeShort, d.NoticeTitle, d.SaveNote = tp(d.Lang, d.NoticeShort), tp(d.Lang, d.NoticeTitle), localizeFindSentence(d.Lang, d.SaveNote)
	// The findings, as a copy.
	finds := make([]string, len(d.Findings))
	// Go through them.
	for i, f := range d.Findings {
		// One finding.
		finds[i] = localizeFinding(d.Lang, f)
	} // end of the findings
	// Use the copy.
	d.Findings = finds
	// The notes, as a copy.
	notes := make([]string, len(d.Notes))
	// Go through them.
	for i, n := range d.Notes {
		// One note.
		notes[i] = localizeFindSentence(d.Lang, n)
	} // end of the notes
	// Use the copy.
	d.Notes = notes
	// The full notice is shared by every request, so it is copied.
	full := make([]string, len(d.NoticeFull))
	// Go through the paragraphs.
	for i, p := range d.NoticeFull {
		// One paragraph.
		full[i] = localizeFindSentence(d.Lang, p)
	} // end of the paragraphs
	// Use the copy.
	d.NoticeFull = full
	// The method rows, as a copy.
	how := make([]howRow, len(d.How))
	// Go through them.
	for i, h := range d.How {
		// The question and its answer.
		how[i] = howRow{Question: tp(d.Lang, h.Question), Answer: localizeFindSentence(d.Lang, h.Answer)}
	} // end of the rows
	// Use the copy.
	d.How = how
	// The references are shared, so they are copied; only the "used for" text changes, because authors and titles are the sources' own words.
	refs := make([]reference, len(d.Refs))
	// Go through them.
	for i, r := range d.Refs {
		// Translate the use.
		r.Used = tp(d.Lang, r.Used)
		// Keep it.
		refs[i] = r
	} // end of the references
	// Use the copy.
	d.Refs = refs
	// The groups, as a copy.
	groups := make([]cmpGroupView, len(d.Groups))
	// Go through them.
	for i, g := range d.Groups {
		// The title as shown; the Title stays English for the Re-test form.
		g.TitleView = tp(d.Lang, g.Title)
		// The reason and the headline.
		g.Why, g.Headline = tp(d.Lang, g.Why), localizeFindSentence(d.Lang, g.Headline)
		// The notes of the group.
		gn := make([]string, len(g.Notes))
		// Go through them.
		for j, n := range g.Notes {
			// One note.
			gn[j] = localizeFindSentence(d.Lang, n)
		} // end of the notes
		// Use the copy.
		g.Notes = gn
		// The headings with their help bubbles.
		cols := make([]tipView, len(g.Cols))
		// Go through them.
		for j, c := range g.Cols {
			// One heading.
			cols[j] = localizeTip(d.Lang, c)
		} // end of the headings
		// Use the copy.
		g.Cols = cols
		// The rows.
		rows := make([]cmpRow, len(g.Rows))
		// Go through them.
		for j, r := range g.Rows {
			// The cells of one row: the first is the model name and stays.
			cells := make([]string, len(r.Cells))
			// Go through them.
			for k, c := range r.Cells {
				// The name stays; the rest is translated.
				if k == 0 {
					// Keep it.
					cells[k] = c
					// Next cell.
					continue
				} // end of the name check
				// One cell.
				cells[k] = localizeCmpCell(d.Lang, c)
			} // end of the cells
			// The row with its marks.
			rows[j] = cmpRow{Cells: cells, Busy: r.Busy, Model: r.Model, State: r.State, StateLine: r.State.line(d.Lang)}
		} // end of the rows
		// Use the copy.
		g.Rows = rows
		// Keep it.
		groups[i] = g
	} // end of the groups
	// Use the copy.
	d.Groups = groups
} // end of localize
