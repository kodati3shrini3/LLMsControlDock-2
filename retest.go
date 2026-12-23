// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// bytes builds a page in memory first.
	// context carries the cancel signal of the background job.
	"context"
	// embed stores the page template inside the executable (the blank name means only the side effect is needed).
	_ "embed"
	// fmt builds the texts.
	"fmt"
	// html/template fills the page and escapes every value.
	"html/template"
	// log reports a template problem to the person running the program.
	// net/http provides requests and status codes.
	"net/http"
	// net/url holds the values of a submitted form.
	"net/url"
	// strings tidies the form values.
	"strings"
	// sync protects the job that the background work and the pages share.
	"sync"
	// time gives the clock for the finishing time.
	"time"
) // end of imports

// retestTemplateText is the page of the group re-test, stored inside the executable at build time.
//
//go:embed web/retest.html
var retestTemplateText string

// maxRetestModels is the most models one group re-test may hold; a real group is far smaller.
const maxRetestModels = 40

// maxRetestTitle is the longest group title the forms accept; the title is only shown back, never used.
const maxRetestTitle = 200

// retestFormLimit is the most form data a re-test request may carry (40 names of up to 200 characters, and the rest).
const retestFormLimit = 16 * 1024

// testLock lets only one performance test run at a time: two would disturb each other's figures. The single test and the group re-test share it.
var testLock sync.Mutex

// retestRow is one model on the pages of the group re-test.
type retestRow struct {
	// Name is the model name.
	Name string
	// Last is the time of its latest saved test, or a note that there is none.
	Last string
	// CharsKnown says whether that test counted the characters of the answer (older tests did not).
	CharsKnown string
	// Will says, on the confirmation page, whether the model will be tested, with the reason when not.
	Will string
	// State is the progress word on the progress page: waiting, testing, done, failed, skipped or stopped.
	State string
	// Note is the reason for a skipped or failed model.
	Note string
	// Embedding is true for an embedding model (kept for the job).
	Embedding bool
	Digest    string // The fingerprint of the installed copy that will be tested.
	// Details are what Ollama reports about the model (kept for the job).
	Details modelDetails
} // end of retestRow

// retestJob is one group re-test: the models, how far it has got, and whether the person asked to stop after the current model.
type retestJob struct {
	// mu protects every field below, because the background work and the pages use them at the same time.
	mu sync.Mutex
	// Title is the group title, shown back to the person.
	Title string
	// Rows are the models in the order they are tested.
	Rows []retestRow
	// Running is true until the last model has been dealt with.
	Running bool
	// StopAsked is true after the person pressed the button to stop after the current model.
	StopAsked bool
	// Finished is when the job ended, in the person's time zone.
	Finished time.Time
} // end of retestJob

// retestPage is everything the re-test template needs.
type retestPage struct {
	// Theme is the colour scheme asked for in the address, or empty.
	Theme string
	// Lang is the chosen language code (en, de or fr).
	Lang string
	// Size is the saved text size, or empty.
	Size string
	// Token is the page token for the forms.
	Token string
	// Kind picks the part of the template: ask, status, nothing or error.
	Kind string
	// Title is the group title.
	Title string
	// TitleView is the title as shown on the page; the Title itself stays the English name of the group, because the form sends it back.
	TitleView string
	// Rows are the models.
	Rows []retestRow
	// WillCount is how many models will be tested.
	WillCount int
	// Running is true while the job runs.
	Running bool
	// StopAsked is true after the stop request.
	StopAsked bool
	// Done is true when the job has ended.
	Done bool
	// Finished is the time the job ended.
	Finished string
	// Counts is the sentence that sums up the progress.
	Counts string
	// CountParts are the short parts of that sentence, so each can be translated on its own.
	CountParts []string
	// Detail is the plain reason of an error.
	Detail string
	// Models are the names that the confirmation form passes on.
	Models []string
	// SittingHours is the number of hours within which tests count as made in one sitting, as the comparison page uses it.
	SittingHours int
} // end of retestPage

// latestRunOf finds the newest saved test of a model with the current prompt, or reports that there is none.
func latestRunOf(store *perfStore, name, kind string) (perfRun, bool) {
	// Newest first.
	for _, r := range store.forModel(name, kind) {
		// Only tests with the current prompt can be compared.
		if r.PromptVersion == perfPromptVersion {
			// Found it.
			return r, true
		} // end of the prompt check
	} // end of the loop
	// None.
	return perfRun{}, false
} // end of latestRunOf

// retestRows works out, for each wanted model, what the re-test would do now: the model must be installed, not loaded, and of a kind that can be tested; the second value is how many will be tested.
func retestRows(names []string, installed []installedModel, loaded []loadedModel, store *perfStore) ([]retestRow, int) {
	// The rows.
	rows := make([]retestRow, 0, len(names))
	// How many will be tested.
	will := 0
	// Go through the wanted models.
	for _, name := range names {
		// The row so far.
		row := retestRow{Name: name, Last: "not tested yet", CharsKnown: "no"}
		// Is it installed?
		m, found := findInstalled(installed, name)
		// Not installed: nothing to test.
		if !found {
			// The reason.
			row.Will = "No: no longer installed"
			// Keep the row.
			rows = append(rows, row)
			// Next model.
			continue
		} // end of the installed check
		// Which kind of test fits it.
		cat := categorize(m.Capabilities)
		// The kind name the store uses.
		kind := "generate"
		// An embedding model.
		if cat == categoryEmbedding {
			// Its kind.
			kind = "embedding"
			// It was kept for the job.
			row.Embedding = true
		} // end of the embedding check
		// Keep what Ollama reports for the test.
		row.Details = m.Details
		row.Digest = m.Digest // Kept so the saved test names the tested copy.
		// What the last test says.
		if last, ok := latestRunOf(store, name, kind); ok {
			// Its time.
			row.Last = formatTime(last.Time)
			// Embedding tests have no answer text, so the count does not apply.
			if kind == "embedding" {
				// Say so.
				row.CharsKnown = "not applicable"
			} else if last.AnswerChars > 0 {
				// The count is there.
				row.CharsKnown = "yes"
			} // end of the count check
		} else if kind == "embedding" {
			// Nothing saved, and the count does not apply.
			row.CharsKnown = "not applicable"
		} // end of the last-test check
		// A loaded model may be in use, so it is left alone.
		if _, ok := findLoaded(loaded, name); ok {
			// The reason.
			row.Will = "No: loaded in memory now"
			// Keep the row.
			rows = append(rows, row)
			// Next model.
			continue
		} // end of the loaded check
		// Only text, multimodal and embedding models can be tested.
		if cat != categoryEmbedding && cat != categoryText && cat != categoryMultimodal {
			// The reason.
			row.Will = "No: this kind of model cannot be tested"
			// Keep the row.
			rows = append(rows, row)
			// Next model.
			continue
		} // end of the kind check
		// It will be tested.
		row.Will = "Yes"
		// Count it.
		will++
		// Keep the row.
		rows = append(rows, row)
	} // end of the loop
	// Hand them back.
	return rows, will
} // end of retestRows

// countParts sums up the progress in short parts, one for each number above 0; the caller holds the lock. The part about the Stop button appears only when that button was pressed.
func (j *retestJob) countParts() []string {
	// The numbers.
	var done, failed, skipped, stopped, waiting int
	// Go through the rows.
	for _, r := range j.Rows {
		// Count by state.
		switch r.State {
		// Finished well.
		case "done":
			// One more.
			done++
		// Finished badly.
		case "failed":
			// One more.
			failed++
		// Left out.
		case "skipped":
			// One more.
			skipped++
		// Not started because of the stop request.
		case "stopped":
			// One more.
			stopped++
		// Still to do, or being tested.
		default:
			// One more.
			waiting++
		} // end of the state switch
	} // end of the loop
	// The parts, in reading order; the long one comes last so the sentence ends with it.
	var parts []string
	// Each number above 0 gets a part.
	for _, c := range []struct {
		// n is the number.
		n int
		// format is the English part.
		format string
	}{
		{done, "%d tested"},
		{failed, "%d failed"},
		{skipped, "%d skipped"},
		{waiting, "%d waiting"},
		{stopped, "%d not started because \"Stop after this model\" button was pressed"},
	} {
		// Only a number above 0 is shown.
		if c.n > 0 {
			// Add the part.
			parts = append(parts, fmt.Sprintf(c.format, c.n))
		} // end of the number check
	} // end of the part loop
	// A job always has a row, but a sentence is never empty.
	if len(parts) == 0 {
		// Nothing tested yet.
		parts = []string{"0 tested"}
	} // end of the empty check
	// The parts.
	return parts
} // end of countParts

// counts sums up the progress in one sentence: the parts, one after the other, and a full stop; the caller holds the lock.
func (j *retestJob) counts() string {
	// Join the parts.
	return strings.Join(j.countParts(), ", ") + "."
} // end of counts

// snapshot copies the job into a page under the lock, so the template never races the background work.
func (j *retestJob) snapshot(p retestPage) retestPage {
	// One at a time.
	j.mu.Lock()
	// Release at the end.
	defer j.mu.Unlock()
	// Copy what the page shows.
	p.Title, p.Running, p.StopAsked, p.Done = j.Title, j.Running, j.StopAsked, !j.Running
	// A copy of the rows, so later changes cannot reach the template.
	p.Rows = append([]retestRow(nil), j.Rows...)
	// The sentence.
	p.Counts, p.CountParts = j.counts(), j.countParts()
	// When it ended.
	if !j.Finished.IsZero() {
		// The time with its zone.
		p.Finished = formatTime(j.Finished)
	} // end of the finished check
	// Hand it back.
	return p
} // end of snapshot

// setState changes one row under the lock.
func (j *retestJob) setState(i int, state, note string) {
	// One at a time.
	j.mu.Lock()
	// Release at the end.
	defer j.mu.Unlock()
	// Change it.
	j.Rows[i].State, j.Rows[i].Note = state, note
} // end of setState

// stopAsked tells whether the person asked to stop after the current model.
func (j *retestJob) stopAsked() bool {
	// One at a time.
	j.mu.Lock()
	// Release at the end.
	defer j.mu.Unlock()
	// The answer.
	return j.StopAsked
} // end of stopAsked

// retestSite holds what the four re-test handlers share: where Ollama is, the page token, the store of results, the page template and the latest job.
type retestSite struct {
	// addr is where Ollama listens.
	addr ollamaAddress
	// token is the page token that every form must carry.
	token string
	// store holds the saved test results.
	store *perfStore
	// page is the template of the re-test pages.
	page *template.Template
	// mu protects current.
	mu sync.Mutex
	// current is the latest job, or nil when none was started since the monitor started.
	current *retestJob
} // end of retestSite

// newRetestSite reads the template once; Must stops the program at start-up if it is broken, which a test would catch first.
func newRetestSite(addr ollamaAddress, token string, store *perfStore) *retestSite {
	// The template.
	page := template.Must(template.New("retest").Funcs(i18nFuncs).Parse(retestTemplateText + langbarTemplateText))
	// The finished site.
	return &retestSite{addr: addr, token: token, store: store, page: page}
} // end of newRetestSite

// show builds the page in memory first, so a template error gives a clean 500 and not a half page.
func (s *retestSite) show(w http.ResponseWriter, r *http.Request, code int, p retestPage) {
	// Add what every page needs.
	p.Theme, p.Token, p.Size = themeFromRequest(r), s.token, sizeFromRequest(r)
	p.Lang = langFromRequest(r)
	// The shown texts in the chosen language, just before the page is drawn.
	p.localize()
	// The sitting limit of the comparison page, so the two pages never disagree.
	p.SittingHours = cmpSameSittingHours
	// Draw the page in the one shared place.
	renderPage(w, s.page, "re-test page", p, pageOptions{Status: code})
} // end of show

// parseRetestForm reads the title and the model names from a checked form; code is 0 when all is well, otherwise the status code and the short reason to send.
func parseRetestForm(form url.Values) (title string, names []string, code int, msg string) {
	// The title is only shown back; keep it short.
	title = strings.TrimSpace(form.Get("title"))
	// Too long.
	if len(title) > maxRetestTitle {
		// Refuse.
		return "", nil, http.StatusBadRequest, "bad title"
	} // end of the title check
	// Remember which names were seen, so each is kept once.
	seen := map[string]bool{}
	// Go through the fields.
	for _, n := range form["model"] {
		// A bad name.
		if n == "" || len(n) > maxModelNameLen {
			// Refuse.
			return "", nil, http.StatusBadRequest, "bad model name"
		} // end of the name check
		// Keep each name once.
		if !seen[n] {
			// Remember it.
			seen[n] = true
			// Keep it.
			names = append(names, n)
		} // end of the duplicate check
	} // end of the loop
	// Nothing to test, or far too much.
	if len(names) == 0 || len(names) > maxRetestModels {
		// Refuse.
		return "", nil, http.StatusBadRequest, "bad number of models"
	} // end of the count check
	// All good.
	return title, names, 0, ""
} // end of parseRetestForm

// readNames runs the shared form checks and returns the title and the model names; ok is false after a refusal was sent.
func (s *retestSite) readNames(w http.ResponseWriter, r *http.Request) (string, []string, bool) {
	// The checks every model form shares (same page, token); the single model field is not used here.
	r.Body = http.MaxBytesReader(w, r.Body, retestFormLimit)
	// Only the monitor's own page may ask.
	if !sameOrigin(r) {
		// Refuse.
		http.Error(w, "request did not come from this page", http.StatusForbidden)
		// Stop here.
		return "", nil, false
	} // end of the origin check
	// Read the form.
	if err := r.ParseForm(); err != nil {
		// Refuse.
		http.Error(w, "bad form", http.StatusBadRequest)
		// Stop here.
		return "", nil, false
	} // end of the form check
	// The token proves the form came from a page this monitor made.
	if !tokenValid(s.token, r.PostFormValue("token")) {
		// Refuse.
		http.Error(w, "bad token", http.StatusForbidden)
		// Stop here.
		return "", nil, false
	} // end of the token check
	// The title and the names.
	title, names, code, msg := parseRetestForm(r.PostForm)
	// A refusal.
	if code != 0 {
		// Send it.
		http.Error(w, msg, code)
		// Stop here.
		return "", nil, false
	} // end of the refusal check
	// All good.
	return title, names, true
} // end of readNames

// plan reads what Ollama has now and works out the rows; ok is false after an error page was shown.
func (s *retestSite) plan(w http.ResponseWriter, r *http.Request, title string, names []string) ([]retestRow, int, bool) {
	// What is installed now.
	installed, err := fetchInstalled(r.Context(), s.addr.URL, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Show the plain reason.
		s.show(w, r, http.StatusBadGateway, retestPage{Kind: "error", Title: title, Detail: err.Error()})
		// Stop here.
		return nil, 0, false
	} // end of the installed check
	// What is loaded now.
	loaded, err := fetchLoaded(r.Context(), s.addr.URL, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Show the plain reason.
		s.show(w, r, http.StatusBadGateway, retestPage{Kind: "error", Title: title, Detail: err.Error()})
		// Stop here.
		return nil, 0, false
	} // end of the loaded check
	// The rows.
	rows, will := retestRows(names, installed, loaded, s.store)
	// Hand them back.
	return rows, will, true
} // end of plan

// testedNames lists the names of the models that will be tested, in order.
func testedNames(rows []retestRow) []string {
	// The names that will be tested.
	var pass []string
	// Pick them.
	for _, row := range rows {
		// One that will be tested.
		if row.Will == "Yes" {
			// Pass it on.
			pass = append(pass, row.Name)
		} // end of the pick check
	} // end of the loop
	// All of them.
	return pass
} // end of testedNames

// ask is the first step: it shows what would be tested and changes nothing.
func (s *retestSite) ask(w http.ResponseWriter, r *http.Request) {
	// The form checks.
	title, names, ok := s.readNames(w, r)
	// A refusal was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the checks
	// What would happen.
	rows, will, ok := s.plan(w, r, title, names)
	// An error page was already shown.
	if !ok {
		// Stop here.
		return
	} // end of the plan check
	// Nothing can be tested.
	if will == 0 {
		// Say so, with the reasons.
		s.show(w, r, http.StatusOK, retestPage{Kind: "nothing", Title: title, Rows: rows})
		// Stop here.
		return
	} // end of the empty check
	// Show the question; only the names that will be tested are passed on.
	s.show(w, r, http.StatusOK, retestPage{Kind: "ask", Title: title, Rows: rows, WillCount: will, Models: testedNames(rows)})
} // end of ask

// newRetestJob makes a running job: every model that will be tested waits, and every other one is skipped with its reason.
func newRetestJob(title string, rows []retestRow) *retestJob {
	// The job.
	job := &retestJob{Title: title, Rows: rows, Running: true}
	// Set the starting states.
	for i := range job.Rows {
		// A model that will be tested waits; the others were left out already.
		if job.Rows[i].Will == "Yes" {
			// Waiting.
			job.Rows[i].State = "waiting"
		} else {
			// Skipped, with the reason.
			job.Rows[i].State, job.Rows[i].Note = "skipped", strings.TrimPrefix(job.Rows[i].Will, "No: ")
		} // end of the state choice
	} // end of the loop
	// The job.
	return job
} // end of newRetestJob

// busyLocked says whether the latest job is still running; the caller holds s.mu.
func (s *retestSite) busyLocked() bool {
	// No job yet.
	if s.current == nil {
		// Not busy.
		return false
	} // end of the none check
	// Look at it.
	s.current.mu.Lock()
	// Release it at the end.
	defer s.current.mu.Unlock()
	// Is it running?
	return s.current.Running
} // end of busyLocked

// latest returns the latest job, or nil.
func (s *retestSite) latest() *retestJob {
	// One at a time.
	s.mu.Lock()
	// Release at the end.
	defer s.mu.Unlock()
	// The job.
	return s.current
} // end of latest

// start is the second step: it starts the background work and sends the browser to the progress page.
func (s *retestSite) start(w http.ResponseWriter, r *http.Request) {
	// The form checks.
	title, names, ok := s.readNames(w, r)
	// A refusal was already sent.
	if !ok {
		// Stop here.
		return
	} // end of the checks
	// One job at a time.
	s.mu.Lock()
	// A job that is still running keeps going; the person is shown it instead of a second one.
	if s.busyLocked() {
		// Release the pointer.
		s.mu.Unlock()
		// Show the running job.
		http.Redirect(w, r, "/compare/retest/status", http.StatusSeeOther)
		// Stop here.
		return
	} // end of the busy check
	// What would happen now.
	rows, will, ok := s.plan(w, r, title, names)
	// An error page was already shown.
	if !ok {
		// Release the pointer.
		s.mu.Unlock()
		// Stop here.
		return
	} // end of the plan check
	// Nothing can be tested.
	if will == 0 {
		// Release the pointer.
		s.mu.Unlock()
		// Say so, with the reasons.
		s.show(w, r, http.StatusOK, retestPage{Kind: "nothing", Title: title, Rows: rows})
		// Stop here.
		return
	} // end of the empty check
	// The job: every model starts waiting or skipped.
	job := newRetestJob(title, rows)
	// It is the current job.
	s.current = job
	// Release the pointer.
	s.mu.Unlock()
	// The background work, which does not depend on this request.
	go runRetest(s.addr, s.store, job)
	// Show the progress page.
	http.Redirect(w, r, "/compare/retest/status", http.StatusSeeOther)
} // end of start

// status shows the progress; it only reads.
func (s *retestSite) status(w http.ResponseWriter, r *http.Request) {
	// The job.
	job := s.latest()
	// No job since the monitor started.
	if job == nil {
		// Say so.
		s.show(w, r, http.StatusOK, retestPage{Kind: "none"})
		// Stop here.
		return
	} // end of the none check
	// Show it.
	s.show(w, r, http.StatusOK, job.snapshot(retestPage{Kind: "status"}))
} // end of status

// stop asks the job to stop after the model that is being tested.
func (s *retestSite) stop(w http.ResponseWriter, r *http.Request) {
	// The same checks as every form (the model fields are not used).
	if !readStopForm(w, r, s.token) {
		// A refusal was already sent.
		return
	} // end of the checks
	// The job.
	job := s.latest()
	// A job that runs.
	if job != nil {
		// One at a time.
		job.mu.Lock()
		// Remember the request.
		job.StopAsked = job.Running
		// Release it.
		job.mu.Unlock()
	} // end of the job check
	// Back to the progress page.
	http.Redirect(w, r, "/compare/retest/status", http.StatusSeeOther)
} // end of stop

// retestHandlers builds the four handlers of the group re-test: the confirmation page (changes nothing), the start, the progress page, and the request to stop after the current model.
func retestHandlers(addr ollamaAddress, token string, store *perfStore) (ask, start, status, stop http.HandlerFunc) {
	// What the four share.
	s := newRetestSite(addr, token, store)
	// Hand the four back.
	return s.ask, s.start, s.status, s.stop
} // end of retestHandlers

// readStopForm runs the checks of the stop request: same page, small form, valid token.
func readStopForm(w http.ResponseWriter, r *http.Request, token string) bool {
	// The request carries almost nothing.
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	// Only the monitor's own page may ask.
	if !sameOrigin(r) {
		// Refuse.
		http.Error(w, "request did not come from this page", http.StatusForbidden)
		// Stop here.
		return false
	} // end of the origin check
	// Read the form.
	if err := r.ParseForm(); err != nil {
		// Refuse.
		http.Error(w, "bad form", http.StatusBadRequest)
		// Stop here.
		return false
	} // end of the form check
	// The token proves the form came from a page this monitor made.
	if !tokenValid(token, r.PostFormValue("token")) {
		// Refuse.
		http.Error(w, "bad token", http.StatusForbidden)
		// Stop here.
		return false
	} // end of the token check
	// All good.
	return true
} // end of readStopForm

// runRetest tests the models of the job one after another; it runs in the background and ends the job when it is done.
func runRetest(addr ollamaAddress, store *perfStore, job *retestJob) {
	// The context of the whole job; the Stop page of the monitor can cancel it.
	ctx, cancel := context.WithCancel(context.Background())
	// Tell the Stop page that work is running, and how to undo it: cancel the job and unload the model it is testing.
	end := activeWork.begin("a re-test of the group "+job.Title+" (Stop cancels it and unloads the model first)", func(c context.Context) {
		// Cancel the model that is being tested.
		cancel()
		// Find the model being tested right now; the others are not loaded by this job.
		job.mu.Lock()
		// The name.
		current := ""
		// Look.
		for _, r := range job.Rows {
			// The one in progress.
			if r.State == "testing" {
				// Keep it.
				current = r.Name
			} // end of the state check
		} // end of the loop
		// Release it.
		job.mu.Unlock()
		// Ask Ollama to unload it; the answer does not matter here.
		if current != "" {
			// Unload.
			unloadModel(c, addr.URL, current, defaultCheckTimeout)
			// Wait until it is really gone, within the time limit.
			waitUntilGone(c, addr.URL, current, defaultCheckTimeout)
		} // end of the current check
	}) // end of begin
	// Whatever happens, the work ends and the job is marked finished.
	defer func() {
		// Release the context.
		cancel()
		// Forget the work.
		end()
		// One at a time.
		job.mu.Lock()
		// Not running any more.
		job.Running = false
		// The time.
		job.Finished = time.Now()
		// Release it.
		job.mu.Unlock()
	}() // end of the deferred function
	// Go through the models.
	for i := range job.Rows {
		// A model that was left out at the start.
		if job.Rows[i].State != "waiting" {
			// Next model.
			continue
		} // end of the skip check
		// The person asked to stop, or the monitor is stopping: the rest is not started.
		if job.stopAsked() || ctx.Err() != nil {
			// Mark it.
			job.setState(i, "stopped", "")
			// Next model.
			continue
		} // end of the stop check
		// Only one test at a time, also against a single test the person started by hand.
		testLock.Lock()
		// Test this one.
		testOne(ctx, addr, store, job, i)
		// Let the next test start.
		testLock.Unlock()
	} // end of the loop
} // end of runRetest

// testOne tests one model of the job and saves the result; the caller holds testLock.
func testOne(ctx context.Context, addr ollamaAddress, store *perfStore, job *retestJob, i int) {
	// The row as it is.
	job.mu.Lock()
	// A copy.
	row := job.Rows[i]
	// Release it.
	job.mu.Unlock()
	// It is being tested now.
	job.setState(i, "testing", "")
	// Look again at what is loaded, because time has passed since the question was answered.
	loaded, err := fetchLoaded(ctx, addr.URL, defaultCheckTimeout)
	// Ollama could not be read.
	if err != nil {
		// Report it.
		job.setState(i, "failed", err.Error())
		// Stop here.
		return
	} // end of the loaded check
	// A model that is loaded now may be in use.
	if _, ok := findLoaded(loaded, row.Name); ok {
		// Leave it alone.
		job.setState(i, "skipped", "loaded in memory now")
		// Stop here.
		return
	} // end of the in-use check
	// The Ollama version, for the record.
	version := checkOllama(ctx, addr.URL, defaultCheckTimeout).Version
	// Run the test.
	res, err := performTest(ctx, addr.URL, row.Name, row.Embedding, version, row.Details)
	// The test failed.
	if err != nil {
		// Report it with the plain reason.
		job.setState(i, "failed", err.Error())
		// Stop here.
		return
	} // end of the failure check
	// Save the numbers; a save problem is reported on the row.
	res.Digest = row.Digest // Save which copy of the model was tested.
	if saveErr := store.add(res); saveErr != nil {
		// Say so.
		job.setState(i, "done", "tested, but the result could not be saved: "+saveErr.Error())
		// Stop here.
		return
	} // end of the save check
	// Done.
	job.setState(i, "done", "")
} // end of testOne
