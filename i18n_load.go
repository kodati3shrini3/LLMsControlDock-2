package main

import (
	// Strings cuts the note apart where the system's own reason begins.
	"strings"
)

// localizeKeepChoices translates the "stay loaded for" list on a copy, because the list itself is shared by every request.
func localizeKeepChoices(lang string, in []keepChoice) []keepChoice {
	// The copy.
	out := make([]keepChoice, len(in))
	// Go through the choices.
	for i, c := range in {
		// The value sent to Ollama stays; only the words change.
		out[i] = keepChoice{Value: c.Value, Label: localizeFindSentence(lang, c.Label)}
	} // end of the choices
	// Hand back the copy.
	return out
} // end of localizeKeepChoices

// localize turns the texts the Load page builds in Go into the chosen language, just before the page is drawn; the English builders stay untouched.
func (d *loadPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The default time, the note about the memory, the time left and the detail of a failure.
	d.DefaultText, d.MemNote = tp(d.Lang, d.DefaultText), localizeFindSentence(d.Lang, d.MemNote)
	// The time left and the failure text.
	d.Remaining, d.Detail = localizeFindSentence(d.Lang, d.Remaining), localizeFindSentence(d.Lang, d.Detail)
	// The choices and the help bubble.
	d.KeepOptions, d.KeepTip = localizeKeepChoices(d.Lang, d.KeepOptions), localizeTip(d.Lang, d.KeepTip)
	// The notice of an early unload, when the page has one.
	d.Notice = localizeNotice(d.Lang, d.Notice)
} // end of localize

// localize turns the texts the Unload page builds in Go into the chosen language, just before the page is drawn.
func (d *unloadPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The time left and the failure text.
	d.Remaining, d.Detail = localizeFindSentence(d.Lang, d.Remaining), localizeFindSentence(d.Lang, d.Detail)
} // end of localize

// deleteNotePrefix is the start of the note shown when the deleted model could not be remembered; the system's own reason follows it.
const deleteNotePrefix = "The model is deleted, but this monitor could not remember it, so there will be no Restore row."

// localize turns the texts the Delete, Restore and History pages build in Go into the chosen language, just before the page is drawn.
func (d *deletePage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The time left, the failure text, the snapshot texts and the library note.
	d.Remaining, d.Detail = localizeFindSentence(d.Lang, d.Remaining), localizeFindSentence(d.Lang, d.Detail)
	// The notes about the snapshot and the library.
	d.SnapText, d.SnapErr, d.LibText = localizeFindSentence(d.Lang, d.SnapText), localizeFindSentence(d.Lang, d.SnapErr), localizeFindSentence(d.Lang, d.LibText)
	// The note after a delete: our sentence first, then the reason as the system wrote it.
	if rest, ok := strings.CutPrefix(d.Note, deleteNotePrefix); ok {
		// Translate our part and keep the reason, translated when it is a known one.
		d.Note = tp(d.Lang, deleteNotePrefix) + " " + localizeFindSentence(d.Lang, strings.TrimPrefix(rest, " "))
	} // end of the note
	// The date of the deletion.
	d.When = localizeWhen(d.Lang, d.When)
	// The history entries are a copy, because the list may be shared.
	snaps := make([]snapView, len(d.Snaps))
	// Go through them.
	for i, s := range d.Snaps {
		// Only the date changes; the parameters are Ollama's own names and values.
		s.When = localizeWhen(d.Lang, s.When)
		// Keep it.
		snaps[i] = s
	} // end of the entries
	// Use the copy.
	d.Snaps = snaps
} // end of localize
