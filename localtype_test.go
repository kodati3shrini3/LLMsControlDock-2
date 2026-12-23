// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages these tests use.
	// encoding/json builds the model facts.
	"encoding/json"
	// net/http provides the fake server types.
	"net/http"
	// strings searches the page.
	"strings"
	// testing is Go's test framework.
	"testing"
) // end of imports

// TestTypeFromInfo checks the type read from the facts of /api/show.
func TestTypeFromInfo(t *testing.T) {
	// Each case: the facts, the file format and the expected type.
	for _, c := range []struct{ info, format, want string }{
		// Experts: mixture of experts.
		{`{"general.architecture":"a","a.expert_count":32}`, "gguf", "moe"},
		// No expert count in a GGUF file: dense.
		{`{"general.architecture":"a"}`, "gguf", "dense"},
		// No expert count in another format: not guessed.
		{`{"general.architecture":"a"}`, "safetensors", ""},
		// Zero experts: dense.
		{`{"general.architecture":"a","a.expert_count":0}`, "gguf", "dense"},
		// An empty value: not known.
		{`{"general.architecture":"a","a.expert_count":null}`, "gguf", ""},
		// No architecture: not known.
		{`{}`, "gguf", ""},
	} { // end of the cases
		// The facts as the program receives them.
		var info map[string]json.RawMessage
		// They must be valid.
		if err := json.Unmarshal([]byte(c.info), &info); err != nil {
			// Stop.
			t.Fatal(err)
		} // end of the parse check
		// Compare.
		if got := typeFromInfo(info, c.format); got != c.want {
			// Report it.
			t.Errorf("%s (%s) = %q, want %q", c.info, c.format, got, c.want)
		} // end of the check
	} // end of the loop
} // end of TestTypeFromInfo

// TestHomePageShowsType checks that each installed model shows its own type, read from the local Ollama.
func TestHomePageShowsType(t *testing.T) {
	// Forget answers from other tests.
	resetFacts()
	// A fake Ollama with two different models.
	srv := fakeOllama(t, func(w http.ResponseWriter, r *http.Request) {
		// Pick the reply by path.
		switch r.URL.Path {
		// The version.
		case "/api/version":
			// A valid version.
			w.Write([]byte(`{"version":"0.34.4"}`))
		// The installed list, each model with its own digest.
		case "/api/tags":
			// Two models.
			w.Write([]byte(`{"models":[{"name":"mixed:1b","digest":"d1","capabilities":["completion"],"details":{"format":"gguf","context_length":10}},{"name":"plain:1b","digest":"d2","capabilities":["completion"],"details":{"format":"gguf","context_length":10}}]}`))
		// The loaded list.
		case "/api/ps":
			// Nothing loaded.
			w.Write([]byte(`{"models":[]}`))
		// The details of the named model.
		case "/api/show":
			// The name asked for.
			var ask struct{ Model string }
			// Read it.
			json.NewDecoder(r.Body).Decode(&ask)
			// The first one has experts.
			if ask.Model == "mixed:1b" {
				// A mixture of experts.
				w.Write([]byte(`{"model_info":{"general.architecture":"a","a.expert_count":8}}`))
				// Done.
				return
			} // end of the first model
			// The other has none.
			w.Write([]byte(`{"model_info":{"general.architecture":"a"}}`))
		// Anything else.
		default:
			// Not there.
			http.NotFound(w, r)
		} // end of the switch
	}) // end of the server
	// The page.
	body := pageFor(t, srv)
	// Each row, from its start to the end of its name cell.
	for name, want := range map[string]string{"mixed:1b": "MoE", "plain:1b": "Dense"} {
		// The row.
		row := body[strings.Index(body, `<tr data-model="`+name+`"`):]
		// Its name cell carries the right label.
		if !strings.Contains(row[:strings.Index(row, "</th>")], `<span class="typebadge">`+want+`</span>`) {
			// Report it.
			t.Errorf("%s lacks the %s label", name, want)
		} // end of the check
	} // end of the rows
} // end of TestHomePageShowsType

// TestDeletedRowKeepsType checks that the type saved at deletion reaches the greyed row.
func TestDeletedRowKeepsType(t *testing.T) {
	// One remembered model.
	rows := deletedRows([]deletedModel{{Name: "gone:1b", Type: "moe"}}, nil, nil)
	// The row carries the type.
	if len(rows) != 1 || rows[0].Type != "moe" {
		// Report it.
		t.Errorf("rows = %+v", rows)
	} // end of the check
} // end of TestDeletedRowKeepsType
