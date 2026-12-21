package main

import (
	"errors"  // A reading failure for the notes.
	"strings" // Searching the texts.
	"testing" // The test framework.
)

// TestMachineNotes checks the three notes for a remote Ollama, a measured computer and a computer where nothing could be measured.
func TestMachineNotes(t *testing.T) {
	// Each case says what is known and which words must appear.
	cases := []struct {
		name                string      // What the case checks.
		fm                  findMachine // What is known about the machine.
		disk, mem, gpuWords string      // Words that must appear in the three notes.
	}{
		// Ollama is on another computer.
		{"remote", findMachine{Remote: true, DiskGB: -1, MemGB: -1}, "another computer", "computer Ollama runs on", "Not known"},
		// Everything was measured.
		{"measured", findMachine{DiskWhere: "/data", DiskGB: 500, MemGB: 64, GPU: "Card X"}, "Measured on the disk of /data", "Measured: the total memory", "Found: Card X"},
		// Nothing was measured.
		{"nothing", findMachine{DiskGB: -1, MemGB: -1}, "could not be measured", "could not be measured", "Not found"},
	}
	// Each case.
	for _, c := range cases {
		// A sub-test, so a failure names the case.
		t.Run(c.name, func(t *testing.T) {
			// The three notes.
			disk, mem, gpu := machineNotes(c.fm)
			// The disk note.
			if !strings.Contains(disk, c.disk) {
				// Report it.
				t.Errorf("disk note = %q, want it to contain %q", disk, c.disk)
			} // end of the disk check
			// The memory note.
			if !strings.Contains(mem, c.mem) {
				// Report it.
				t.Errorf("memory note = %q, want it to contain %q", mem, c.mem)
			} // end of the memory check
			// The graphics card note.
			if !strings.Contains(gpu, c.gpuWords) {
				// Report it.
				t.Errorf("graphics note = %q, want it to contain %q", gpu, c.gpuWords)
			} // end of the graphics check
		}) // end of the sub-test
	} // end of the case loop
} // end of TestMachineNotes

// TestSearchNotes checks when the installed-models note is written and that a saved copy never gets it.
func TestSearchNotes(t *testing.T) {
	// A reading failure.
	bad := errors.New("no answer")
	// Failure with a live list: the note is written.
	if got := searchNotes(bad, "", nil); !strings.Contains(got, "could not be read just now (no answer)") {
		// Report it.
		t.Errorf("live list with a failure: %q", got)
	} // end of the live case
	// Failure with a saved copy: no note, because no versions are shown.
	if got := searchNotes(bad, "saved copy", nil); got != "" {
		// Report it.
		t.Errorf("saved copy: %q, want no note", got)
	} // end of the copy case
	// No failure: no note.
	if got := searchNotes(nil, "", nil); got != "" {
		// Report it.
		t.Errorf("no failure: %q, want no note", got)
	} // end of the quiet case
} // end of TestSearchNotes

// TestCloudSectionLimitsAndCounts checks that only maxFindCloud cloud models are shown, that the rest are counted, and that the left-out count is used only when a class was ticked.
func TestCloudSectionLimitsAndCounts(t *testing.T) {
	// More cloud models than may be shown.
	var models []siteModel
	// Build them.
	for i := 0; i < maxFindCloud+3; i++ {
		// One cloud model with a distinct name.
		models = append(models, siteModel{Name: "cloud-" + strings.Repeat("x", i+1), Cloud: true})
	} // end of the build loop
	// A search that ticked nothing special.
	shown, more, left := cloudSection(models, findSelection{Chat: true}, 7)
	// The limit.
	if len(shown) != maxFindCloud {
		// Report it.
		t.Errorf("shown = %d, want %d", len(shown), maxFindCloud)
	} // end of the limit check
	// The rest.
	if more != 3 {
		// Report it.
		t.Errorf("more = %d, want 3", more)
	} // end of the rest check
	// Nothing left out when no size or memory class was ticked.
	if left != 0 {
		// Report it.
		t.Errorf("left = %d, want 0", left)
	} // end of the left check
} // end of TestCloudSectionLimitsAndCounts

// TestKeptViewIsTheKeptSearch checks that a kept search is drawn exactly as it was found, with status 200.
func TestKeptViewIsTheKeptSearch(t *testing.T) {
	// A kept search with distinct values.
	k := &findKept{sel: findSelection{Chat: true}, results: []resultView{{}}, cloudRes: []resultView{{}, {}}, cloudMore: 4, total: 9, cloud: 2, noSize: 3, readAt: "now", copyNote: "copy", instNote: "inst"}
	// The view, for a machine.
	v := k.view(findMachine{GPU: "g"})
	// The counts.
	if v.cloudMore != 4 || v.total != 9 || v.cloud != 2 || v.noSize != 3 {
		// Report it.
		t.Errorf("counts differ: %+v", v)
	} // end of the count check
	// The texts.
	if v.readAt != "now" || v.copyNote != "copy" || v.instNote != "inst" || v.errText != "" {
		// Report it.
		t.Errorf("texts differ: %+v", v)
	} // end of the text check
	// The lists.
	if len(v.results) != 1 || len(v.cloudRes) != 2 {
		// Report it.
		t.Errorf("lists differ: %+v", v)
	} // end of the list check
	// Shown as a search with the usual status and the machine that was passed.
	if !v.searched || v.status != 200 || v.fm.GPU != "g" {
		// Report it.
		t.Errorf("flags differ: %+v", v)
	} // end of the flag check
} // end of TestKeptViewIsTheKeptSearch
