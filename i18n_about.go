package main

import (
	// Strings and joins are needed to split and rebuild the graphics-card lines.
	"strings"
)

// localizeGPULine translates one graphics-card line built by describeGPU: the name stays, the labels around the values are translated.
func localizeGPULine(lang, s string) string {
	// English stays as it is.
	if lang == defaultLang || s == "" {
		// Hand it back.
		return s
	} // end of the English check
	// The line is the name and its facts, joined with a comma and a space.
	parts := strings.Split(s, ", ")
	// Go through the pieces.
	for i, part := range parts {
		// A label with a value after it, such as "driver 580.1".
		for _, label := range []string{"compute capability ", "driver "} {
			// Does the piece start with this label?
			if v, ok := strings.CutPrefix(part, label); ok {
				// Translate the label and keep the value.
				parts[i] = tp(lang, strings.TrimSpace(label)) + " " + v
			} // end of the label check
		} // end of the labels
		// A fixed piece such as "graphics memory not reported" is translated whole; any other piece comes back unchanged.
		if parts[i] == part {
			// Look it up.
			parts[i] = tp(lang, part)
		} // end of the fixed piece
	} // end of the pieces
	// Put the line together again.
	return strings.Join(parts, ", ")
} // end of localizeGPULine

// localize turns the texts the About page builds in Go into the chosen language; the English builders stay untouched.
func (d *aboutPage) localize() {
	// English needs nothing.
	if d.Lang == defaultLang {
		// Done.
		return
	} // end of the English check
	// The dedication and the company's AI line are whole sentences.
	d.Dedication, d.CompanyAILine = tp(d.Lang, d.Dedication), tp(d.Lang, d.CompanyAILine)
	// The revision date has an English month name.
	d.RevisionDate = localizeWhen(d.Lang, d.RevisionDate)
	// The services are shared, so a copy is translated; the names stay English, the descriptions are translated when they are prose.
	services := make([]companyService, len(d.Services))
	// Go through them.
	for i, sv := range d.Services {
		// Only the detail line changes.
		sv.Detail = tp(d.Lang, sv.Detail)
		// Keep it.
		services[i] = sv
	} // end of the services
	// Use the copy.
	d.Services = services
	// The places on this computer: the name and the state change, the path stays.
	places := make([]placeRow, len(d.Places))
	// Go through them.
	for i, p := range d.Places {
		// Translate the two texts.
		p.What, p.State = tp(d.Lang, p.What), localizeFindSentence(d.Lang, p.State)
		// Keep it.
		places[i] = p
	} // end of the places
	// Use the copy.
	d.Places = places
	// The places on each system: only the name and an unknown place change.
	systems := make([]systemPlaces, len(d.Systems))
	// Go through them.
	for i, sp := range d.Systems {
		// Translate the name and the three words that can stand in for a path.
		sp.What, sp.Linux, sp.Windows, sp.Mac = tp(d.Lang, sp.What), tp(d.Lang, sp.Linux), tp(d.Lang, sp.Windows), tp(d.Lang, sp.Mac)
		// Keep it.
		systems[i] = sp
	} // end of the systems
	// Use the copy.
	d.Systems = systems
	// The estimate, when there is one.
	if d.Estimate != nil {
		// Work on a copy, so the saved view is never changed.
		e := *d.Estimate
		// The kind of figure, the share, the free disk sentence and the data text.
		e.RAMKind, e.RAMShare = tp(d.Lang, e.RAMKind), localizeFindSentence(d.Lang, e.RAMShare)
		// The disk text and the data text.
		e.Disk, e.Data = localizeFindSentence(d.Lang, e.Disk), tp(d.Lang, e.Data)
		// The graphics cards.
		gpus := make([]string, len(e.GPUs))
		// Go through them.
		for i, g := range e.GPUs {
			// Translate the labels in the line.
			gpus[i] = localizeGPULine(d.Lang, g)
		} // end of the cards
		// Use the copies.
		e.GPUs = gpus
		// Point at the copy.
		d.Estimate = &e
	} // end of the estimate check
} // end of localize
