// Package main tells Go that this test file belongs to the same program as delete.go.
package main

import ( // import lists the packages this test file uses.
	// net/http provides status codes.
	"net/http"
	// strings searches the page text.
	"strings"
	// testing runs the checks.
	"testing"
) // end of the import list

// TestDeleteWarningAsksForTheWord checks that the warning page has the field for the word, in each language, and that the Yes form carries it.
func TestDeleteWarningAsksForTheWord(t *testing.T) {
	// The words each language shows, in the sentence and in the box.
	cases := map[string][]string{
		// English.
		"en": {`name="typed"`, "To confirm, type the word delete in the box:", `placeholder="delete"`},
		// German.
		"de": {`name="typed"`, "Zur Bestätigung geben Sie das Wort löschen in das Feld ein:", `placeholder="löschen"`},
		// French.
		"fr": {`name="typed"`, "Pour confirmer, saisissez le mot supprimer dans le champ", `placeholder="supprimer"`},
	} // end of the cases
	// Check each language.
	for lang, wants := range cases {
		// A fresh rig, because a rig is cheap and shares nothing.
		rig, f, _ := delRig(t)
		// The warning page.
		status, body := gearPostLang(t, rig, lang, "/delete", "alpha:1b")
		// It must be there.
		if status != http.StatusOK {
			// Stop the test.
			t.Fatalf("%s: status %d", lang, status)
		} // end of the status check
		// The words.
		wantsIn(t, lang+" warning", body, wants)
		// Showing the warning deletes nothing.
		if f.calls() != 0 {
			// Report it.
			t.Errorf("%s: the warning page sent %d delete requests", lang, f.calls())
		} // end of the call check
	} // end of the languages
} // end of TestDeleteWarningAsksForTheWord

// TestDeleteNeedsTheWord checks that nothing is deleted without the word, and that the warning comes back with a note.
func TestDeleteNeedsTheWord(t *testing.T) {
	// No word, an empty word, the wrong word, the model name, and a part of the word.
	for _, typed := range []string{"", "   ", "yes", "alpha:1b", "dele", "deleted", "delete it"} {
		// A fresh rig.
		rig, f, _ := delRig(t)
		// Confirm with that text; the absent field is an empty text.
		status, body := gearPostLang(t, rig, "en", "/delete/confirm", "alpha:1b", "typed", typed)
		// The warning page again, not a result.
		if status != http.StatusOK || !strings.Contains(body, "The word did not match, so nothing was deleted.") || !strings.Contains(body, `action="/delete/confirm"`) {
			// Report it.
			t.Errorf("typed %q: unexpected page (status %d)", typed, status)
		} // end of the page check
		// The result page must not be shown.
		if strings.Contains(body, "Done.") {
			// Report it.
			t.Errorf("typed %q: the page says done", typed)
		} // end of the done check
		// Nothing reached Ollama.
		if f.calls() != 0 {
			// Report it.
			t.Errorf("typed %q: %d delete requests reached Ollama", typed, f.calls())
		} // end of the call check
	} // end of the loop
	// A request with no field at all is refused in the same way.
	rig, f, _ := delRig(t)
	// Post without the typed field.
	status, body := gearPostLang(t, rig, "en", "/delete/confirm", "alpha:1b")
	// The warning page again.
	if status != http.StatusOK || !strings.Contains(body, "did not match") || f.calls() != 0 {
		// Report it.
		t.Errorf("no field: status %d, %d delete requests", status, f.calls())
	} // end of the no-field check
} // end of TestDeleteNeedsTheWord

// TestDeleteWordForms checks which spellings delete: the English word everywhere, the local word in its language, capitals and spaces ignored; and that another language's word does not.
func TestDeleteWordForms(t *testing.T) {
	// Each case: language, typed text, and whether the model must be deleted.
	cases := []struct {
		// lang is the language cookie.
		lang string
		// typed is what the person typed.
		typed string
		// deletes says whether the delete must go through.
		deletes bool
	}{
		// The English word in English, with capitals and spaces.
		{"en", "delete", true}, {"en", "  DELETE ", true}, {"en", "Delete", true},
		// The English word in the other languages.
		{"de", "delete", true}, {"fr", "delete", true},
		// The local words, with capitals and spaces.
		{"de", "löschen", true}, {"de", " LÖSCHEN ", true}, {"fr", "supprimer", true}, {"fr", "Supprimer ", true},
		// The word of another language does not count.
		{"en", "löschen", false}, {"en", "supprimer", false}, {"de", "supprimer", false}, {"fr", "löschen", false},
	} // end of the cases
	// Run each.
	for _, c := range cases {
		// A fresh rig.
		rig, f, _ := delRig(t)
		// Confirm.
		_, body := gearPostLang(t, rig, c.lang, "/delete/confirm", "alpha:1b", "typed", c.typed)
		// What happened.
		deleted := f.calls() == 1
		// It must be as expected.
		if deleted != c.deletes {
			// Report it.
			t.Errorf("%s typed %q: deleted=%v, want %v", c.lang, c.typed, deleted, c.deletes)
		} // end of the check
		// A refusal shows the warning again, not a result.
		if !c.deletes && strings.Contains(body, "Deleted <code>") {
			// Report it.
			t.Errorf("%s typed %q: a result page was shown", c.lang, c.typed)
		} // end of the page check
	} // end of the loop
} // end of TestDeleteWordForms

// TestDeleteWordDoesNotSkipTheLoadedCheck checks that a loaded model still gets the busy page first, even when the word is typed.
func TestDeleteWordDoesNotSkipTheLoadedCheck(t *testing.T) {
	// A rig where beta:7b is loaded.
	rig, f, _ := delRig(t)
	// Confirm with the word for the loaded model.
	_, body := gearPostLang(t, rig, "en", "/delete/confirm", "beta:7b", "typed", "delete")
	// The busy page, and nothing deleted.
	if !strings.Contains(body, "loaded right now") || f.calls() != 0 {
		// Report it.
		t.Errorf("loaded model: %d delete requests; busy page shown: %v", f.calls(), strings.Contains(body, "loaded right now"))
	} // end of the check
} // end of TestDeleteWordDoesNotSkipTheLoadedCheck
