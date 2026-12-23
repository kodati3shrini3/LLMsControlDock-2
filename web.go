// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// bytes provides a buffer so the page is built completely before anything is sent.
	// embed lets files be stored inside the executable (the blank name means we only need its side effect).
	_ "embed"
	// html/template builds HTML and escapes every inserted value, so untrusted text cannot become markup.
	"html/template"
	// log prints messages to the terminal.
	"log"
	// net/http is Go's built-in web server.
	"net/http"
	// time provides durations.
	"time"
) // end of imports

// indexTemplateText is the page template, stored inside the executable at build time (requirements T3 and T4).
//
//go:embed web/index.html
var indexTemplateText string

// appCSS is the stylesheet, stored inside the executable at build time.
//
//go:embed web/app.css
var appCSS []byte

// contentSecurityPolicy tells the browser what the page may load: only our own stylesheet and our own images, no scripts, no frames, and forms that send only to this same page.
const contentSecurityPolicy = "default-src 'none'; style-src 'self'; img-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// permissionsPolicy turns off the browser features that this program never uses (an empty list means "no page may use it").
const permissionsPolicy = "camera=(), microphone=(), geolocation=(), payment=(), usb=(), serial=(), bluetooth=()"

// pageData is everything the page template can show.
type pageData struct {
	// Address is the Ollama address with any password hidden.
	Address string
	// AddressSource names the layer that supplied the address.
	AddressSource string
	// Online is true when Ollama answered with a valid version.
	Online bool
	// Version is the Ollama version text.
	Version string
	// ElapsedMs is how long the check took, in milliseconds.
	ElapsedMs int64
	// Reason explains why Ollama is offline.
	Reason string
	// HasTable is true when the model lists were read and the table can be drawn.
	HasTable bool
	// Table is the Installed table, filled only when HasTable is true.
	Table tableView
	// TableError explains why the lists could not be read, when Ollama answered the version check but not the lists.
	TableError string
	// Theme is the saved choice, light or dark; empty means follow the system.
	Theme string
	// Lang is the chosen language code (en, de or fr); the template uses it for every translated text.
	Lang string
	// Size is the saved text size, medium, or empty for the browser's own size.
	Size string
	// CompanyName is the developer's company, shown under the title and in the footer bar.
	CompanyName string
	// CompanyTagline is the company's tagline, shown in the footer bar.
	CompanyTagline string
	// CompanyAILine is the line that ties the program to the company's work.
	CompanyAILine string
	// FooterURL is the company website address for the footer bar.
	FooterURL string
	// Health holds the counters of failed checks and the last successful check.
	Health healthView
	// HealthTip is the help bubble of the panel heading "API health".
	HealthTip tipView
	// Events is the newest part of the event log of changes.
	Events eventsView
	// Notice is the early unload that the person has not dismissed yet, drawn at the top of the page; nil when there is none.
	Notice *eventRow
	// NoticeID identifies that event, so the Dismiss button can tell the monitor which one was seen.
	NoticeID string
	// NoticeDismiss says whether the notice carries a Dismiss button; the main page always does.
	NoticeDismiss bool
	// EventsTip is the help bubble of the panel heading "Event log".
	EventsTip tipView
	// Token is the page token that every form on the page carries.
	Token string
	// CompareCount is how many models have a saved performance test that can be compared.
	CompareCount int
	// Paused is true when the person paused the automatic updates (a cookie remembers it).
	Paused bool
	// Charts is what the Charts box draws, and ChartsTip is the help bubble of its heading.
	Charts chartsView
	// ChartsTip is the help bubble of the heading "Charts".
	ChartsTip tipView
	// Memory is the memory part of the Charts box: the loaded models with their size, GPU share and unload time.
	Memory memView
	// NumbersOpen is true when the person opened the table of numbers under the charts (the address then ends in ?numbers=open); the page does not update by itself meanwhile.
	NumbersOpen bool
	// DetailsClosed is true when the person folded the monitoring details (API health and Event log) away; a cookie remembers it.
	DetailsClosed bool
	// IconNote is the one-time sentence about the desktop icon that was just created (empty when there is none).
	IconNote string
	// DesktopBanner is true when the first-run question about a desktop icon is shown.
	DesktopBanner bool
	// DesktopDir and DesktopExe are the folder and the program the question names.
	DesktopDir, DesktopExe string
	// DesktopHint is the extra sentence for this system (empty on most).
	DesktopHint string
	// DetailsTip is the help bubble of the twistie "Monitoring details".
	DetailsTip tipView
	// KeyOpen is true when the person opened the key to the symbols (the address then ends in ?key=open); the page does not update by itself meanwhile.
	KeyOpen bool
	// CatOpen is true while the tombaCat picture is shown large (the address then ends in ?cat=open); the page does not update by itself meanwhile.
	CatOpen bool
	// RefreshSeconds is how often the page updates itself while it is being watched.
	RefreshSeconds int
	// UpdatedAt is the time of day this page was made, so a person can see how fresh it is.
	UpdatedAt string
} // end of pageData

// secureHeaders wraps a handler so every reply, including errors, carries the same safety headers.
func secureHeaders(next http.Handler) http.Handler {
	// Return a handler that sets the headers and then calls the wrapped one.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Limit what the page may load.
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		// Stop the browser from guessing a different content type.
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Forbid showing the page inside a frame (older browsers read this header).
		w.Header().Set("X-Frame-Options", "DENY")
		// Never send the page address to other sites.
		w.Header().Set("Referrer-Policy", "no-referrer")
		// A status page must never come from a cache.
		w.Header().Set("Cache-Control", "no-store")
		// Switch off browser features this program never uses, so nothing injected into a page could ask for them.
		w.Header().Set("Permissions-Policy", permissionsPolicy)
		// Keep the page in its own browsing context, so a window opened from elsewhere cannot hold a reference to it.
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		// Let only this same origin load the program's pages, pictures and stylesheet.
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		// Hand the request on.
		next.ServeHTTP(w, r)
	}) // end of the wrapper
} // end of secureHeaders

// newWebHandler builds the whole web interface: the page at "/" and the stylesheet at "/app.css".
func newWebHandler(addr ollamaAddress, timeout time.Duration) http.Handler {
	// Without a background check: each page load is one check (the tests and the plain handler use this).
	return newWebHandlerWith(addr, timeout, newMonitor())
} // end of newWebHandler

// appStores are the stores that several pages share: the saved performance results, the list of deleted models and the snapshots of their settings.
type appStores struct {
	// perf is the one history of performance results, shared by the performance pages, the comparison page and the Find LLM page.
	perf *perfStore
	// deleted is the small file that remembers which models were deleted.
	deleted *deletedStore
	// history holds the snapshots of the settings of deleted models.
	history *historyStore
} // end of appStores

// openAppStores moves the files that older versions left in other places, then opens the stores; the order matters: the old files are moved before anything is opened, so the saved results are found.
func openAppStores() appStores {
	// Earlier versions kept the results, the deleted models and the snapshots next to the program (versions before 0.25.0) or in the configuration folder (version 0.25.0); copy them once to the data folder (the old folders are left in place).
	for _, msg := range migrateOldData(dataRoot(), configRoot(), oldDataRoot()) {
		// Say so in the log.
		log.Print(msg)
	} // end of the copy loop
	// Where the results live now.
	histPath, histNote := defaultHistoryPath()
	// An earlier version named the results folder with a capital P; rename it before anything is opened, so the saved results are found.
	if msg := moveOldHistoryFolder(histPath); msg != "" {
		// Say so in the log.
		log.Print(msg)
	} // end of the rename check
	// One history store, shared by the performance pages and the comparison page.
	perf := openPerfStore(histPath, histNote)
	// An older version kept the list of deleted models next to the results; bring it to the new folder first.
	if msg := moveOldDeletedFile(histPath); msg != "" {
		// Say so in the log; the list is then simply empty until the file can be moved.
		log.Print(msg)
	} // end of the move check
	// The deleted models are remembered in a small file in the deletedHistory folder (kept out of GitHub by .gitignore).
	deleted := openDeletedStore(deletedPathFor(histPath))
	// The folder for the snapshots of deleted models' parameters ("history" next to the program, kept out of GitHub by .gitignore).
	histDir, histDirNote := defaultHistoryDir()
	perf.tracker = newModelTracker(deleted) // Lets the comparison show when a tested model was deleted.
	// The three stores.
	return appStores{perf: perf, deleted: deleted, history: &historyStore{dir: histDir, note: histDirNote}}
} // end of openAppStores

// addPreferenceRoutes adds the routes that save a choice of the person in a cookie.
func addPreferenceRoutes(mux *http.ServeMux, token string) {
	// Route: a POST request for "/theme" saves the chosen theme in a cookie (the checks are in theme.go).
	mux.HandleFunc("POST /theme", themeHandler(token))
	// Route: a POST request for "/textsize" saves the chosen text size in a cookie (the checks are in size.go).
	mux.HandleFunc("POST /textsize", sizeHandler(token))
	// Route: a POST request for "/language" saves the chosen language in a cookie (the checks are in i18n.go).
	mux.HandleFunc("POST /language", langHandler(token))
} // end of addPreferenceRoutes

// addSystemRoutes adds the desktop icon, the System check and the uninstall routes.
func addSystemRoutes(mux *http.ServeMux, addr ollamaAddress, mon *monitor, token string, desktop desktopIcon) {
	// Route: a POST request for "/desktopicon" creates or removes the launcher, or records "no".
	mux.HandleFunc("POST /desktopicon", desktopHandler(token, desktop))
	// The System check: the hardware report, Continue, and the uninstall (see syscheck.go).
	sysShow, sysContinue, uninstallAsk, uninstallDo := systemCheckHandlers(addr, mon, token, desktop)
	// Route: a GET request for "/systemcheck" shows the report.
	mux.HandleFunc("GET /systemcheck", sysShow)
	// Route: a POST request for "/systemcheck/continue" records the answer and opens the monitor.
	mux.HandleFunc("POST /systemcheck/continue", sysContinue)
	// Route: a GET request for "/uninstall" shows what would be removed and changes nothing.
	mux.HandleFunc("GET /uninstall", uninstallAsk)
	// Route: a POST request for "/uninstall/confirm" removes the files and stops the monitor.
	mux.HandleFunc("POST /uninstall/confirm", uninstallDo)
} // end of addSystemRoutes

// addInfoRoutes adds the About and Help pages and the Settings page.
func addInfoRoutes(mux *http.ServeMux, addr ollamaAddress, mon *monitor, token string) {
	// Route: a GET request for "/about" shows the read-only About page (see about.go).
	mux.HandleFunc("GET /about", aboutHandler(token))
	// Route: a GET request for "/help" shows the Help page with the swimlane diagrams (read-only).
	mux.HandleFunc("GET /help", helpHandler(token))
	// Route: a POST request for "/about/estimate" runs the System check, measures this program and saves the estimate.
	mux.HandleFunc("POST /about/estimate", selfEstimateHandler(token))
	// Make the two Settings handlers: the first shows the page, the second saves the form (see settingspage.go).
	settingsShow, settingsSave := settingsHandlers(addr, mon, token)
	// Route: a GET request for "/settings" shows the Settings page.
	mux.HandleFunc("GET /settings", settingsShow)
	// Route: a POST request for "/settings" saves the settings.
	mux.HandleFunc("POST /settings", settingsSave)
} // end of addInfoRoutes

// addModelRoutes adds the routes that act on one model: unload, load, its settings and its Modelfile.
func addModelRoutes(mux *http.ServeMux, addr ollamaAddress, token string, events *eventLog) {
	// Make the two unload handlers: the first asks "are you sure?", the second unloads (the checks are in unload.go).
	unloadAsk, unloadConfirm := unloadHandlers(addr, token)
	// Route: a POST request for "/unload" shows the warning page and changes nothing.
	mux.HandleFunc("POST /unload", unloadAsk)
	// Route: a POST request for "/unload/confirm" unloads the model.
	mux.HandleFunc("POST /unload/confirm", unloadConfirm)
	// Make the two load handlers: the first shows the memory warning, the second loads (the checks are in load.go).
	loadAsk, loadConfirm := loadHandlers(addr, token, events)
	// Route: a POST request for "/load" shows the memory warning and changes nothing.
	mux.HandleFunc("POST /load", loadAsk)
	// Route: a POST request for "/load/confirm" loads the model.
	mux.HandleFunc("POST /load/confirm", loadConfirm)
	// Make the three settings handlers: the settings page, the review step and the save (the checks are in gear.go).
	gearShow, gearReview, gearSave := gearHandlers(addr, token)
	// Route: a POST request for "/gear" shows a model's settings and changes nothing.
	mux.HandleFunc("POST /gear", gearShow)
	// Route: a POST request for "/gear/review" checks the typed size and asks for confirmation.
	mux.HandleFunc("POST /gear/review", gearReview)
	// Route: a POST request for "/gear/save" saves the size inside the model.
	mux.HandleFunc("POST /gear/save", gearSave)
	// Route: a POST request for "/modelfile" shows a model's Modelfile, read-only.
	mux.HandleFunc("POST /modelfile", modelfileHandler(addr, token))
} // end of addModelRoutes

// addFindRoutes adds the Find LLM routes.
func addFindRoutes(mux *http.ServeMux, addr ollamaAddress, token string, perf *perfStore) {
	// Make the four Find LLM handlers: the page with the choices (or the kept results), the search that reads the public library, the reset that forgets the kept search and the re-sort (see findllm.go); the search marks installed versions with their saved speed, so it gets the saved results.
	findShow, findSearch, findReset, findResort := findLLMHandlers(addr, token, perf)
	// Route: a GET request for "/findllm" shows the choices and asks nothing from the internet.
	mux.HandleFunc("GET /findllm", findShow)
	// Route: a POST request for "/findllm/search" reads the library list and shows the matching models.
	mux.HandleFunc("POST /findllm/search", findSearch)
	// Route: a POST request for "/findllm/reset" forgets the kept search and shows the starting choices.
	mux.HandleFunc("POST /findllm/reset", findReset)
	// Route: a POST to "/findllm/resort" sorts the kept results again for the chosen order (no new search).
	mux.HandleFunc("POST /findllm/resort", findResort)
} // end of addFindRoutes

// addDeleteRoutes adds the delete and restore routes.
func addDeleteRoutes(mux *http.ServeMux, addr ollamaAddress, token string, st appStores) {
	// The six delete and restore handlers.
	delAsk, delConfirm, delForce, restoreInfo, restoreForget, restoreHistory := deleteHandlers(addr, token, st.deleted, st.history)
	// The first delete step: shows the warning, changes nothing.
	mux.HandleFunc("POST /delete", delAsk)
	// The second step for a model that is not loaded.
	mux.HandleFunc("POST /delete/confirm", delConfirm)
	// The force step for a loaded model; it needs the typed name.
	mux.HandleFunc("POST /delete/force", delForce)
	// The restore information page.
	mux.HandleFunc("POST /restore", restoreInfo)
	// Remove a greyed row.
	mux.HandleFunc("POST /restore/forget", restoreForget)
	// The read-only list of parameter snapshots of a deleted model.
	mux.HandleFunc("POST /restore/history", restoreHistory)
} // end of addDeleteRoutes

// addPerformanceRoutes adds the performance pages, the comparison, the group re-test and the two downloads.
func addPerformanceRoutes(mux *http.ServeMux, addr ollamaAddress, token string, st appStores) {
	// The handlers of the performance pages.
	perfStart, perfRun, perfClearAsk, perfClearDo, perfClearOneAsk, perfClearOneDo := perfHandlers(addr, token, st.perf, st.history)
	// Route: a POST request for "/performance" shows the performance page and changes nothing.
	mux.HandleFunc("POST /performance", perfStart)
	// Route: a POST request for "/performance/run" runs the test.
	mux.HandleFunc("POST /performance/run", perfRun)
	// Route: a POST request for "/performance/clear" asks whether to remove the saved results.
	mux.HandleFunc("POST /performance/clear", perfClearAsk)
	// Route: a POST request for "/performance/clear/confirm" removes them.
	mux.HandleFunc("POST /performance/clear/confirm", perfClearDo)
	// Route: a POST request for "/performance/clear/model" shows what removing one model's saved results would lose, and changes nothing.
	mux.HandleFunc("POST /performance/clear/model", perfClearOneAsk)
	// Route: a POST request for "/performance/clear/model/confirm" removes one model's saved results (after keeping a copy).
	mux.HandleFunc("POST /performance/clear/model/confirm", perfClearOneDo)
	// Route: a POST request for "/compare" shows the comparison of the tested models and changes nothing.
	mux.HandleFunc("POST /compare", compareHandler(addr, token, st.perf))
	// The four handlers of the group re-test (retest.go): ask, start, progress, stop.
	retestAsk, retestStart, retestStatus, retestStop := retestHandlers(addr, token, st.perf)
	// Route: a POST request for "/compare/retest" shows which models of a group would be tested again, and changes nothing.
	mux.HandleFunc("POST /compare/retest", retestAsk)
	// Route: a POST request for "/compare/retest/run" starts the re-test of the group in the background.
	mux.HandleFunc("POST /compare/retest/run", retestStart)
	// Route: a GET request for "/compare/retest/status" shows how far the re-test has got; it only reads.
	mux.HandleFunc("GET /compare/retest/status", retestStatus)
	// Route: a POST request for "/compare/retest/stop" asks the re-test to stop after the model being tested.
	mux.HandleFunc("POST /compare/retest/stop", retestStop)
	// The two downloads of the comparison: a PDF report and the data as CSV (both carry the notice; the checks are in compreport.go).
	comparePDF, compareCSV := compareDownloadHandlers(addr, token, st.perf)
	// Route: a POST request for "/compare/pdf" sends the comparison as a PDF file.
	mux.HandleFunc("POST /compare/pdf", comparePDF)
	// Route: a POST request for "/compare/csv" sends the data as a CSV file.
	mux.HandleFunc("POST /compare/csv", compareCSV)
} // end of addPerformanceRoutes

// addMonitorRoutes adds the routes that change how the monitor page behaves, and the two steps of stopping the monitor.
func addMonitorRoutes(mux *http.ServeMux, token string) {
	// Route: a POST request for "/watch" pauses or resumes the automatic updates of the page.
	mux.HandleFunc("POST /watch", watchHandler(token))
	// Route: a POST request for "/details" folds or unfolds the monitoring details (API health and Event log).
	mux.HandleFunc("POST /details", detailsHandler(token))
	// Route: a POST request for "/earlynotice" dismisses the notice of an early unload in this browser.
	mux.HandleFunc("POST /earlynotice", noticeHandler(token))
	// The two steps of stopping the monitor.
	stopAsk, stopConfirm := stopHandlers(token)
	// Route: a POST request for "/stop" asks whether to stop the monitor and changes nothing.
	mux.HandleFunc("POST /stop", stopAsk)
	// Route: a POST request for "/stop/confirm" sends the last page and stops the monitor.
	mux.HandleFunc("POST /stop/confirm", stopConfirm)
} // end of addMonitorRoutes

// addStaticRoutes adds the files that are embedded in the program: the small scripts, the stylesheet and the pictures.
func addStaticRoutes(mux *http.ServeMux) {
	// Route: a GET request for "/countdown.js" sends the small script that makes the timers tick (only the message pages use it).
	mux.HandleFunc("GET /countdown.js", countdownHandler)
	// Route: a GET request for "/copy.js" sends the small script behind the copy buttons next to commands (only the restore page uses it).
	mux.HandleFunc("GET /copy.js", copyHandler)
	// Route: a GET request for "/sortpick.js" sends the small script that re-sorts the Find LLM results when the Sort by choice changes.
	mux.HandleFunc("GET /sortpick.js", sortPickHandler)
	// Route: a GET request for "/helpclose.js" sends the small script that makes the collapse buttons of the Help page work.
	mux.HandleFunc("GET /helpclose.js", helpCloseHandler)
	// Route: a GET request for "/loading.js" sends the small script that shows the waiting message while a model loads (only the load warning page uses it).
	mux.HandleFunc("GET /loading.js", loadingHandler)
	// Route: a GET request for "/attention.js" sends the small script that opens the problem dialog (only the System check page uses it, and only when it found a problem).
	mux.HandleFunc("GET /attention.js", attentionHandler)
	// Route: a GET request for "/icon.png" sends the program's icon (the page header, the browser tab and the desktop icon use it).
	mux.HandleFunc("GET /icon.png", func(w http.ResponseWriter, r *http.Request) {
		// Tell the browser this is a PNG image.
		w.Header().Set("Content-Type", "image/png")
		// Send it.
		w.Write(appIcon)
	}) // end of the icon route
	// Route: a GET request for "/app.css" sends the embedded stylesheet.
	mux.HandleFunc("GET /app.css", func(w http.ResponseWriter, r *http.Request) {
		// Tell the browser this is a stylesheet.
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		// Send it.
		w.Write(appCSS)
	}) // end of the stylesheet route
	// Route: a GET request for "/termgate-logo.png" sends the embedded company logo.
	mux.HandleFunc("GET /termgate-logo.png", func(w http.ResponseWriter, r *http.Request) {
		// Tell the browser this is a PNG image.
		w.Header().Set("Content-Type", "image/png")
		// Send it.
		w.Write(companyLogo)
	}) // end of the logo route
	// Route: a GET request for "/logo.png" sends the program's own wide logo.
	mux.HandleFunc("GET /logo.png", func(w http.ResponseWriter, r *http.Request) {
		// Tell the browser this is a PNG image.
		w.Header().Set("Content-Type", "image/png")
		// Send it.
		w.Write(appLogo)
	}) // end of the program logo route
	// Route: a GET request for "/tombacat.png" sends the picture of the main page header.
	mux.HandleFunc("GET /tombacat.png", func(w http.ResponseWriter, r *http.Request) {
		// Tell the browser this is a PNG image.
		w.Header().Set("Content-Type", "image/png")
		// Send it.
		w.Write(tombaCat)
	}) // end of the tombaCat route
	// Route: a GET request for "/tombacat-large.png" sends the full-size picture of the enlarged view.
	mux.HandleFunc("GET /tombacat-large.png", func(w http.ResponseWriter, r *http.Request) {
		// Tell the browser this is a PNG image.
		w.Header().Set("Content-Type", "image/png")
		// Send it.
		w.Write(tombaCatLarge)
	}) // end of the large tombaCat route
} // end of addStaticRoutes

// mainPage holds what the monitor page at "/" needs; it is built once and serves every request.
type mainPage struct {
	// page is the template, parsed once.
	page *template.Template
	// addr is where Ollama runs.
	addr ollamaAddress
	// timeout is the check timeout the program started with (the Settings page may override it).
	timeout time.Duration
	// mon is the monitor with its settings, history and event log.
	mon *monitor
	// token is the page token that every form carries.
	token string
	// events is the log of changes.
	events *eventLog
	// desktop is the desktop icon helper, for the first-run question.
	desktop desktopIcon
	// st holds the stores the page reads.
	st appStores
	// healthTip, eventsTip, chartsTip and detailsTip are the help bubbles of the headings; they never change, so they are built once.
	healthTip, eventsTip, chartsTip, detailsTip tipView
} // end of mainPage

// newMainPage builds the monitor page: it reads the template once and builds the help bubbles.
func newMainPage(addr ollamaAddress, timeout time.Duration, mon *monitor, token string, desktop desktopIcon, st appStores) *mainPage {
	// The event log of changes lives as long as the monitor runs; the monitor owns it so that its background check can write to it too.
	events := mon.events
	// A monitor built by hand has none: use a log of the page's own.
	if events == nil {
		// An empty log.
		events = &eventLog{}
	} // end of the log check
	// The page.
	return &mainPage{
		// Read the template once; Must stops the program at start-up if the template is broken, which a test would catch first. The i18n functions (t, tf, flag, langs) must be registered before the template text is parsed.
		page: template.Must(template.New("index").Funcs(i18nFuncs).Parse(indexTemplateText + earlynoticeTemplateText)),
		// What the page needs.
		addr: addr, timeout: timeout, mon: mon, token: token, events: events, desktop: desktop, st: st,
		// The help bubbles.
		healthTip: makeTip("tip-health", "API health"), eventsTip: makeTip("tip-events", "Event log"), chartsTip: makeTip("tip-charts", "Charts"), detailsTip: makeTip("tip-details", "Monitoring details"),
	} // end of the page
} // end of newMainPage

// firstRunRedirect sends the person to the System check on the very first start and says whether it did.
func (p *mainPage) firstRunRedirect(w http.ResponseWriter, r *http.Request) bool {
	// The very first start: show the System check once, before the monitor.
	if p.mon.firstRunCheck && p.mon.store.dir != "" && !checkSeen(p.mon.store.dir) {
		// A session note means it was answered although the folder could not be written.
		if _, err := r.Cookie(systemCheckCookie); err != nil {
			// Go to the report.
			http.Redirect(w, r, "/systemcheck", http.StatusSeeOther)
			// Stop here.
			return true
		} // end of the cookie check
	} // end of the first-start check
	// Not a first start.
	return false
} // end of firstRunRedirect

// baseData fills what the template shows about the check and about the person's choices.
func (p *mainPage) baseData(r *http.Request, res checkResult) pageData {
	// Fill in what the template shows.
	return pageData{
		// The address with any password replaced by xxxxx.
		Address: p.addr.URL.Redacted(),
		// Which layer supplied it.
		AddressSource: p.addr.Source,
		// Online or offline.
		Online: res.Online,
		// The version, if online.
		Version: res.Version,
		// The time taken.
		ElapsedMs: res.Elapsed.Milliseconds(),
		// The counters after this check, and the bubble of the heading.
		Health: p.mon.pageCheck(res, time.Now()), HealthTip: p.healthTip,
		// The reason, if offline.
		Reason: res.Reason,
		// The saved theme choice, from the cookie; empty means follow the system.
		Theme: themeFromRequest(r),
		// The saved language, from the cookie; English when none was chosen.
		Lang: langFromRequest(r),
		// The saved text size, from the cookie; empty means the browser's own size.
		Size: sizeFromRequest(r),
		// The company name, tagline and AI line.
		CompanyName: companyName, CompanyTagline: companyTagline, CompanyAILine: companyAILine,
		// The company website addresses, tagged for the two places.
		FooterURL: companyLink("footer"),
		// The page token for the forms.
		Token: p.token,
		// How many models can be compared.
		CompareCount: p.st.perf.testedModels(),
		// Whether the automatic updates are paused.
		Paused: watchPaused(r),
		// Whether the monitoring details are folded away, and their help bubble.
		DetailsClosed: detailsClosed(r),
		DetailsTip:    p.detailsTip,
		// Whether the table of numbers under the charts is open.
		NumbersOpen: r.URL.Query().Get("numbers") == "open",
		// Whether the key to the symbols is open.
		KeyOpen: r.URL.Query().Get("key") == "open",
		// Whether the tombaCat picture is shown large.
		CatOpen: r.URL.Query().Get("cat") == "open",
		// The update interval.
		RefreshSeconds: watchRefreshSeconds,
		// When this page was made.
		UpdatedAt: time.Now().Format("15:04:05 MST"),
	} // end of the data
} // end of baseData

// desktopParts adds the result of the icon button (shown once) and the first-run question about the desktop icon.
func (p *mainPage) desktopParts(w http.ResponseWriter, r *http.Request, data *pageData) {
	// The result of the icon button, shown once: read the short-lived note and delete it, so the automatic reload does not show it again.
	if c, err := r.Cookie(iconFlashCookie); err == nil {
		// Only the known words show a sentence.
		data.IconNote = iconNoteFor(c.Value, p.desktop.env.goos)
		// Delete the note.
		http.SetCookie(w, &http.Cookie{Name: iconFlashCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	} // end of the note check
	// The first-run question: only where a desktop exists and the person has not answered yet.
	if p.desktop.available() && p.desktop.choice() == "" {
		// Show it, naming the folder and the program.
		data.DesktopBanner = true
		// The folder.
		data.DesktopDir, _ = p.desktop.env.desktopDir()
		// The program.
		data.DesktopExe, _ = p.desktop.env.exePath()
		// The hint that belongs to this system.
		data.DesktopHint = desktopHint(p.desktop.env.goos)
	} // end of the banner check
} // end of desktopParts

// modelLists reads the installed and loaded models for the table; the event log compares the same lists, so they are handed back (empty when Ollama cannot be read) with a flag that says both were read.
func (p *mainPage) modelLists(r *http.Request, res checkResult, timeout time.Duration, data *pageData) ([]installedModel, []loadedModel, bool) {
	// The lists that the event log compares; they stay empty when Ollama cannot be read.
	var evInstalled []installedModel
	// The loaded models, the same way.
	var evLoaded []loadedModel
	// Whether both lists were read.
	listsOK := false
	// Only an online Ollama can be asked for its model lists.
	if res.Online {
		// Read the installed models; the request's context cancels the call if the browser goes away.
		installed, err := fetchInstalled(r.Context(), p.addr.URL, timeout)
		// Read the loaded models only if the first call worked.
		var loaded []loadedModel
		// Skip the second call after a failure.
		if err == nil {
			// Read the loaded models.
			loaded, err = fetchLoaded(r.Context(), p.addr.URL, timeout)
		} // end of the second call
		// A failure is shown in the page, using the same safe wording as the terminal.
		if err != nil {
			// Keep the plain reason.
			data.TableError = err.Error()
		} else { // the other case
			// Build the table and switch it on.
			data.Table = buildTableView(installed, loaded)
			// Dense or MoE for each installed model, asked of the local Ollama only.
			addTableTypes(&data.Table, localTypes(r.Context(), p.addr.URL, timeout, installed))
			p.st.perf.observeModels(installed) // Notice models that are gone or back.
			// Add the greyed rows of deleted models that are still gone.
			data.Table.Deleted = deletedRows(p.st.deleted.list(), installed, p.st.perf.lastFacts)
			// The table can be drawn now.
			data.HasTable = true
			// The event log may compare these lists too.
			evInstalled, evLoaded, listsOK = installed, loaded, true
		} // end of the error check
	} // end of the online check
	// The lists and the flag.
	return evInstalled, evLoaded, listsOK
} // end of modelLists

// serve draws the monitor page: one check of Ollama, the model table, the event log, the charts and the memory view.
func (p *mainPage) serve(w http.ResponseWriter, r *http.Request) {
	// On the very first start the System check comes first.
	if p.firstRunRedirect(w, r) {
		// Stop here.
		return
	} // end of the first-start check
	// Ask Ollama once; the request's own context cancels the check if the browser goes away. The check timeout comes from the Settings page, or the built-in one.
	timeout := p.mon.timeoutOr(p.timeout)
	// Ask Ollama.
	res := checkOllama(r.Context(), p.addr.URL, timeout)
	// What the template shows about the check and the person's choices.
	data := p.baseData(r, res)
	// The icon note and the first-run question.
	p.desktopParts(w, r, &data)
	// The table, and the lists that the event log compares.
	evInstalled, evLoaded, listsOK := p.modelLists(r, res, timeout, &data)
	// Write a line for every change since the previous check, then take the newest lines for the page.
	p.events.observe(time.Now(), res.Online, res.Version, res.Reason, listsOK, evInstalled, evLoaded)
	// The lines and the bubble of the heading.
	data.Events, data.EventsTip = p.events.view(time.Now()), p.eventsTip
	// An early unload that the person has not dismissed yet gets a notice at the top of the page.
	if row, id := p.events.noticeFor(r, time.Now()); row != nil {
		// Keep the row and its number for the page, with the Dismiss button.
		data.Notice, data.NoticeID, data.NoticeDismiss = row, id, true
	} // end of the notice check
	// The charts of the last 30 minutes, and the bubble of their heading.
	now := time.Now()
	// Build them from the history of checks.
	cfg := p.mon.store.get()
	// The history length and the check interval from the settings.
	window, every := cfg.window(), cfg.interval(sampleEvery)
	// Build the charts for them.
	data.Charts = buildChartsFor(p.mon.hist.since(now.Add(-window)), now, p.mon.background.Load(), data.NumbersOpen, window, every)
	// The bubble.
	data.ChartsTip = p.chartsTip
	// The loaded models with their memory, from the same lists the event log used.
	data.Memory = buildMemory(evLoaded, res.Online, listsOK, now)
	// Translate the texts that Go code built in English (the table, the bubbles, the sources); English is left as it is.
	data.localize()
	// Draw the page in the one shared place.
	renderPage(w, p.page, "page", data, pageOptions{Policy: policyIf(data.HasTable, contentSecurityPolicyMainPage)})
} // end of serve

// newWebHandlerWith builds the web interface around a monitor that main may have started in the background.
func newWebHandlerWith(addr ollamaAddress, timeout time.Duration, mon *monitor) http.Handler {
	// Create the page token: an unguessable value that every form on the page carries, so only this page can send a form (requirement S2).
	token := mustToken()
	// The desktop icon: the launcher, and the answer to the first-run question.
	desktop := desktopIcon{env: mon.denv, dir: mon.store.dir, dataDir: dataRoot()}
	// An icon made before version 0.31.0 carries the old program name: replace it once (only for someone who chose an icon).
	if msg := migrateLegacyLauncher(desktop); msg != "" {
		// Say so in the log.
		log.Print(msg)
	} // end of the icon check
	// Move the files of older versions and open the stores that several pages share.
	stores := openAppStores()
	// The monitor page itself.
	monitorPage := newMainPage(addr, timeout, mon, token, desktop, stores)
	// Create a router for the routes.
	mux := http.NewServeMux()
	// The choices saved in cookies.
	addPreferenceRoutes(mux, token)
	// The desktop icon, the System check and the uninstall.
	addSystemRoutes(mux, addr, mon, token, desktop)
	// About, Help and Settings.
	addInfoRoutes(mux, addr, mon, token)
	// Unload, load, a model's settings and its Modelfile.
	addModelRoutes(mux, addr, token, monitorPage.events)
	// Find LLM.
	addFindRoutes(mux, addr, token, stores.perf)
	// Delete and restore.
	addDeleteRoutes(mux, addr, token, stores)
	// Performance, comparison, re-test and the downloads.
	addPerformanceRoutes(mux, addr, token, stores)
	// Watching, details, the early-unload notice and stopping the monitor.
	addMonitorRoutes(mux, token)
	// The embedded scripts, stylesheet and pictures.
	addStaticRoutes(mux)
	// Route: a GET request for exactly "/" shows the page; other paths get 404 and other methods get 405 from the router.
	mux.HandleFunc("GET /{$}", monitorPage.serve)
	// Wrap the router so every reply carries the safety headers.
	return secureHeaders(mux)
} // end of newWebHandlerWith
