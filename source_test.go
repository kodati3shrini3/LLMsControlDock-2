package main

import (
	// bytes searches the CSV file.
	"bytes"
	// strings searches the pages.
	"strings"
	// testing runs the checks.
	"testing"
	// time gives the time of a file.
	"time"
) // end of imports

// TestSourceParse checks the label and the page address read from a model name, and that an odd name never makes an address.
func TestSourceParse(t *testing.T) {
	// Each case is a name, the label and the page it must give.
	for _, c := range []struct {
		// name is the model name.
		name string
		// label is the label in English.
		label string
		// page is the page address, or empty.
		page string
	}{
		// Hugging Face, as it appears on the monitor (the tag is not part of the page).
		{"hf.co/NeoRoth/nemotron-3-embed-1b-gguf:F16", sourceHuggingFace, "https://huggingface.co/NeoRoth/nemotron-3-embed-1b-gguf"},
		// The long Hugging Face address, in capitals.
		{"HuggingFace.co/a/b:Q4", sourceHuggingFace, "https://huggingface.co/a/b"},
		// A person or group on ollama.com.
		{"rjmalagon/gte-qwen2-instruct:1.5b-f16", sourceCommunity, "https://ollama.com/rjmalagon/gte-qwen2-instruct"},
		// A plain library name with a tag.
		{"gemma4:e4b", sourceLibrary, "https://ollama.com/library/gemma4"},
		// A plain library name with no tag.
		{"smollm2", sourceLibrary, "https://ollama.com/library/smollm2"},
		// Ollama's own address with the library folder.
		{"registry.ollama.ai/library/llama3:8b", sourceLibrary, "https://ollama.com/library/llama3"},
		// Ollama's own address with a person's folder.
		{"registry.ollama.ai/someone/model:1b", sourceCommunity, "https://ollama.com/someone/model"},
		// Another registry: a label but no page.
		{"registry.example.org/team/model", sourceOther, ""},
		// Two parts where the first is an address: no page.
		{"registry.example.org/model", sourceOther, ""},
		// Four parts: no page.
		{"a/b/c/d", sourceOther, ""},
		// An odd character is never put into an address.
		{"evil/na me?x=1", sourceCommunity, ""},
		// A formula-like name (it has a slash) gets no address.
		{"=cmd|' /C calc'!A0", sourceCommunity, ""},
	} {
		// Work it out.
		label, page := sourceParse(c.name)
		// Compare.
		if label != c.label || page != c.page {
			// Report.
			t.Errorf("sourceParse(%q) = %q, %q; want %q, %q", c.name, label, page, c.label, c.page)
		} // end of the comparison
	} // end of the case loop
} // end of TestSourceParse

// TestSourceForIsTranslated checks the labels and help texts in all three languages and that the address does not change.
func TestSourceForIsTranslated(t *testing.T) {
	// The words that must exist in German and French.
	for _, ph := range []string{sourceHuggingFace, sourceCommunity, sourceLibrary, sourceOther} {
		// Both languages.
		for _, code := range []string{"de", "fr"} {
			// The phrase must be there.
			if !hasPhrase(code, ph) {
				// Report it.
				t.Errorf("%s: no translation for %q", code, ph)
			} // end of the check
		} // end of the language loop
	} // end of the phrase loop
	// The words "Source:" and the note exist in all three languages.
	for _, code := range []string{"en", "de", "fr"} {
		// Both keys.
		for _, key := range []string{"src.label", "src.note"} {
			// It must not fall back to the key.
			if tr(code, key) == key || tr(code, key) == "" {
				// Report it.
				t.Errorf("%s: no text for %s", code, key)
			} // end of the check
		} // end of the key loop
	} // end of the loop
	// The same model in three languages: another label, the same page.
	en, de, fr := sourceFor("en", "gemma4:e4b"), sourceFor("de", "gemma4:e4b"), sourceFor("fr", "gemma4:e4b")
	// Three different labels.
	if en.Label == de.Label || en.Label == fr.Label || de.Label == fr.Label {
		// Report it.
		t.Errorf("labels are not three different words: %q %q %q", en.Label, de.Label, fr.Label)
	} // end of the label check
	// One page.
	if en.URL != de.URL || en.URL != fr.URL || en.URL == "" {
		// Report it.
		t.Errorf("the page differs between languages: %q %q %q", en.URL, de.URL, fr.URL)
	} // end of the page check
} // end of TestSourceForIsTranslated

// TestSourceOnTheMainPage checks the source tag and its link on the table, and that it comes first.
func TestSourceOnTheMainPage(t *testing.T) {
	// The page with the real models.
	body := pageFor(t, fullOllama(t, realModels, realPsBody))
	// What must be there: the library link of a plain name, opened safely in a new window.
	for _, want := range []string{`<a class="srclink" href="https://ollama.com/library/medgemma"`, `target="_blank" rel="noopener noreferrer"`, `>Ollama library<span class="sr-only"> (opens in a new window)</span></a>`, `href="https://ollama.com/rjmalagon/gte-qwen2-instruct"`} {
		// Look for it.
		if !strings.Contains(body, want) {
			// Report it.
			t.Errorf("the main page lacks %q", want)
		} // end of the look
	} // end of the loop
	// The source comes before the size tag in the same row.
	row := body[strings.Index(body, `<tr data-model="rjmalagon/gte-qwen2-instruct:1.5b-f16"`):]
	// Its heading cell.
	cell := row[:strings.Index(row, "</th>")]
	// The order.
	if !strings.Contains(cell, "Ollama user") || strings.Index(cell, "Ollama user") > strings.Index(cell, "Small model") {
		// Report it.
		t.Errorf("the source is not first in the tags of the community model")
	} // end of the order check
} // end of TestSourceOnTheMainPage

// TestSourceOnTuneModelfileAndCompare checks the source line on the Tune and Modelfile pages and under the name on the Compare page.
func TestSourceOnTuneModelfileAndCompare(t *testing.T) {
	// A fake Ollama and a rig.
	f := newPerfFake()
	// Build the rig.
	rig, _ := perfRig(t, f)
	// The Tune and Modelfile pages of an installed model.
	for _, path := range []string{"/gear", "/modelfile"} {
		// Fetch it.
		_, body, _ := perfPost(t, rig, path, "embed:1b")
		// The line with the word and the link.
		for _, want := range []string{`class="muted modelsource"`, "Source:", `href="https://ollama.com/library/embed"`, tr("en", "src.note")} {
			// Look for it.
			if !strings.Contains(body, want) {
				// Report.
				t.Errorf("%s lacks %q", path, want)
			} // end of the look
		} // end of the loop
	} // end of the page loop
	// Two tests so that the Compare page has rows.
	perfPost(t, rig, "/performance/run", "chat:1b")
	// The second.
	perfPost(t, rig, "/performance/run", "embed:1b")
	// The Compare page.
	_, body, _ := perfPost(t, rig, "/compare", "")
	// The source of each model under its name.
	for _, want := range []string{`href="https://ollama.com/library/chat"`, `href="https://ollama.com/library/embed"`} {
		// Look for it.
		if !strings.Contains(body, want) {
			// Report.
			t.Errorf("the Compare page lacks %q", want)
		} // end of the look
	} // end of the loop
} // end of TestSourceOnTuneModelfileAndCompare

// TestSourceInPDFAndCSV checks the source in the PDF text and as two columns of the CSV, in every language.
func TestSourceInPDFAndCSV(t *testing.T) {
	// The time of the files.
	when := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	// The runs of the report tests.
	runs := reportRuns()
	// Each language.
	for _, lang := range []string{"en", "de", "fr"} {
		// The page data in that language.
		p := buildCompare(runs, 0, nil, false)
		// Set the language and translate the rows.
		p.Lang = lang
		// Translate.
		p.localize()
		// The CSV.
		csvData := writeCompareCSV(p, when)
		// The two new columns in the header.
		if !bytes.Contains(csvData, []byte(",Source,Source page")) {
			// Report it.
			t.Errorf("%s: the CSV header lacks the source columns", lang)
		} // end of the header check
		// A page address in the file.
		if !bytes.Contains(csvData, []byte("https://ollama.com/")) {
			// Report it.
			t.Errorf("%s: the CSV has no source page", lang)
		} // end of the address check
		// The PDF.
		bodies, _ := pdfCheck(t, writeComparePDF(p, when))
		// Its text.
		text := flat(bodies)
		// The word "Source" in the language and an address.
		if !strings.Contains(text, strings.TrimSpace(tr(lang, "src.label"))) || !strings.Contains(text, "https://ollama.com/") {
			// Report it.
			t.Errorf("%s: the PDF lacks the source line", lang)
		} // end of the PDF check
	} // end of the language loop
} // end of TestSourceInPDFAndCSV
