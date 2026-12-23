// Package main tells Go that this file belongs to the same program as delete.go and modelops.go.
package main

import ( // import lists the packages this file uses.
	// context carries the request's deadline and cancellation into the calls to Ollama.
	"context"
	// net/url holds the parsed Ollama address.
	"net/url"
	// time gives the moment of a deletion.
	"time"
) // end of the import list

// This file is the BACKEND side of deleting a model: reading what is installed, keeping the parameter snapshot, deleting, and remembering the deletion. It returns plain facts; the sentences the person reads are chosen in delete.go (the UI side), so the pages can change without touching this logic, and the reverse.

// httpOK is the status code Ollama answers with when a request worked; it is kept here as a number so that this file does not need the web package.
const httpOK = 200

// modelLook is what Ollama says about one model right now.
type modelLook struct {
	// Outcome is outcomeOK, outcomeReadFailed or outcomeNotInstalled.
	Outcome modelOutcome
	// Detail is the plain reason when Ollama could not be read.
	Detail string
	// Model is the installed model, filled when Outcome is outcomeOK.
	Model installedModel
	// Loaded is the loaded entry, or the zero value (empty name) when the model is not loaded.
	Loaded loadedModel
} // end of modelLook

// lookAtModel asks Ollama, right now, what is installed and what is loaded; it changes nothing.
func lookAtModel(ctx context.Context, base *url.URL, name string) modelLook {
	// What is installed.
	inst, err := fetchInstalled(ctx, base, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Report the plain reason.
		return modelLook{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the installed check
	// What is loaded.
	ld, err := fetchLoaded(ctx, base, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Report the plain reason.
		return modelLook{Outcome: outcomeReadFailed, Detail: err.Error()}
	} // end of the loaded check
	// The model, if it is installed.
	m, found := findInstalled(inst, name)
	// It is not installed (any more).
	if !found {
		// Report it.
		return modelLook{Outcome: outcomeNotInstalled}
	} // end of the installed case
	// The loaded entry, if it is loaded (the zero value otherwise).
	l, _ := findLoaded(ld, name)
	// Hand back the facts.
	return modelLook{Outcome: outcomeOK, Model: m, Loaded: l}
} // end of lookAtModel

// snapshotPlan is what would happen to the model's inference parameters if it were deleted now.
type snapshotPlan struct {
	// NoFolder is true when there is no history folder, so nothing can be kept.
	NoFolder bool
	// FolderNote is the store's own explanation of the missing folder.
	FolderNote string
	// Unreadable is true when Ollama did not tell the parameters.
	Unreadable bool
	// Count is how many parameters are set.
	Count int
} // end of snapshotPlan

// planSnapshot checks, without writing anything, whether a snapshot of the model's parameters can be taken.
func planSnapshot(ctx context.Context, base *url.URL, name string, hist *historyStore) snapshotPlan {
	// No folder, no snapshot.
	if hist.dir == "" {
		// Report it with the store's explanation.
		return snapshotPlan{NoFolder: true, FolderNote: hist.note}
	} // end of the folder check
	// Ask Ollama for the parameters.
	info, status, err := fetchShow(ctx, base, name, defaultCheckTimeout)
	// Ollama did not tell.
	if err != nil || status != httpOK {
		// Report it.
		return snapshotPlan{Unreadable: true}
	} // end of the show check
	// How many are set.
	return snapshotPlan{Count: len(parseParams(info.Parameters))}
} // end of planSnapshot

// lookInLibrary asks the Ollama library, read-only, whether it has this model; only the model name leaves this computer. The answer is one of the lib... states.
func lookInLibrary(ctx context.Context, name, digest string) string {
	// The check itself lives in library.go.
	return checkLibrary(ctx, name, digest)
} // end of lookInLibrary

// deleteRun is the answer to "was the model deleted?".
type deleteRun struct {
	// Outcome is outcomeOK, outcomeReadFailed or outcomeStillInstalled.
	Outcome modelOutcome
	// Detail is the plain reason when Ollama could not be read.
	Detail string
	// SnapFile is the file of the saved parameter snapshot, empty when none was kept.
	SnapFile string
	// SnapErr is why no snapshot was kept, when the store failed.
	SnapErr string
	// SnapUnreadable is true when Ollama did not tell the parameters, so no snapshot was kept.
	SnapUnreadable bool
	// RememberErr is set when the deletion worked but the list of deleted models could not be saved.
	RememberErr error
} // end of deleteRun

// runDelete keeps the parameter snapshot, deletes the model, checks that it is really gone, and remembers it; the caller has already looked at the model.
func runDelete(ctx context.Context, base *url.URL, m installedModel, store *deletedStore, hist *historyStore, at time.Time) deleteRun {
	// The result, filled step by step.
	var res deleteRun
	// Dense or mixture of experts, read before the model is gone; empty when Ollama does not tell.
	kind := ""
	// Keep the model's inference parameters first, because after the deletion they are gone; a failure is reported, not hidden, and does not block the deletion the person has already confirmed.
	if info, status, err := fetchShow(ctx, base, m.Name, defaultCheckTimeout); err != nil || status != httpOK {
		// Say that nothing was kept because Ollama did not tell.
		res.SnapUnreadable = true
	} else { // the answered case
		// The type, from the same facts.
		kind = typeFromInfo(info.ModelInfo, m.Details.Format)
		// Save the snapshot.
		if f, err := hist.save(snapshotFrom(m, info, at)); err != nil {
			// Say why nothing was kept.
			res.SnapErr = err.Error()
		} else { // the saved case
			// Remember the file name.
			res.SnapFile = f
		} // end of the save check
	} // end of the snapshot
	// Ask Ollama to delete it.
	if err := deleteModel(ctx, base, m.Name, deleteTimeout); err != nil {
		// Report the plain reason.
		res.Outcome, res.Detail = outcomeReadFailed, err.Error()
		// Stop here.
		return res
	} // end of the delete check
	// Do not trust the 200 alone: ask Ollama whether the model is still installed.
	inst, err := fetchInstalled(ctx, base, defaultCheckTimeout)
	// The list could not be read afterwards.
	if err != nil {
		// Report the plain reason.
		res.Outcome, res.Detail = outcomeReadFailed, err.Error()
		// Stop here.
		return res
	} // end of the verify check
	// Still listed: say so honestly.
	if _, still := findInstalled(inst, m.Name); still {
		// Report it.
		res.Outcome = outcomeStillInstalled
		// Stop here.
		return res
	} // end of the still-listed case
	// Remember it, so the table can show it greyed out and Restore can offer it again; a failure does not undo the deletion, it only means the ghost row will be missing.
	res.RememberErr = store.add(deletedModel{Type: kind, Name: m.Name, Digest: m.Digest, Size: m.Size, DeletedAt: at, ParameterSize: m.Details.ParameterSize, ContextLength: m.Details.ContextLength, Capabilities: m.Capabilities})
	// Deleted.
	res.Outcome = outcomeOK
	// Hand back everything.
	return res
} // end of runDelete
