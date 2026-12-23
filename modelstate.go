// Package main tells Go that this folder builds into a runnable program.
package main

import ( // The standard-library packages this file uses.
	"encoding/json" // Reads and writes the small file of observations.
	"log"           // Records a failed save for the person running the program.
	"os"            // Reads, writes and protects the file.
	"path/filepath" // Builds the file path on every operating system.
	"sync"          // Protects the list when two pages are drawn at once.
	"time"          // Holds the moments of deletion and observation.
) // End of imports.

const missingFileName = "missing-models.json" // The file that remembers what was noticed about tested and deleted models.

const maxMissingFile = 1 * 1024 * 1024 // A normal file is a few kilobytes; a bigger one is not ours.

const stateTimeLayout = "2006-01-02 15:04 UTC" // The same UTC form as the "Tested on" column, with the zone named.

// modelSighting is what the program itself has noticed about one model.
type modelSighting struct {
	Missing  time.Time `json:"missing_since,omitempty"` // First time the model was seen to be gone; zero when it is installed.
	SeenBack time.Time `json:"seen_back,omitempty"`     // Last time a deleted model was first seen installed again; zero when never.
} // End of modelSighting.

// modelState is how one tested model stands compared with what Ollama has now.
type modelState struct {
	Gone      bool      // The model is not installed now.
	Older     bool      // The model is installed, but its contents differ from the tested copy.
	DeletedAt time.Time // When the program deleted it; zero when not known.
	NoticedAt time.Time // When the program first saw it gone; zero when not known.
} // End of modelState.

// modelTracker joins the list of deleted models with the program's own observations.
type modelTracker struct {
	mu      sync.Mutex               // Protects the map and the file.
	deleted *deletedStore            // The models the program itself deleted.
	path    string                   // The observation file; empty means memory only.
	seen    map[string]modelSighting // Observations by model name.
} // End of modelTracker.

// newModelTracker opens the observation file that sits beside the list of deleted models.
func newModelTracker(deleted *deletedStore) *modelTracker {
	t := &modelTracker{deleted: deleted, seen: map[string]modelSighting{}} // Start with nothing noticed.
	if deleted == nil || deleted.path == "" {                              // No folder is available.
		return t // Keep observations in memory only.
	} // End of the memory check.
	t.path = filepath.Join(filepath.Dir(deleted.path), missingFileName) // Same private folder as the deleted list.
	info, err := os.Stat(t.path)                                        // Look for an earlier file.
	if os.IsNotExist(err) {                                             // No file yet is normal.
		return t // Start empty.
	} // End of the missing-file check.
	if err != nil || info.Size() > maxMissingFile { // Unreadable or far too large.
		log.Print("the file of noticed models was left alone; observations are kept only until the monitor stops") // Say why.
		t.path = ""                                                                                                // Never overwrite a file we could not read.
		return t                                                                                                   // Memory only.
	} // End of the size check.
	data, err := os.ReadFile(t.path) // Read the file.
	if err == nil {                  // Decode only what was read.
		err = json.Unmarshal(data, &t.seen) // Fill the map.
	} // End of the read check.
	if err != nil || t.seen == nil { // Damaged content.
		log.Print("the file of noticed models is damaged, so it was left alone") // Say why.
		t.path, t.seen = "", map[string]modelSighting{}                          // Memory only, starting empty.
	} // End of the decode check.
	return t // Ready.
} // End of newModelTracker.

// saveLocked writes the file through a temporary file, so a crash never leaves half a file.
func (t *modelTracker) saveLocked() {
	if t.path == "" { // Memory only.
		return // Nothing to write.
	} // End of the memory check.
	data, err := json.MarshalIndent(t.seen, "", "  ") // Readable JSON.
	if err == nil {                                   // Encoding worked.
		err = os.MkdirAll(filepath.Dir(t.path), 0o700) // Folder readable only by this user.
	} // End of the encode check.
	var tmp *os.File // The temporary file.
	if err == nil {  // The folder exists.
		tmp, err = os.CreateTemp(filepath.Dir(t.path), "missing-*.tmp") // Created with owner-only permission.
	} // End of the folder check.
	if err == nil { // The temporary file is open.
		defer os.Remove(tmp.Name())          // Clean up if a later step fails.
		_, err = tmp.Write(data)             // Write the content.
		if cerr := tmp.Close(); err == nil { // Close it, keeping the first error.
			err = cerr // Report a failed close.
		} // End of the close check.
		if err == nil { // The content is complete.
			err = os.Rename(tmp.Name(), t.path) // Replace the old file in one step.
		} // End of the write check.
	} // End of the create check.
	if err != nil { // Any step failed.
		log.Printf("could not save the noticed models: %v", err) // The page still works without it.
	} // End of the error check.
} // End of saveLocked.

// observe notes, for every given name, whether it is gone or back; it writes only when something changed.
func (t *modelTracker) observe(installed []installedModel, names []string) {
	if t == nil { // No tracker (tests, or no store).
		return // Nothing to note.
	} // End of the nil check.
	if t.deleted != nil { // Deleted models are watched too, so a restore is noticed.
		for _, d := range t.deleted.list() { // Every remembered deletion.
			names = append(names, d.Name) // Add its name.
		} // End of the loop.
	} // End of the store check.
	t.mu.Lock()                  // One page at a time.
	defer t.mu.Unlock()          // Release at the end.
	now := time.Now().UTC()      // The moment of this observation.
	changed := false             // Nothing to save yet.
	for _, name := range names { // Each watched model.
		s := t.seen[name]                                 // What was known.
		if _, ok := findInstalled(installed, name); !ok { // It is not installed.
			if s.Missing.IsZero() { // First time seen gone.
				s.Missing, changed = now, true // Remember when.
				t.seen[name] = s               // Store it.
			} // End of the first-time check.
			continue // Next model.
		} // End of the gone case.
		var rec deletedModel  // The deletion record, if any.
		has := false          // Whether there is one.
		if t.deleted != nil { // A list exists.
			rec, has = t.deleted.find(name) // Look it up.
		} // End of the list check.
		back := has && !s.SeenBack.After(rec.DeletedAt) // Installed again after a deletion not yet marked as returned.
		if !s.Missing.IsZero() || back {                // Something to update.
			s.Missing, changed = time.Time{}, true // It is no longer missing.
			if has {                               // It had been deleted by the program.
				s.SeenBack = now // Remember it came back, so the old deletion date is not reused.
			} // End of the record check.
			t.seen[name] = s // Store it.
		} // End of the update check.
	} // End of the loop.
	if changed { // Write only when needed.
		t.saveLocked() // Save the observations.
	} // End of the change check.
} // End of observe.

// state says how the tested run stands against the installed list; call observe first.
func (t *modelTracker) state(run perfRun, installed []installedModel) modelState {
	var rec deletedModel    // The deletion record, if any.
	var sight modelSighting // What was noticed.
	has := false            // Whether a record exists.
	if t != nil {           // A tracker is available.
		if t.deleted != nil { // A deleted list is available.
			rec, has = t.deleted.find(run.Model) // Look the model up.
		} // End of the list check.
		t.mu.Lock()               // Read the observations safely.
		sight = t.seen[run.Model] // Copy the entry.
		t.mu.Unlock()             // Release.
	} // End of the tracker check.
	m, ok := findInstalled(installed, run.Model) // Is it installed now?
	if ok {                                      // Installed.
		if run.Digest != "" { // Newer tests saved the digest of the tested copy.
			return modelState{Older: run.Digest != m.Digest} // Different contents mean an older copy.
		} // End of the digest case.
		older := has && rec.Digest != "" && rec.Digest != m.Digest && !rec.DeletedAt.Before(run.Time) // Old test: compare with the copy deleted after it.
		return modelState{Older: older}                                                               // Nothing to compare means not older.
	} // End of the installed case.
	s := modelState{Gone: true}                                                         // Not installed.
	if has && !rec.DeletedAt.Before(run.Time) && !sight.SeenBack.After(rec.DeletedAt) { // The record belongs to this disappearance.
		s.DeletedAt = rec.DeletedAt // Use the recorded date.
	} // End of the record check.
	if !sight.Missing.Before(run.Time) { // Ignore an observation older than the test.
		s.NoticedAt = sight.Missing // Use the first-noticed time.
	} // End of the noticed check.
	return s // Done.
} // End of state.

// line is the text shown under the model name, in the chosen language; empty for a normal model.
func (s modelState) line(lang string) string {
	switch { // Pick the case.
	case s.Older: // Installed with different contents.
		return "(" + tp(lang, "older copy, re-test") + ")" // Ask for a new test.
	case !s.Gone: // Installed and unchanged.
		return "" // Nothing to add.
	case !s.DeletedAt.IsZero(): // The program deleted it.
		return "(" + tp(lang, "deleted on") + " " + s.DeletedAt.UTC().Format(stateTimeLayout) + ")" // Date with zone.
	case !s.NoticedAt.IsZero(): // Removed some other way.
		return "(" + tp(lang, "deleted, date unknown; first noticed missing on") + " " + s.NoticedAt.UTC().Format(stateTimeLayout) + ")" // Say when it was noticed.
	} // End of the cases.
	return "(" + tp(lang, "deleted, date unknown") + ")" // Nothing else is known.
} // End of line.

// status is the plain word for the CSV column.
func (s modelState) status() string {
	switch { // Pick the case.
	case s.Gone: // Not installed.
		return "deleted" // Say so.
	case s.Older: // Changed contents.
		return "older copy" // Say so.
	} // End of the cases.
	return "installed" // Normal.
} // End of status.

// deletedOn is the deletion date for the CSV column, empty when not known or not deleted.
func (s modelState) deletedOn() string {
	if !s.Gone || s.DeletedAt.IsZero() { // Nothing to report.
		return "" // Empty cell.
	} // End of the check.
	return s.DeletedAt.UTC().Format(stateTimeLayout) // Date with zone.
} // End of deletedOn.
