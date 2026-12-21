// Package main tells Go that this file belongs to the same program as load.go and unload.go.
package main

import ( // import lists the packages this file uses.
	// context carries the request's deadline and cancellation into the calls to Ollama.
	"context"
	// net/url holds the parsed Ollama address.
	"net/url"
) // end of the import list

// This file is the BACKEND side of loading and unloading a model. It decides what happened and returns it as plain data; it never writes a web page, reads a cookie or chooses words for the person. The handlers in load.go and unload.go (the UI side) turn these results into pages, so the pages can change without touching this logic, and the reverse.

// modelOutcome names what happened in a model operation, without any wording meant for a page.
type modelOutcome int

// The possible outcomes; every operation below returns one of them.
const (
	// outcomeOK means the operation did what was asked, or the check found nothing in the way.
	outcomeOK modelOutcome = iota
	// outcomeReadFailed means Ollama could not be read or refused the request; the detail holds the plain reason.
	outcomeReadFailed
	// outcomeNotInstalled means the model is not in the installed list.
	outcomeNotInstalled
	// outcomeAlreadyLoaded means a load was asked for a model that is loaded already.
	outcomeAlreadyLoaded
	// outcomeNotLoaded means an unload was asked for a model that is not loaded.
	outcomeNotLoaded
	// outcomeStillLoaded means an unload was sent but the model is still in the loaded list afterwards.
	outcomeStillLoaded
	// outcomeStillNotLoaded means a load was sent but the model is not in the loaded list afterwards.
	outcomeStillNotLoaded
	// outcomeStillInstalled means a delete was sent but the model is still in the installed list afterwards.
	outcomeStillInstalled
	// outcomeLoaded means the model is loaded, so its settings cannot be changed now.
	outcomeLoaded
	// outcomeRefused means Ollama answered with a status that is not success; the status code is in the result.
	outcomeRefused
	// outcomeCheckFailed means a change was accepted but the check afterwards could not be done.
	outcomeCheckFailed
	// outcomeMismatch means a change was accepted but what Ollama reports afterwards is not what was asked.
	outcomeMismatch
) // end of the outcomes

// loadCheck is the answer to "may this model be loaded now?".
type loadCheck struct {
	// Outcome is outcomeOK, outcomeReadFailed, outcomeNotInstalled or outcomeAlreadyLoaded.
	Outcome modelOutcome
	// Detail is the plain reason when Ollama could not be read.
	Detail string
	// Model is the installed model, filled when Outcome is outcomeOK.
	Model installedModel
} // end of loadCheck

// checkLoadable reads Ollama right now and says whether the model exists and is not loaded yet; it changes nothing.
func checkLoadable(ctx context.Context, base *url.URL, name string) loadCheck {
	// Read the installed models now, not what a page showed earlier.
	installed, err := fetchInstalled(ctx, base, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Report the plain reason.
		return loadCheck{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the installed read check
	// The model must exist.
	m, found := findInstalled(installed, name)
	// Not installed.
	if !found {
		// Report it.
		return loadCheck{Outcome: outcomeNotInstalled}
	} // end of the installed check
	// Read the loaded models.
	loaded, err := fetchLoaded(ctx, base, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Report the plain reason.
		return loadCheck{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the loaded read check
	// Already loaded: nothing to do.
	if _, ok := findLoaded(loaded, name); ok {
		// Report it.
		return loadCheck{Outcome: outcomeAlreadyLoaded}
	} // end of the loaded check
	// All good.
	return loadCheck{Outcome: outcomeOK, Model: m}
} // end of checkLoadable

// loadRun is the answer to "was the model loaded?".
type loadRun struct {
	// Outcome is outcomeOK, outcomeReadFailed or outcomeStillNotLoaded.
	Outcome modelOutcome
	// Detail is the plain reason when Ollama could not be read.
	Detail string
	// Model is the loaded entry with the real unload time, filled when Outcome is outcomeOK.
	Model loadedModel
} // end of loadRun

// runLoad asks Ollama to load the model and then checks that it is in the loaded list; the caller has already run checkLoadable.
func runLoad(ctx context.Context, base *url.URL, name string, keep any) loadRun {
	// Tell the Stop page that a load is running; Ollama finishes it by itself, so nothing needs undoing.
	defer activeWork.begin("loading of "+name+" (Ollama finishes the load by itself)", nil)()
	// Ask Ollama to load it; this call returns when loading is finished, which can take a while.
	if _, err := loadModelKeep(ctx, base, name, keep, loadTimeout); err != nil {
		// Report the plain reason.
		return loadRun{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the load check
	// Do not trust the 200 alone: ask until the model is in the loaded list.
	m, found, err := waitUntilLoaded(ctx, base, name, defaultCheckTimeout)
	// The list could not be read afterwards.
	if err != nil {
		// Report the plain reason.
		return loadRun{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the verify check
	// Not listed: say so honestly.
	if !found {
		// Report it.
		return loadRun{Outcome: outcomeStillNotLoaded}
	} // end of the not-listed case
	// Loaded.
	return loadRun{Outcome: outcomeOK, Model: m}
} // end of runLoad

// unloadCheck is the answer to "may this model be unloaded now?".
type unloadCheck struct {
	// Outcome is outcomeOK, outcomeReadFailed or outcomeNotLoaded.
	Outcome modelOutcome
	// Detail is the plain reason when Ollama could not be read.
	Detail string
	// Model is the loaded entry, filled when Outcome is outcomeOK.
	Model loadedModel
} // end of unloadCheck

// checkUnloadable asks Ollama what is loaded right now and says whether the model is among it; it changes nothing.
func checkUnloadable(ctx context.Context, base *url.URL, name string) unloadCheck {
	// Ask Ollama what is loaded right now, not what a page showed earlier.
	list, err := fetchLoaded(ctx, base, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Report the plain reason.
		return unloadCheck{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the read check
	// Look for the model.
	m, found := findLoaded(list, name)
	// It is not loaded (any more).
	if !found {
		// Report it.
		return unloadCheck{Outcome: outcomeNotLoaded}
	} // end of the not-loaded case
	// It is loaded.
	return unloadCheck{Outcome: outcomeOK, Model: m}
} // end of checkUnloadable

// unloadRun is the answer to "was the model unloaded?".
type unloadRun struct {
	// Outcome is outcomeOK, outcomeReadFailed or outcomeStillLoaded.
	Outcome modelOutcome
	// Detail is the plain reason when Ollama could not be read.
	Detail string
} // end of unloadRun

// runUnload asks Ollama to unload the model and then checks that it has left the loaded list; the caller has already run checkUnloadable.
func runUnload(ctx context.Context, base *url.URL, name string) unloadRun {
	// Ask Ollama to unload it.
	if _, err := unloadModel(ctx, base, name, unloadTimeout); err != nil {
		// Report the plain reason.
		return unloadRun{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the unload check
	// Do not trust the 200 alone: ask until the model has left the loaded list.
	gone, err := waitUntilGone(ctx, base, name, defaultCheckTimeout)
	// The list could not be read afterwards.
	if err != nil {
		// Report the plain reason.
		return unloadRun{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the verify check
	// The model is still loaded: say so honestly.
	if !gone {
		// Report it.
		return unloadRun{Outcome: outcomeStillLoaded}
	} // end of the still-loaded case
	// The model is gone.
	return unloadRun{Outcome: outcomeOK}
} // end of runUnload
