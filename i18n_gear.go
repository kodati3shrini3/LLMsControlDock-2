package main

import (
	// Fmt fills the numbers into the translated sentences.
	"fmt"
	// Regexp reads the numbers out of the English range and refusal texts.
	"regexp"
	// Strings cuts the texts apart where Ollama's own words begin.
	"strings"
)

// gearBoundRe reads a refusal such as "5 is too small. Allowed: 512 to 4096." into the number, the word and the allowed range.
var gearBoundRe = regexp.MustCompile(`^(\S+) is too (small|large)\. Allowed: (.+)\.$`)

// gearSpanRe reads a plain range such as "0 to 2".
var gearSpanRe = regexp.MustCompile(`^(\S+) to (\S+)$`)

// gearMinusRe reads the answer length range "-1, or 1 to 4096".
var gearMinusRe = regexp.MustCompile(`^-1, or (\S+) to (\S+)$`)

// gearSpecialRe splits a range from the special-values note in its last brackets.
var gearSpecialRe = regexp.MustCompile(`^(.+?) \((.+)\)$`)

// localizeGearRange translates the allowed-values text of one setting, such as "0 to 2" or "-1, or 1 to 4096 (-1 means no limit)".
func localizeGearRange(lang, s string) string {
	// English and empty text stay.
	if lang == defaultLang || s == "" {
		// Unchanged.
		return s
	} // end of the quick exit
	// A whole sentence with its own pattern, such as the stop word rule.
	if got := localizeFindSentence(lang, s); got != s {
		// Translated.
		return got
	} // end of the sentence check
	// The special-values note in brackets, when it is one we know.
	if m := gearSpecialRe.FindStringSubmatch(s); m != nil && hasPhrase(lang, m[2]) {
		// The range in front, then the note in the chosen language.
		return localizeGearRange(lang, m[1]) + " (" + tp(lang, m[2]) + ")"
	} // end of the special check
	// The answer length range.
	if m := gearMinusRe.FindStringSubmatch(s); m != nil {
		// Fill the two numbers into the translated form.
		return fmt.Sprintf(tp(lang, "-1, or %v to %v"), m[1], m[2])
	} // end of the minus check
	// A plain span of two numbers.
	if m := gearSpanRe.FindStringSubmatch(s); m != nil {
		// Fill the two numbers into the translated form.
		return fmt.Sprintf(tp(lang, "%v to %v"), m[1], m[2])
	} // end of the span check
	// Anything else stays.
	return s
} // end of localizeGearRange

// localizeGearText translates one note, refusal or failure text of the Gear page.
func localizeGearText(lang, s string) string {
	// English and empty text stay.
	if lang == defaultLang || s == "" {
		// Unchanged.
		return s
	} // end of the quick exit
	// A refusal that names a number and its allowed range.
	if m := gearBoundRe.FindStringSubmatch(s); m != nil {
		// The word "small" or "large" picks the sentence.
		key := "%v is too " + m[2] + ". Allowed: %v."
		// The range inside is translated too.
		return fmt.Sprintf(tp(lang, key), m[1], localizeGearRange(lang, m[3]))
	} // end of the bound check
	// Ollama's own words come after this marker and stay as Ollama wrote them.
	const said = " Ollama said: "
	// Is there such a marker?
	if i := strings.Index(s, said); i >= 0 {
		// Our part first, then the marker words, then Ollama's text unchanged.
		return localizeFindSentence(lang, s[:i]) + " " + tp(lang, "Ollama said:") + " " + s[i+len(said):]
	} // end of the marker check
	// Everything else is a phrase or a sentence with values.
	return localizeFindSentence(lang, s)
} // end of localizeGearText

// localizeGearRow translates the texts of one setting row.
func localizeGearRow(lang string, r settingRow) settingRow {
	// The name, the default and the words for what is saved.
	r.Heading, r.Default, r.Saved = tp(lang, r.Heading), tp(lang, r.Default), localizeFindSentence(lang, r.Saved)
	// The allowed values, the refusal and the note.
	r.Range, r.Problem, r.Warn = localizeGearRange(lang, r.Range), localizeGearText(lang, r.Problem), localizeGearText(lang, r.Warn)
	// The help bubble of the name.
	r.Tip = localizeTip(lang, r.Tip)
	// Hand it back.
	return r
} // end of localizeGearRow

// localize turns the texts the Gear pages build in Go into the chosen language, just before the page is drawn; the English builders stay untouched.
func (d *gearPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The rows are a copy, because the builders may share them.
	rows := make([]settingRow, len(d.Rows))
	// Go through them.
	for i, r := range d.Rows {
		// Translate one.
		rows[i] = localizeGearRow(d.Lang, r)
	} // end of the rows
	// Use the copy.
	d.Rows = rows
	// The changed rows are a copy as well.
	changed := make([]settingRow, len(d.Changed))
	// Go through them.
	for i, r := range d.Changed {
		// Translate one.
		changed[i] = localizeGearRow(d.Lang, r)
	} // end of the changed rows
	// Use the copy.
	d.Changed = changed
	// The help bubbles are shared by every request, so translate a copy.
	tips := make(map[string]tipView, len(d.Tips))
	// Go through them.
	for k, t := range d.Tips {
		// Translate one.
		tips[k] = localizeTip(d.Lang, t)
	} // end of the tips
	// Use the copy.
	d.Tips = tips
	// The general note and the detail of a failure.
	d.Problem, d.Detail = localizeGearText(d.Lang, d.Problem), localizeGearText(d.Lang, d.Detail)
} // end of localize
