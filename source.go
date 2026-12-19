// Package main tells Go that this folder builds into a runnable program.
package main

// strings splits and compares the parts of a model name.
import "strings"

// The four short labels of a model's source; they are plain words, never an address.
const (
	// sourceHuggingFace is shown for a model whose name starts with the Hugging Face address.
	sourceHuggingFace = "Hugging Face"
	// sourceCommunity is shown for a model of a person or group on ollama.com (the name has one slash).
	sourceCommunity = "Ollama user"
	// sourceLibrary is shown for a plain name: an official library model, or one made on this computer (Ollama does not say which).
	sourceLibrary = "Ollama library"
	// sourceOther is shown for any other address.
	sourceOther = "Other source"
) // end of the source labels

// modelSource is the source of one model as a page shows it: a short label, the address of the model's page (empty when none is known) and the screen-reader words for a new window.
type modelSource struct {
	// Label is the short word shown.
	Label string
	// URL is the address of the model's page, or empty.
	URL string
	// NewWin is the screen-reader note that the link opens a new window.
	NewWin string
} // end of modelSource

// sourceParse reads the label (in English) and the page address of a model from its name alone; it never contacts anything, and every part put into an address is checked against namePart first.
func sourceParse(name string) (label, pageURL string) {
	// The name without blanks around it.
	base := strings.TrimSpace(name)
	// A tag is whatever follows the last colon when that colon comes after the last slash; it is not part of the page address.
	if i := strings.LastIndex(base, ":"); i >= 0 && i > strings.LastIndex(base, "/") {
		// Cut the tag off.
		base = base[:i]
	} // end of the tag check
	// The parts between the slashes.
	parts := strings.Split(base, "/")
	// Every part that goes into an address must be made of safe characters only; this tells whether they all are.
	safe := func(p ...string) bool {
		// Check each part.
		for _, s := range p {
			// A part with any odd character, or an empty part, is not used.
			if !namePart.MatchString(s) {
				// Not safe.
				return false
			} // end of the part check
		} // end of the parts loop
		// All safe.
		return true
	} // end of safe
	// What the name looks like decides the source.
	switch len(parts) {
	// One part: a plain library name.
	case 1:
		// The library page exists only for a safe name.
		if safe(parts[0]) {
			// The page of the library model.
			return sourceLibrary, "https://ollama.com/library/" + parts[0]
		} // end of the safe check
		// An odd name: the label without a page.
		return sourceLibrary, ""
	// Two parts: a person or group on ollama.com, unless the first part is an address.
	case 2:
		// A dot or a colon in the first part means an address, not a person.
		if strings.ContainsAny(parts[0], ".:") {
			// Some other source.
			return sourceOther, ""
		} // end of the address check
		// A person or group with a safe name.
		if safe(parts[0], parts[1]) {
			// The page of the community model.
			return sourceCommunity, "https://ollama.com/" + parts[0] + "/" + parts[1]
		} // end of the safe check
		// An odd name: the label without a page.
		return sourceCommunity, ""
	// Three parts: an address, a person or group, a model.
	case 3:
		// The address in lower case, so "HF.co" and "hf.co" are the same.
		host := strings.ToLower(parts[0])
		// Hugging Face has two addresses.
		if host == "hf.co" || host == "huggingface.co" {
			// The page of the Hugging Face model.
			if safe(parts[1], parts[2]) {
				// The address.
				return sourceHuggingFace, "https://huggingface.co/" + parts[1] + "/" + parts[2]
			} // end of the safe check
			// An odd name: the label without a page.
			return sourceHuggingFace, ""
		} // end of the Hugging Face check
		// The address Ollama itself uses for ollama.com.
		if host == "registry.ollama.ai" {
			// Its own models sit in the folder "library".
			if parts[1] == "library" && safe(parts[2]) {
				// The library page.
				return sourceLibrary, "https://ollama.com/library/" + parts[2]
			} // end of the library folder check
			// A person or group there.
			if safe(parts[1], parts[2]) {
				// The community page.
				return sourceCommunity, "https://ollama.com/" + parts[1] + "/" + parts[2]
			} // end of the safe check
		} // end of the Ollama address check
	} // end of the switch
	// Anything else: some other source, no page known.
	return sourceOther, ""
} // end of sourceParse

// sourceFor gives the source of a model in the chosen language, ready for a page.
func sourceFor(lang, name string) modelSource {
	// The label and the page.
	label, u := sourceParse(name)
	// Translate the words; the address stays as it is.
	return modelSource{Label: tp(lang, label), URL: u, NewWin: tr(lang, "cmp.newwin")}
} // end of sourceFor

// tagsView is what the "tags" part of the main page needs: the source first, then the plain-word tags.
type tagsView struct {
	// Src is the source of the model; an empty label means none is shown.
	Src modelSource
	// Tags are the plain-word tags.
	Tags []string
} // end of tagsView

// tagsOf bundles the tags with the source, for the template.
func tagsOf(tags []string, src modelSource) tagsView {
	// The bundle.
	return tagsView{Src: src, Tags: tags}
} // end of tagsOf

// noSource is the empty source, used where a source is not shown (the greyed rows of deleted models).
func noSource() modelSource {
	// Nothing in it.
	return modelSource{}
} // end of noSource
