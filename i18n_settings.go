package main

// localize translates what the Settings page builds in Go, just before the page is drawn; English stays as it is.
func (d *settingsPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The rows are a copy, so nothing shared changes.
	rows := make([]settingsRow, len(d.Rows))
	// Translate each.
	for i, r := range d.Rows {
		// The name, the help line, the value in use, where it comes from, what waits, the default and when it applies.
		r.Label, r.Help, r.Now = tp(d.Lang, r.Label), tp(d.Lang, r.Help), localizeFindSentence(d.Lang, r.Now)
		// The source and the waiting note.
		r.From, r.Pending = tp(d.Lang, r.From), localizeFindSentence(d.Lang, r.Pending)
		// The default and the moment it applies.
		r.Default, r.Applies = tp(d.Lang, r.Default), tp(d.Lang, r.Applies)
		// Keep it.
		rows[i] = r
	} // end of the rows
	// Use the copy.
	d.Rows = rows
	// The problems with what was typed, in a copy.
	problems := make([]string, len(d.Problems))
	// Translate each.
	for i, p := range d.Problems {
		// One problem.
		problems[i] = localizeFindSentence(d.Lang, p)
	} // end of the problems
	// Use the copy.
	d.Problems = problems
	// The note about the settings file and the note about the desktop icon.
	d.Note, d.IconNote = localizeFindSentence(d.Lang, d.Note), localizeFindSentence(d.Lang, d.IconNote)
} // end of localize
