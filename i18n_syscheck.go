package main

import (
	// Strings is needed to take apart the uninstall item names.
	"strings"
)

// uninstallLabels are the folder names an uninstall item can carry, in the English wording the builder uses.
var uninstallLabels = []string{"Settings", "Results, saved copies and deleted models", "Check history and log"}

// localizeItemName translates an uninstall item name; folders that share one place are joined by the builder as "A and b", so those are taken apart first.
func localizeItemName(lang, what string) string {
	// A plain name is translated as it is.
	if hasPhrase(lang, what) {
		// Look it up.
		return tp(lang, what)
	} // end of the plain name
	// The joining word in the chosen language.
	and := map[string]string{"de": " und ", "fr": " et "}[lang]
	// Without a joining word the name stays as it is.
	if and == "" {
		// Hand it back.
		return what
	} // end of the joiner check
	// Walk the known names from the front of the text.
	rest, out := what, []string{}
	// Keep going while something is left.
	for rest != "" {
		// Did one of the known names start the rest?
		found := false
		// Try each name, in its capitalised and its lower-case-first form.
		for _, l := range uninstallLabels {
			// The lower-case-first form is what the builder writes after the first name.
			low := strings.ToLower(l[:1]) + l[1:]
			// Check both forms.
			for _, form := range []string{l, low} {
				// Does the rest start with this form, followed by the end or the joining word?
				if after, ok := strings.CutPrefix(rest, form); ok && (after == "" || strings.HasPrefix(after, " and ")) {
					// Translate the name; later names start in lower case.
					t := tp(lang, l)
					// Lower-case the first letter of a later name (French only: German nouns keep their capital).
					if len(out) > 0 && lang == "fr" {
						// Keep it lower case, as the English builder does.
						t = strings.ToLower(t[:1]) + t[1:]
					} // end of the later name
					// Keep the translated name.
					out = append(out, t)
					// Drop the name and the joining word from the rest.
					rest, found = strings.TrimPrefix(after, " and "), true
				} // end of the prefix check
				// Stop trying forms once one fitted.
				if found {
					// Leave the form loop.
					break
				} // end of the found check
			} // end of the forms
			// Stop trying names once one fitted.
			if found {
				// Leave the name loop.
				break
			} // end of the found check
		} // end of the names
		// Nothing fitted: give the text back unchanged.
		if !found {
			// Hand it back.
			return what
		} // end of the not-found case
	} // end of the loop
	// Join the translated names.
	return strings.Join(out, and)
} // end of localizeItemName

// localize turns the texts the System check and Uninstall pages build in Go into the chosen language; the English builders stay untouched.
func (d *sysPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The reason Ollama was not reached and the source of the verdicts.
	d.Reason, d.Source = localizeFindSentence(d.Lang, d.Reason), tp(d.Lang, d.Source)
	// The rows of "This computer": labels are phrases, lines are sentences, card lines or plain values.
	rows := make([]sysRow, len(d.Rows))
	// Go through them.
	for i, r := range d.Rows {
		// The label and the note.
		r.Label, r.Note = tp(d.Lang, r.Label), tp(d.Lang, r.Note)
		// The lines are copied before they are changed.
		lines := make([]string, len(r.Lines))
		// Go through the lines.
		for j, l := range r.Lines {
			// A sentence with numbers, a fixed word, or a graphics-card line; a plain value such as the processor name stays as it is.
			lines[j] = localizeGPULine(d.Lang, localizeFindSentence(d.Lang, l))
		} // end of the lines
		// Keep them.
		r.Lines = lines
		// Keep the row.
		rows[i] = r
	} // end of the rows
	// Use the copy.
	d.Rows = rows
	// The findings.
	findings := make([]finding, len(d.Findings))
	// Go through them.
	for i, f := range d.Findings {
		// Only the text changes.
		f.Text = localizeFindSentence(d.Lang, f.Text)
		// Keep it.
		findings[i] = f
	} // end of the findings
	// Use the copy.
	d.Findings = findings
	// The environment block.
	e := d.Env
	// The three verdicts.
	e.OllamaVerdict.Text, e.GoVerdict.Text, e.SystemVerdict.Text = localizeFindSentence(d.Lang, e.OllamaVerdict.Text), localizeFindSentence(d.Lang, e.GoVerdict.Text), localizeFindSentence(d.Lang, e.SystemVerdict.Text)
	// The word for "not found".
	e.Found = tp(d.Lang, e.Found)
	// The tested versions and systems are copied before they are changed.
	e.Tested, e.Systems = localizeEnvLines(d.Lang, e.Tested), localizeEnvLines(d.Lang, e.Systems)
	// Use the copy.
	d.Env = e
	// The problems and their fix steps.
	problems := make([]problem, len(d.Problems))
	// Go through them.
	for i, p := range d.Problems {
		// The texts.
		p.Title, p.Why, p.NoFix = tp(d.Lang, p.Title), localizeFindSentence(d.Lang, p.Why), tp(d.Lang, p.NoFix)
		// The steps keep their commands.
		steps := make([]fixStep, len(p.Steps))
		// Go through the steps.
		for j, st := range p.Steps {
			// Only the words change.
			st.Text = tp(d.Lang, st.Text)
			// Keep it.
			steps[j] = st
		} // end of the steps
		// Use the copy.
		p.Steps = steps
		// The official pages keep their addresses.
		links := make([]fixLink, len(p.Links))
		// Go through the links.
		for j, l := range p.Links {
			// Only the words change.
			l.Text = tp(d.Lang, l.Text)
			// Keep it.
			links[j] = l
		} // end of the links
		// Use the copy.
		p.Links = links
		// Keep the problem.
		problems[i] = p
	} // end of the problems
	// Use the copy.
	d.Problems = problems
	// The uninstall items keep their places.
	items := make([]uninstallItem, len(d.Items))
	// Go through them.
	for i, it := range d.Items {
		// The name and the result change.
		it.What, it.Result = localizeItemName(d.Lang, it.What), localizeFindSentence(d.Lang, it.Result)
		// Keep it.
		items[i] = it
	} // end of the items
	// Use the copy.
	d.Items = items
} // end of localize

// localizeEnvLines translates the text of each line and leaves the label alone, since a label is a version number or a product name.
func localizeEnvLines(lang string, in []envLine) []envLine {
	// A copy, so the shared table is never changed.
	out := make([]envLine, len(in))
	// Go through the lines.
	for i, l := range in {
		// The text is a phrase or a sentence.
		l.Text = localizeFindSentence(lang, l.Text)
		// Keep it.
		out[i] = l
	} // end of the lines
	// Hand back the copy.
	return out
} // end of localizeEnvLines
