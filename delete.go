// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// bytes holds the finished page.
	// context lets a request be cancelled or given a deadline.
	"context"
	// embed lets the delete page template be stored inside the executable (the blank name means we only need its side effect).
	_ "embed"
	// fmt builds formatted text.
	"fmt"
	// html/template builds HTML and escapes every inserted value.
	"html/template"
	// log prints messages to the terminal.
	// net/http provides requests and status codes.
	"net/http"
	// net/url holds the parsed address type.
	"net/url"
	// strings trims and lowers the typed word.
	"strings"
	// time provides durations and the deletion stamp.
	"time"
) // end of imports

// deleteTemplateText is the delete page template, stored inside the executable at build time.
//
//go:embed web/delete.html
var deleteTemplateText string

// deleteTimeout is how long the delete request may take; removing a big model's files can take a moment.
const deleteTimeout = 30 * time.Second

// deleteModel asks Ollama to remove one model from the disk (the documented DELETE /api/delete request).
func deleteModel(ctx context.Context, base *url.URL, name string, timeout time.Duration) error {
	// Send the request with the DELETE method.
	status, err := sendJSON(ctx, http.MethodDelete, base, "api/delete", timeout, map[string]any{"model": name})
	// No answer at all.
	if err != nil {
		// Pass the safe error on.
		return err
	} // end of the send check
	// Status 200 means Ollama removed it.
	if status == http.StatusOK {
		// Done.
		return nil
	} // end of the success case
	// Status 404 means Ollama does not know the name (it may have been removed by someone else a moment ago).
	if status == http.StatusNotFound {
		// Say so in words.
		return fmt.Errorf("Ollama does not have a model with this name (status 404)")
	} // end of the 404 case
	// Any other status.
	return fmt.Errorf("Ollama answered the delete request with status %d", status)
} // end of deleteModel

// snapView is one snapshot, ready to be drawn on the history page.
type snapView struct {
	// When is the deletion time in words.
	When string
	// SizeText is the size then.
	SizeText string
	// Digest is the fingerprint then.
	Digest string
	// Params are the inference parameters then; empty means none were set.
	Params []snapParam
	// File is the file the snapshot is kept in.
	File string
} // end of snapView

// deletePage is everything the delete page template can show.
type deletePage struct {
	// Kind says which version of the page to draw: confirm, busy, done, gone, restore, forgotten, error.
	Kind string
	// Model is the model name.
	Model string
	// SizeText is the size on disk in words, for example "4.7 GB".
	SizeText string
	// When is the deletion time in words (restore page).
	When string
	// Digest is the model's fingerprint as remembered (restore page).
	Digest string
	// Remaining is the time left before Ollama unloads the model by itself (busy page).
	Remaining string
	// Seconds is the same time in seconds, for the ticking timer; 0 means no ticking timer.
	Seconds int
	// Mismatch is true when the typed name did not match (busy page after a failed force delete).
	Mismatch bool
	// Detail is the plain reason shown on the error page.
	Detail string
	// Note carries a warning that does not stop the work (for example, the list could not be saved).
	Note string
	// SnapText says, before deleting, what will be kept about the model's inference parameters (or that nothing can be kept).
	SnapText string
	// SnapClass is "ok" for good news and "warn" for a caution.
	SnapClass string
	// SnapFile is the snapshot file that was saved (done page); empty when none was saved.
	SnapFile string
	// SnapErr is why no snapshot was saved (done page); empty when it was saved.
	SnapErr string
	// SnapCount is how many parameter snapshots are kept for the model (restore page).
	SnapCount int
	// Snaps are the snapshots of the model, newest first (history page).
	Snaps []snapView
	// LibText is what the check of the Ollama library found, in words (empty when no check was made).
	LibText string
	// LibClass is "ok" for good news and "warn" for a caution; it decides how the note is drawn.
	LibClass string
	// ShowPull is false when the library has no such model, so the page does not offer a command that must fail.
	ShowPull bool
	// Theme is the saved theme choice, as on the main page.
	Theme string
	// Lang is the chosen language code (en, de or fr).
	Lang string
	// Size is the saved text size, medium, or empty for the browser's own size.
	Size string
	// Token is the page token for the forms on this page.
	Token string
} // end of deletePage

// deleteWordOK says whether the typed text is the word that confirms a delete: the English word is accepted in every language, and so is the word of the chosen language; capital letters and spaces around it do not matter.
func deleteWordOK(lang, typed string) bool {
	// Compare in lower case, without spaces around the word.
	w := strings.ToLower(strings.TrimSpace(typed))
	// The English word, in every language.
	if w == "delete" {
		// Accepted.
		return true
	} // end of the English word
	// The word of the chosen language (the same word again in English).
	return w == strings.ToLower(tr(lang, "delete.word"))
} // end of deleteWordOK

// deleteSite holds what the six delete handlers share: where Ollama is, the page token, the lists, and the page template.
type deleteSite struct {
	// addr is where Ollama listens.
	addr ollamaAddress
	// token is the page token that every form must carry.
	token string
	// store is the list of deleted models.
	store *deletedStore
	// hist keeps the parameter snapshots.
	hist *historyStore
	// page is the template of the delete pages.
	page *template.Template
} // end of deleteSite

// newDeleteSite reads the template once; Must stops the program at start-up if the template is broken, which a test would catch first.
func newDeleteSite(addr ollamaAddress, token string, store *deletedStore, hist *historyStore) *deleteSite {
	// The template.
	page := template.Must(template.New("delete").Funcs(i18nFuncs).Parse(deleteTemplateText + langbarTemplateText))
	// The finished site.
	return &deleteSite{addr: addr, token: token, store: store, hist: hist, page: page}
} // end of newDeleteSite

// readForm runs the form checks all model forms share (one copy, in load.go); ok is false when a refusal was already sent.
func (s *deleteSite) readForm(w http.ResponseWriter, r *http.Request) (string, bool) {
	// The shared checks: origin, size, token and model name.
	return readModelForm(w, r, s.token)
} // end of readForm

// show builds the page in memory first, so a template error produces a clean 500 and not a half page.
func (s *deleteSite) show(w http.ResponseWriter, r *http.Request, status int, data deletePage) {
	// Add what every version of the page needs.
	data.Theme, data.Token = themeFromRequest(r), s.token
	data.Lang = langFromRequest(r)
	// The saved text size, from the cookie; empty means the browser's own size.
	data.Size = sizeFromRequest(r)
	// Translate what Go built, on a copy, just before the page is drawn.
	data.localize()
	// Draw the page in the one shared place.
	renderPage(w, s.page, "delete page", data, pageOptions{Status: status, Policy: policyIf(data.Seconds > 0 || data.ShowPull, contentSecurityPolicyWithScript)})
} // end of show

// busyPage fills the "model is loaded, it may be in use" version, with the time left before Ollama unloads it by itself.
func busyPage(name string, size int64, l loadedModel, mismatch bool, now time.Time) deletePage {
	// Work out the time left.
	exp, expOK := l.expiresTime()
	// Build the page data.
	return deletePage{Kind: "busy", Model: name, SizeText: formatSize(size), Remaining: remainingText(now, exp, expOK), Seconds: remainingSeconds(now, exp, expOK), Mismatch: mismatch}
} // end of busyPage

// snapPlanWords words what will be kept about the model's inference parameters, for the warning page; the second answer is "ok" for good news and "warn" for a caution.
func snapPlanWords(plan snapshotPlan) (string, string) {
	// No folder, no snapshot.
	if plan.NoFolder {
		// Say so.
		return "Nothing about this model's inference parameters can be kept, because there is no history folder. " + plan.FolderNote, "warn"
	} // end of the folder check
	// Ollama did not tell.
	if plan.Unreadable {
		// Say so.
		return "Could not read this model's inference parameters just now, so they will not be kept if you delete it.", "warn"
	} // end of the show check
	// None set.
	if plan.Count == 0 {
		// Say so.
		return "This model has no tuned inference parameters. A note saying so is kept in the history folder.", "ok"
	} // end of the none case
	// Some set.
	return fmt.Sprintf("Before deleting, a snapshot of its %d inference parameter(s) is saved in the history folder. After a restore, Restore, then View history, shows them.", plan.Count), "ok"
} // end of snapPlanWords

// withLib asks the Ollama library, read-only, about this model and adds the answer in words to the page; phase is "delete" or "restore". Only the model name leaves this computer.
func (s *deleteSite) withLib(r *http.Request, p deletePage, name, digest, phase string) deletePage {
	// Ask the library.
	state := lookInLibrary(r.Context(), name, digest)
	// Word the answer.
	p.LibText, p.LibClass = libraryNote(state, phase)
	// A command that is certain to fail is not offered.
	p.ShowPull = state != libMissing
	// Before deleting, also say what will be kept about the model's parameters.
	if phase == "delete" {
		// Plan the snapshot with the backend, which writes nothing, and word it.
		p.SnapText, p.SnapClass = snapPlanWords(planSnapshot(r.Context(), s.addr.URL, name, s.hist))
	} // end of the delete phase
	// Hand the page back.
	return p
} // end of withLib

// look asks the backend, right now, what is installed and what is loaded; the loaded entry has an empty name when the model is not loaded. It shows the error or "gone" page itself when it cannot go on, and then returns false.
func (s *deleteSite) look(w http.ResponseWriter, r *http.Request, name string) (installedModel, loadedModel, bool) {
	// The backend reads Ollama.
	res := lookAtModel(r.Context(), s.addr.URL, name)
	// Turn the backend's answer into a page when it cannot go on.
	switch res.Outcome {
	// Ollama could not be read: show the plain reason.
	case outcomeReadFailed:
		// The error page.
		s.show(w, r, http.StatusBadGateway, deletePage{Kind: "error", Model: name, Detail: res.Detail})
		// Stop here.
		return installedModel{}, loadedModel{}, false
	// It is not installed (any more): say so, with no delete button.
	case outcomeNotInstalled:
		// That page.
		s.show(w, r, http.StatusOK, deletePage{Kind: "gone", Model: name})
		// Stop here.
		return installedModel{}, loadedModel{}, false
	} // end of the outcome choice
	// Hand back the facts and say no page has been sent yet.
	return res.Model, res.Loaded, true
} // end of look

// doneNote words the warning for the done page: the model is deleted, but the list of deleted models could not be saved.
func doneNote(rememberErr error) string {
	// The list was saved.
	if rememberErr == nil {
		// Nothing to say.
		return ""
	} // end of the saved case
	// Say so in words.
	return "The model is deleted, but this monitor could not remember it, so there will be no Restore row. " + rememberErr.Error()
} // end of doneNote

// donePage words the page shown after a delete that worked.
func donePage(m installedModel, res deleteRun) deletePage {
	// Why no snapshot was kept, in words.
	snapErr := res.SnapErr
	// Ollama did not tell the parameters.
	if res.SnapUnreadable {
		// Say so.
		snapErr = "Ollama could not tell this model's inference parameters."
	} // end of the unreadable case
	// The page.
	return deletePage{Kind: "done", Model: m.Name, SizeText: formatSize(m.Size), Note: doneNote(res.RememberErr), SnapFile: res.SnapFile, SnapErr: snapErr}
} // end of donePage

// doDelete asks the backend to delete the model, and shows the result page.
func (s *deleteSite) doDelete(w http.ResponseWriter, r *http.Request, m installedModel) {
	// The backend keeps the parameters, deletes, verifies and remembers.
	res := runDelete(r.Context(), s.addr.URL, m, s.store, s.hist, time.Now())
	// Turn the backend's answer into a page.
	switch res.Outcome {
	// Ollama could not be read, or refused: show the plain reason.
	case outcomeReadFailed:
		// The error page.
		s.show(w, r, http.StatusBadGateway, deletePage{Kind: "error", Model: m.Name, Detail: res.Detail})
		// Stop here.
		return
	// Still listed: say so honestly.
	case outcomeStillInstalled:
		// The error page with the plain reason.
		s.show(w, r, http.StatusOK, deletePage{Kind: "error", Model: m.Name, Detail: "Ollama accepted the request, but the model is still listed. Reload the monitor page in a moment to check."})
		// Stop here.
		return
	} // end of the outcome choice
	// Done.
	s.show(w, r, http.StatusOK, donePage(m, res))
} // end of doDelete

// the answers of confirmStep and forceStep: what the handler must do next.
const (
	// stepBusy shows the page for a loaded model; nothing is deleted.
	stepBusy = "busy"
	// stepBusyMismatch shows the page for a loaded model, with the note that the typed name did not match; nothing is deleted.
	stepBusyMismatch = "busy-mismatch"
	// stepWarn shows the normal warning; nothing is deleted.
	stepWarn = "warn"
	// stepWarnMismatch shows the normal warning with the note about the word; nothing is deleted.
	stepWarnMismatch = "warn-mismatch"
	// stepDelete deletes the model.
	stepDelete = "delete"
)

// confirmStep decides what the confirm button does: a loaded model is never deleted by it, and the word must have been typed.
func confirmStep(loaded, wordOK bool) string {
	// Loaded in the meantime: this button must not delete it.
	if loaded {
		// Show the busy version.
		return stepBusy
	} // end of the loaded case
	// Without the word nothing is deleted and the warning is shown again.
	if !wordOK {
		// The warning, with the note about the word.
		return stepWarnMismatch
	} // end of the word check
	// Both conditions are met.
	return stepDelete
} // end of confirmStep

// forceStep decides what the force button does: only the exact name deletes, whether or not the model is still loaded.
func forceStep(loaded bool, typed, name string) string {
	// The typed name must match exactly.
	if typed == name {
		// Delete it.
		return stepDelete
	} // end of the name check
	// Still loaded: the busy version again, with a note.
	if loaded {
		// Busy again.
		return stepBusyMismatch
	} // end of the loaded case
	// No longer loaded: the normal warning.
	return stepWarn
} // end of forceStep

// ask is the first step: it re-checks Ollama and shows the right warning; it never deletes anything.
func (s *deleteSite) ask(w http.ResponseWriter, r *http.Request) {
	// Run the shared checks.
	name, ok := s.readForm(w, r)
	// A refusal was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the checks
	// Ask Ollama what is installed and loaded right now.
	m, l, ok := s.look(w, r, name)
	// A page was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the look check
	// Loaded means it may be in use: Hold or Force delete.
	if l.Name == name {
		// Show the busy version.
		s.show(w, r, http.StatusOK, s.withLib(r, busyPage(name, m.Size, l, false, time.Now()), name, m.Digest, "delete"))
		// Stop here.
		return
	} // end of the loaded case
	// Not loaded: the normal warning.
	s.show(w, r, http.StatusOK, s.withLib(r, deletePage{Kind: "confirm", Model: name, SizeText: formatSize(m.Size)}, name, m.Digest, "delete"))
} // end of ask

// confirm is the second step for a model that is not loaded; if it has been loaded meanwhile, it goes back to the busy version.
func (s *deleteSite) confirm(w http.ResponseWriter, r *http.Request) {
	// Run the shared checks.
	name, ok := s.readForm(w, r)
	// A refusal was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the checks
	// Look again.
	m, l, ok := s.look(w, r, name)
	// A page was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the look check
	// Decide from what Ollama says now and from what was typed.
	switch confirmStep(l.Name == name, deleteWordOK(langFromRequest(r), r.PostFormValue("typed"))) {
	// Loaded in the meantime: the busy version.
	case stepBusy:
		// Show it.
		s.show(w, r, http.StatusOK, s.withLib(r, busyPage(name, m.Size, l, false, time.Now()), name, m.Digest, "delete"))
	// The word was not typed: the same warning page, with the note about the word.
	case stepWarnMismatch:
		// Show it.
		s.show(w, r, http.StatusOK, s.withLib(r, deletePage{Kind: "confirm", Model: name, SizeText: formatSize(m.Size), Mismatch: true}, name, m.Digest, "delete"))
	// Everything is in order: delete it.
	case stepDelete:
		// Delete.
		s.doDelete(w, r, m)
	} // end of the decision
} // end of confirm

// force deletes a model that is loaded, but only when its exact name was typed.
func (s *deleteSite) force(w http.ResponseWriter, r *http.Request) {
	// Run the shared checks.
	name, ok := s.readForm(w, r)
	// A refusal was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the checks
	// Look again.
	m, l, ok := s.look(w, r, name)
	// A page was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the look check
	// Decide from what Ollama says now and from what was typed.
	switch forceStep(l.Name == name, r.PostFormValue("typed"), name) {
	// The name did not match and it is still loaded: busy again, with a note.
	case stepBusyMismatch:
		// Show it.
		s.show(w, r, http.StatusOK, s.withLib(r, busyPage(name, m.Size, l, true, time.Now()), name, m.Digest, "delete"))
	// The name did not match and it is no longer loaded: the normal warning.
	case stepWarn:
		// Show it.
		s.show(w, r, http.StatusOK, s.withLib(r, deletePage{Kind: "confirm", Model: name, SizeText: formatSize(m.Size)}, name, m.Digest, "delete"))
	// The exact name was typed: delete it.
	case stepDelete:
		// Delete.
		s.doDelete(w, r, m)
	} // end of the decision
} // end of force

// restore (Phase 1) only explains how to bring a deleted model back; it changes nothing.
func (s *deleteSite) restore(w http.ResponseWriter, r *http.Request) {
	// Run the shared checks.
	name, ok := s.readForm(w, r)
	// A refusal was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the checks
	// The monitor must remember this name.
	d, found := s.store.find(name)
	// Unknown name.
	if !found {
		// Say so.
		s.show(w, r, http.StatusOK, deletePage{Kind: "forgotten", Model: name})
		// Stop here.
		return
	} // end of the unknown case
	// Show the information page.
	s.show(w, r, http.StatusOK, s.withLib(r, deletePage{Kind: "restore", Model: d.Name, SizeText: formatSize(d.Size), Digest: d.Digest, SnapCount: len(s.hist.list(d.Name)), When: d.DeletedAt.Local().Format("2 Jan 2006 15:04 MST")}, d.Name, d.Digest, "restore"))
} // end of restore

// forget removes the greyed row, without touching Ollama.
func (s *deleteSite) forget(w http.ResponseWriter, r *http.Request) {
	// Run the shared checks.
	name, ok := s.readForm(w, r)
	// A refusal was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the checks
	// Remove it from the list.
	if err := s.store.forget(name); err != nil {
		// Show the plain reason.
		s.show(w, r, http.StatusInternalServerError, deletePage{Kind: "error", Model: name, Detail: err.Error()})
		// Stop here.
		return
	} // end of the save check
	// Done.
	s.show(w, r, http.StatusOK, deletePage{Kind: "forgotten", Model: name})
} // end of forget

// snapViews turns the stored snapshots into what the history page draws, in the same order.
func snapViews(list []paramSnapshot) []snapView {
	// The views.
	var views []snapView
	// One per snapshot.
	for _, sn := range list {
		// Add it.
		views = append(views, snapView{When: sn.DeletedAt.Local().Format("2 Jan 2006 15:04:05 MST"), SizeText: formatSize(sn.Size), Digest: sn.Digest, Params: sn.Parameters, File: sn.File})
	} // end of the loop
	// All of them.
	return views
} // end of snapViews

// viewHistory lists the snapshots of one model; it only reads and changes nothing.
func (s *deleteSite) viewHistory(w http.ResponseWriter, r *http.Request) {
	// Run the shared checks.
	name, ok := s.readForm(w, r)
	// A refusal was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the checks
	// Show the page.
	s.show(w, r, http.StatusOK, deletePage{Kind: "history", Model: name, Snaps: snapViews(s.hist.list(name))})
} // end of viewHistory

// deleteHandlers builds the handlers: ask (changes nothing), confirm, force, restore (information only), forget, and viewHistory (read-only list of the parameter snapshots).
func deleteHandlers(addr ollamaAddress, token string, store *deletedStore, hist *historyStore) (ask, confirm, force, restore, forget, viewHistory http.HandlerFunc) {
	// What the six share.
	s := newDeleteSite(addr, token, store, hist)
	// Hand the six back.
	return s.ask, s.confirm, s.force, s.restore, s.forget, s.viewHistory
} // end of deleteHandlers
