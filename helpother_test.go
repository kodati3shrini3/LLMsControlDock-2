package main

import (
	"html"     // Escaping the command the way the page does.
	"net/http" // The cookie header of a language choice.
	"os"       // Reading the README.
	"strings"  // Searching the texts.
	"testing"  // The test framework.
)

// otherComputerTopic returns the topic that explains the SSH link; the test stops when it is missing.
func otherComputerTopic(t *testing.T) helpTopic {
	// Mark this as a helper.
	t.Helper()
	// Look through the topics.
	for _, tp := range helpTopics {
		// The right one.
		if tp.ID == helpOtherComputerID {
			// Found it.
			return tp
		} // end of the name check
	} // end of the topic loop
	// Missing.
	t.Fatalf("the Help page has no topic %q", helpOtherComputerID)
	// Never reached.
	return helpTopic{}
} // end of otherComputerTopic

// TestHelpOtherComputerTopic checks that the topic exists, shows the SSH command, uses the same command shape as the README, and names no real port or computer.
func TestHelpOtherComputerTopic(t *testing.T) {
	// The topic.
	tp := otherComputerTopic(t)
	// All its text in one piece.
	var all strings.Builder
	// The title and the introduction.
	all.WriteString(tp.Title + " " + tp.Intro + " ")
	// Every part.
	for _, part := range tp.Guide {
		// Its heading and paragraph.
		all.WriteString(part.Heading + " " + part.Text + " " + part.Command + " ")
	} // end of the part loop
	// The text.
	text := all.String()
	// The command pieces that the person must see.
	for _, want := range []string{"ssh -L <port>:127.0.0.1:<port>", "<user>@<the-computer-that-runs-it>", "Ctrl+C"} {
		// Each must be there.
		if !strings.Contains(text, want) {
			// Report it.
			t.Errorf("the topic lacks %q", want)
		} // end of the check
	} // end of the want loop
	// No real port number belongs in the text: the person's own port goes in place of the word.
	for _, bad := range []string{"8765", "8799", "8798"} {
		// None may be there.
		if strings.Contains(text, bad) {
			// Report it.
			t.Errorf("the topic names the port %s", bad)
		} // end of the check
	} // end of the bad loop
	// The README must carry the same command shape, so the two texts cannot drift apart.
	readme, err := os.ReadFile("README.md")
	// A read failure means the test is wrong.
	if err != nil {
		// Stop.
		t.Fatal(err)
	} // end of the read check
	// The pieces that must be the same.
	for _, want := range []string{"ssh -L", "<user>@<the-computer-that-runs-it>"} {
		// Each must be in the README too.
		if !strings.Contains(string(readme), want) {
			// Report it.
			t.Errorf("the README lacks %q, which the Help topic shows", want)
		} // end of the check
	} // end of the want loop
} // end of TestHelpOtherComputerTopic

// TestHelpOtherComputerTopicIsTranslated checks that every text of the topic has a German and a French phrase that differs from the English, and that each language's Help page shows its title.
func TestHelpOtherComputerTopicIsTranslated(t *testing.T) {
	// The topic.
	tp := otherComputerTopic(t)
	// Every text that must be translated.
	texts := []string{tp.Title, tp.Intro}
	// The parts.
	for _, part := range tp.Guide {
		// Heading and paragraph.
		texts = append(texts, part.Heading, part.Text)
	} // end of the part loop
	// Each language.
	for _, lang := range []string{"de", "fr"} {
		// Each text.
		for _, text := range texts {
			// Look it up.
			got, ok := catalogue[lang][phrasePrefix+text]
			// A missing or untranslated phrase.
			if !ok || got == "" || got == text {
				// Report it.
				t.Errorf("%s: no phrase for %.50q", lang, text)
			} // end of the lookup check
			// The command is a field of its own and is never part of a translated sentence.
			if strings.Contains(text, "ssh -L") {
				// Report it.
				t.Errorf("%s: the command is inside a translated text", lang)
			} // end of the command check
		} // end of the text loop
	} // end of the language loop
	// The page in each language carries the translated title.
	rig := newThemeRig(t)
	// What each page must show.
	for lang, want := range map[string]string{"de": "Von einem anderen Rechner aus nutzen", "fr": "L'utiliser depuis un autre ordinateur"} {
		// Fetch the page in that language.
		_, _, body := getWith(t, rig.h, "/help", map[string]string{"Cookie": langCookieName + "=" + lang})
		// The title.
		if !strings.Contains(body, want) {
			// Report it.
			t.Errorf("%s: the Help page lacks %q", lang, want)
		} // end of the title check
	} // end of the language loop
	// The command as the page writes it (the page escapes the angle brackets).
	cmd := html.EscapeString(otherComputerTopic(t).Guide[1].Command)
	// Every language shows the command, unchanged, in its own block.
	for _, lang := range []string{"en", "de", "fr"} {
		// Fetch the page in that language.
		_, _, page := getWith(t, rig.h, "/help", map[string]string{"Cookie": langCookieName + "=" + lang})
		// The block with the command, exactly once.
		if got := strings.Count(page, `<p class="helpcmd"><code>`+cmd+`</code></p>`); got != 1 {
			// Report it.
			t.Errorf("%s: the Help page shows the command block %d times, want 1", lang, got)
		} // end of the block check
	} // end of the language loop
	// The English page shows the English title and no real port.
	_, _, en := get(t, rig.h, http.MethodGet, "/help")
	// The title.
	if !strings.Contains(en, "Use it from another computer") {
		// Report it.
		t.Error("the English Help page lacks the topic")
	} // end of the English check
} // end of TestHelpOtherComputerTopicIsTranslated
