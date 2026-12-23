// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// encoding/json reads the "thinking" part of Ollama's reply.
	"encoding/json"
	// strings joins the level names into one line.
	"strings"
) // end of imports

// thinkFacts is what the settings page says about a model's thinking; it holds plain data only.
type thinkFacts struct {
	// State is on, off, level, some, always, none or unknown; empty means nothing is shown.
	State string
	// Default is the default level name, used when State is level.
	Default string
	// Levels lists the named levels Ollama reports, separated by commas; empty for a plain on/off model.
	Levels string
} // end of thinkFacts

// readThinking turns the "thinking" object of /api/show into the facts for the page; capabilities is used only when the object is missing.
func readThinking(raw json.RawMessage, capabilities []string) thinkFacts {
	// The shape documented at https://docs.ollama.com/capabilities/thinking: a list of values and a default.
	var t struct {
		// Values holds true, false or level names.
		Values []any `json:"values"`
		// Default is used by Ollama when a request does not choose.
		Default any `json:"default"`
	} // end of the reply shape
	// A missing or unexpected object must never break the settings page, so it is read on its own.
	if len(raw) == 0 || json.Unmarshal(raw, &t) != nil || len(t.Values) == 0 {
		// Look whether the model is listed as a thinking model.
		for _, c := range capabilities {
			// It is, but Ollama gives no choices (for example an older Ollama version).
			if c == "thinking" {
				// Say that the choices are not known.
				return thinkFacts{State: "unknown"}
			} // end of the capability check
		} // end of the capability loop
		// Not a thinking model as far as Ollama says: show nothing.
		return thinkFacts{}
	} // end of the missing object check
	// canOff is true when false is one of the values; canThink when any other value is there.
	canOff, canThink := false, false
	// levels collects the named levels.
	var levels []string
	// Go through the values.
	for _, v := range t.Values {
		// false means thinking can be switched off.
		if v == false {
			// Remember it.
			canOff = true
			// Next value.
			continue
		} // end of the false check
		// Any other value means the model can think.
		canThink = true
		// A text value is a named level such as low or high.
		if name, ok := v.(string); ok {
			// Keep the exact name, because a request must use it unchanged.
			levels = append(levels, name)
		} // end of the level check
	} // end of the value loop
	// Only false: the model does not think.
	if !canThink {
		// Say so.
		return thinkFacts{State: "none"}
	} // end of the no-thinking check
	// The start of the answer: the level names, if any.
	f := thinkFacts{State: "some", Levels: strings.Join(levels, ", ")}
	// Thinking that cannot be switched off.
	if !canOff {
		// Say so, so nobody looks for an off switch.
		f.State = "always"
		// Done.
		return f
	} // end of the always check
	// Describe what happens when a request does not choose.
	switch d := t.Default.(type) {
	// A plain yes or no.
	case bool:
		// Off unless asked.
		f.State = "off"
		// On unless switched off.
		if d {
			// On.
			f.State = "on"
		} // end of the true check
	// A named level.
	case string:
		// Keep the level name.
		f.State, f.Default = "level", d
	} // end of the default choice
	// Hand back the facts.
	return f
} // end of readThinking
