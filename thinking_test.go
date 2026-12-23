// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the packages this test uses.
	// encoding/json holds the raw reply text.
	"encoding/json"
	// os reads the page templates.
	"os"
	// strings searches the templates.
	"strings"
	// testing runs the checks.
	"testing"
) // end of imports

// TestReadThinking checks every kind of answer Ollama can give about thinking.
func TestReadThinking(t *testing.T) {
	// Each case: the reply text, the capabilities and the expected facts.
	for _, c := range []struct {
		// raw is the "thinking" object.
		raw string
		// caps is the capability list.
		caps []string
		// want is the expected result.
		want thinkFacts
	}{ // start of the cases
		// Case: on.
		{`{"values":[false,true],"default":true}`, nil, thinkFacts{State: "on", Default: "", Levels: ""}},
		// Case: off.
		{`{"values":[false,true],"default":false}`, nil, thinkFacts{State: "off", Default: "", Levels: ""}},
		// Case: levels.
		{`{"values":[false,"low","high"],"default":"high"}`, nil, thinkFacts{State: "level", Default: "high", Levels: "low, high"}},
		// Case: no off switch.
		{`{"values":["low","high"],"default":"low"}`, nil, thinkFacts{State: "always", Default: "", Levels: "low, high"}},
		// Case: not supported.
		{`{"values":[false]}`, nil, thinkFacts{State: "none", Default: "", Levels: ""}},
		// Case: older Ollama.
		{``, []string{"thinking"}, thinkFacts{State: "unknown", Default: "", Levels: ""}},
		// Case: no information.
		{``, []string{"completion"}, thinkFacts{State: "", Default: "", Levels: ""}},
		// Case: unexpected shape.
		{`"yes"`, nil, thinkFacts{State: "", Default: "", Levels: ""}},
	} { // end of the cases
		// Compare what is read with what is expected.
		if got := readThinking(json.RawMessage(c.raw), c.caps); got != c.want {
			// Report the difference.
			t.Errorf("readThinking(%q) = %+v, want %+v", c.raw, got, c.want)
		} // end of the check
	} // end of the case loop
} // end of TestReadThinking

// TestModelTitlesKeepTheSpace checks that every page title naming a model keeps its words in one span, so the space before the name is shown.
func TestModelTitlesKeepTheSpace(t *testing.T) {
	// Every template that names a model in its title.
	for _, name := range []string{"delete", "gear", "load", "modelfile", "performance", "unload"} {
		// Read the template.
		data, err := os.ReadFile("web/" + name + ".html")
		// It must be readable.
		if err != nil {
			// Stop the test.
			t.Fatal(err)
		} // end of the read check
		// Look at each line.
		for _, line := range strings.Split(string(data), "\n") {
			// A title with a model name must use the span.
			if strings.HasPrefix(line, "<h1>") && strings.Contains(line, "{{.Model}}") && !strings.HasPrefix(line, "<h1><span>") {
				// Report the title.
				t.Errorf("%s: title without span: %s", name, line)
			} // end of the title check
		} // end of the line loop
	} // end of the template loop
} // end of TestModelTitlesKeepTheSpace
