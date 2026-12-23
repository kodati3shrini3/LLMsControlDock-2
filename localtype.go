// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// context carries the time limit and cancellation.
	"context"
	// encoding/json reads the values of the model facts.
	"encoding/json"
	// net/http provides the status codes.
	"net/http"
	// net/url is the type of the Ollama address.
	"net/url"
	// sync guards the remembered answers, because pages are served side by side.
	"sync"
	// time limits the questions and spaces out retries.
	"time"
) // end of imports

// localType is the remembered type of one installed model.
type localType struct {
	// Kind is "dense", "moe" or empty when it could not be told.
	Kind string
	// Failed is true when Ollama did not answer well; it is asked again after factsRetry.
	Failed bool
	// At is when the question was asked.
	At time.Time
} // end of localType

// typeMemory holds the remembered answers, keyed like factsMemory (address plus digest), so a changed model is asked again.
var typeMemory = struct {
	// Lock protects the map.
	sync.Mutex
	// byKey holds the answers.
	byKey map[string]localType
}{byKey: map[string]localType{}} // end of typeMemory

// typeFromInfo tells the type from the model facts of /api/show; format is the model file format from the installed list.
func typeFromInfo(info map[string]json.RawMessage, format string) string {
	// The architecture names the prefix of the other facts.
	var arch string
	// Without it nothing can be told.
	if json.Unmarshal(info["general.architecture"], &arch) != nil || arch == "" {
		// Not known.
		return ""
	} // end of the architecture check
	// The expert count, when there is one.
	raw, present := info[arch+".expert_count"]
	// No expert count.
	if !present {
		// Only a GGUF file is known to list every fact, so only there does "no experts" mean dense.
		if format == "gguf" {
			// Dense.
			return "dense"
		} // end of the format check
		// Another format: not guessed.
		return ""
	} // end of the presence check
	// The number of experts.
	var n *int
	// A list or an empty value is not guessed about.
	if json.Unmarshal(raw, &n) != nil || n == nil || *n < 0 {
		// Not known.
		return ""
	} // end of the number check
	// Zero experts is a dense model.
	if *n == 0 {
		// Dense.
		return "dense"
	} // end of the zero check
	// A mixture of experts.
	return "moe"
} // end of typeFromInfo

// localTypes returns the type of each installed model by name, asking the local Ollama only (nothing goes to the internet), once per model.
func localTypes(ctx context.Context, base *url.URL, timeout time.Duration, models []installedModel) map[string]string {
	// All questions of one page share one time limit, so the page never waits long.
	ctx, cancel := context.WithTimeout(ctx, timeout)
	// Release the timer at the end.
	defer cancel()
	// The answers.
	out := map[string]string{}
	// How many questions this page has asked.
	asked := 0
	// Each model.
	for _, m := range models {
		// The memory key.
		key := factsKey(base, m)
		// Look it up.
		typeMemory.Lock()
		// The saved answer.
		t, known := typeMemory.byKey[key]
		// Let go before any network use.
		typeMemory.Unlock()
		// A failed answer is asked again after a while.
		if known && t.Failed && factsNow().Sub(t.At) >= factsRetry {
			// Ask again.
			known = false
		} // end of the retry check
		// Ask only within the limit and while there is time; the rest wait for the next page.
		if !known && asked < maxShowPerFetch && ctx.Err() == nil {
			// One more question.
			asked++
			// Ask.
			reply, status, err := fetchShow(ctx, base, m.Name, timeout)
			// Start the answer.
			t = localType{At: factsNow()}
			// A good answer.
			if err == nil && status == http.StatusOK {
				// Read the type.
				t.Kind = typeFromInfo(reply.ModelInfo, m.Details.Format)
			} else { // no good answer
				// Ask again later.
				t.Failed = true
			} // end of the answer check
			// Remember it, unless the time ran out (that says nothing about the model).
			if ctx.Err() == nil {
				// One at a time.
				typeMemory.Lock()
				// Save it.
				typeMemory.byKey[key] = t
				// Let go.
				typeMemory.Unlock()
			} // end of the remember check
		} // end of the question
		// Keep the answer by name.
		out[m.Name] = t.Kind
	} // end of the models
	// Hand them back.
	return out
} // end of localTypes

// addTableTypes writes each installed model's type on its row of the home page table.
func addTableTypes(view *tableView, types map[string]string) {
	// Each category.
	for gi := range view.Groups {
		// Each row.
		for ri := range view.Groups[gi].Rows {
			// The row.
			row := &view.Groups[gi].Rows[ri]
			// Its type.
			row.Type = types[row.Name]
		} // end of the rows
	} // end of the categories
} // end of addTableTypes
