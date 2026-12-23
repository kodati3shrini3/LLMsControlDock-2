// Package main tells Go that this file belongs to the same program as gear.go and modelops.go.
package main

import ( // import lists the packages this file uses.
	// context carries the request's deadline and cancellation into the calls to Ollama.
	"context"
	// net/url holds the parsed Ollama address.
	"net/url"
) // end of the import list

// This file is the BACKEND side of the model settings pages: reading one model's saved parameters, and saving changed ones with a check afterwards. It returns plain facts; the sentences the person reads are chosen in gear.go (the UI side), so the pages can change without touching this logic, and the reverse.

// gearLook is what Ollama says about one model's settings right now.
type gearLook struct {
	// Outcome is outcomeOK, outcomeReadFailed, outcomeNotInstalled, outcomeLoaded or outcomeRefused.
	Outcome modelOutcome
	// Detail is the plain reason when Ollama could not be read.
	Detail string
	// Status is Ollama's status code when it refused the details request (outcomeRefused).
	Status int
	// Facts are the saved parameters, filled when Outcome is outcomeOK.
	Facts gearFacts
} // end of gearLook

// lookAtGear runs the checks the three settings steps share: the model must be installed, must not be loaded, and its details must be readable; it changes nothing.
func lookAtGear(ctx context.Context, base *url.URL, name string) gearLook {
	// Read the installed models now, not what a page showed earlier.
	installed, err := fetchInstalled(ctx, base, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Report the plain reason.
		return gearLook{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the installed read check
	// The model must exist.
	if _, found := findInstalled(installed, name); !found {
		// Report it.
		return gearLook{Outcome: outcomeNotInstalled}
	} // end of the installed check
	// Read the loaded models.
	loaded, err := fetchLoaded(ctx, base, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Report the plain reason.
		return gearLook{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the loaded read check
	// A loaded model keeps the size it was loaded with, so its settings are not changed here.
	if _, ok := findLoaded(loaded, name); ok {
		// Report it.
		return gearLook{Outcome: outcomeLoaded}
	} // end of the loaded check
	// Read the model's details.
	info, status, err := fetchShow(ctx, base, name, gearTimeout)
	// Ollama could not be read.
	if err != nil {
		// Report the plain reason.
		return gearLook{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the show read check
	// Ollama does not know the model.
	if status == 404 {
		// Report it.
		return gearLook{Outcome: outcomeNotInstalled}
	} // end of the unknown check
	// Any other refusal.
	if status != httpOK {
		// Report it with the code.
		return gearLook{Outcome: outcomeRefused, Status: status}
	} // end of the status check
	// The saved parameters.
	lines := parseParams(info.Parameters)
	// The model maximum (0 when unknown).
	max, _ := modelMaxContext(info.ModelInfo)
	// The parameters the settings pages do not edit are listed as they are.
	var others []string
	// Go through the lines.
	for _, l := range lines {
		// One of ours?
		if _, ok := specByKey(l.Name); !ok {
			// Keep it for the note.
			others = append(others, l.Name+" "+l.Value)
		} // end of the check
	} // end of the loop
	// Hand everything back.
	return gearLook{Outcome: outcomeOK, Facts: gearFacts{Model: name, Others: others, Saved: savedMap(lines), Lines: lines, Max: max, Thinking: readThinking(info.Thinking, info.Capabilities)}}
} // end of lookAtGear

// gearSaveRun is the answer to "were the settings saved?".
type gearSaveRun struct {
	// Outcome is outcomeOK, outcomeReadFailed, outcomeRefused, outcomeCheckFailed or outcomeMismatch.
	Outcome modelOutcome
	// Detail is the plain reason when Ollama could not be reached.
	Detail string
	// Status is Ollama's status code when it refused the change (outcomeRefused).
	Status int
	// Text is Ollama's own message when it gave one.
	Text string
} // end of gearSaveRun

// runGearSave saves only the changed settings and then asks Ollama what is saved now; the caller has already checked the values and holds the save lock.
func runGearSave(ctx context.Context, base *url.URL, f gearFacts, changes []change) gearSaveRun {
	// Save only what changes.
	status, text, err := createWithParams(ctx, base, f.Model, paramsFor(changes), gearTimeout)
	// No answer at all.
	if err != nil {
		// Report the plain reason.
		return gearSaveRun{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the send check
	// Ollama refused.
	if status != httpOK {
		// Report the code and Ollama's own words.
		return gearSaveRun{Outcome: outcomeRefused, Status: status, Text: text}
	} // end of the refusal check
	// Do not trust the success alone: ask Ollama what is saved now.
	after, status, err := fetchShow(ctx, base, f.Model, gearTimeout)
	// The check could not be done.
	if err != nil || status != httpOK {
		// Report it.
		return gearSaveRun{Outcome: outcomeCheckFailed}
	} // end of the check read
	// Read the saved values again.
	afterSaved := savedMap(parseParams(after.Parameters))
	// The names that changed.
	changed := map[string]bool{}
	// Becomes false when a changed setting is not what was asked.
	allSet := true
	// Check each change.
	for _, c := range changes {
		// Remember the name.
		changed[c.Spec.Key] = true
		// What Ollama reports now.
		v, present, readable := readSaved(c.Spec, afterSaved[c.Spec.Key])
		// It must be the new value.
		if !present || !readable || !v.equal(c.New, c.Spec) {
			// Not as asked.
			allSet = false
		} // end of the value check
	} // end of the change loop
	// Every other saved parameter must be exactly as before.
	if !allSet || !sameSaved(f.Saved, afterSaved, changed) {
		// Say honestly that the result is not what was asked.
		return gearSaveRun{Outcome: outcomeMismatch}
	} // end of the verify check
	// Everything checked out.
	return gearSaveRun{Outcome: outcomeOK}
} // end of runGearSave
