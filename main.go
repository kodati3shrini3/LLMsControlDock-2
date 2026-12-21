// Package main tells Go that this folder builds into a runnable program, not a library.
package main

import ( // import lists the standard-library packages this file uses.
	// context supplies the (empty) context the fetch functions need.
	"context"
	// errors tells a normal shutdown from a real failure.
	"errors"
	// flag reads command-line options such as -listen.
	"flag"
	// fmt writes formatted text to the terminal.
	"fmt"
	// log prints timestamped messages to the terminal.
	"log"
	// net takes the port before the server starts, so a busy port gets a clear message.
	"net"
	// net/http is Go's built-in web server (standard library only, requirement T1).
	"net/http"
	// os reads environment variables and ends the program with an exit code.
	"os"
	// strings cuts the port out of the listen address.
	"strings"
	// time provides durations such as the request-header timeout.
	"time"
) // end of imports

// defaultListen is where the page is served unless the user chooses otherwise: this machine only (requirement S1).
const defaultListen = "127.0.0.1:8765"

// listenGiven says whether -listen was written on the command line (flag.Visit only walks the options that were set).
func listenGiven() bool {
	// Not given until seen.
	given := false
	// Walk the options that were set.
	flag.Visit(func(f *flag.Flag) {
		// The one we look for.
		if f.Name == "listen" {
			// Seen.
			given = true
		} // end of the name check
	}) // end of the walk
	// The answer.
	return given
} // end of listenGiven

// chooseListen picks the listen address: the -listen option when it was given, otherwise this computer only; the second value names the layer. The address itself is checked by checkLocalListen, so only this computer's own addresses ever reach the server.
func chooseListen(flagValue string, flagGiven bool) (string, string) {
	// The command line wins.
	if flagGiven {
		// Use it.
		return flagValue, sourceFlag
	} // end of the option case
	// Otherwise this computer only.
	return defaultListen, sourceDefault
} // end of chooseListen

// launchURL turns a listen address (host:port) into the address a browser on this computer opens.
func launchURL(listen string) string {
	// The port is the part after the last colon.
	port := listen[strings.LastIndex(listen, ":")+1:]
	// Always this computer.
	return "http://127.0.0.1:" + port + "/"
} // end of launchURL

// formatCheck turns one check result into the single status line the -check option prints.
func formatCheck(res checkResult) string {
	// A successful check says ONLINE, the version and the time taken.
	if res.Online {
		// Build the online line; %s is text and %d is a whole number.
		return fmt.Sprintf("ONLINE  version %s  %d ms", res.Version, res.Elapsed.Milliseconds())
	} // end of the online case
	// A failed check says OFFLINE, the reason and the time taken.
	return fmt.Sprintf("OFFLINE  %s  %d ms", res.Reason, res.Elapsed.Milliseconds())
} // end of formatCheck

// runModels fetches both lists, prints the report, and returns the exit code (0 = printed, 1 = Ollama could not be read).
func runModels(addr ollamaAddress) int {
	// An empty context with no deadline; each request has its own timeout.
	ctx := context.Background()
	// Fetch the installed models.
	installed, err := fetchInstalled(ctx, addr.URL, defaultCheckTimeout)
	// A failure here means Ollama could not be read.
	if err != nil {
		// Print one OFFLINE line with the plain reason, like -check does.
		fmt.Println("OFFLINE  " + err.Error())
		// Exit code 1 means failure.
		return 1
	} // end of the installed check
	// Fetch the loaded models.
	loaded, err := fetchLoaded(ctx, addr.URL, defaultCheckTimeout)
	// A failure here also means Ollama could not be read.
	if err != nil {
		// Print one OFFLINE line with the plain reason.
		fmt.Println("OFFLINE  " + err.Error())
		// Exit code 1 means failure.
		return 1
	} // end of the loaded check
	// Print the whole report; time.Now() is the clock used for the "time until unload" column.
	fmt.Println(renderReport(installed, loaded, time.Now()))
	// Exit code 0 means success.
	return 0
} // end of runModels

// options is what was written on the command line.
type options struct {
	// listen is the -listen option: where the page is served.
	listen string
	// ollama is the -ollama-url option; empty means "not given".
	ollama string
	// launch is the -launch switch.
	launch bool
	// check is the -check switch.
	check bool
	// models is the -models switch.
	models bool
	// install is the -install switch.
	install bool
	// links is the -check-links switch.
	links bool
} // end of options

// parseOptions defines every option, reads the command line, and returns what was written.
func parseOptions() options {
	// The values are filled in by flag.Parse below.
	var o options
	// Define a -listen option: its name, its default value, and the help text shown by -h.
	flag.StringVar(&o.listen, "listen", defaultListen, "address and port for the monitor page, as host:port")
	// Define an -ollama-url option; empty means "not given", so the environment variable or the default is used.
	flag.StringVar(&o.ollama, "ollama-url", "", "address of the Ollama server; overrides the LLMSCONTROLDOCK_OLLAMA_URL environment variable, or the older OCC_OLLAMA_URL (default http://127.0.0.1:11434)")
	// Define a -launch switch: what a double-click on the desktop icon runs; it opens the page and starts the monitor first when it is not running.
	flag.BoolVar(&o.launch, "launch", false, "open the monitor page in the browser, starting the monitor in the background first when it is not running (this is what the desktop icon runs)")
	// Define a -check switch: false unless given on the command line.
	flag.BoolVar(&o.check, "check", false, "check Ollama once, print one status line, and exit (0 = online, 1 = offline)")
	// Define a -models switch: false unless given on the command line.
	flag.BoolVar(&o.models, "models", false, "print the installed and loaded models as tables, and exit (0 = printed, 1 = Ollama not reachable)")
	// Define an -install switch: the optional installation for the current user, after asking.
	flag.BoolVar(&o.install, "install", false, "install this program for the current user after asking: shows the System check, creates the folders, copies the program to its standard place and creates the desktop icon (no administrator rights needed)")
	// Define a -check-links switch: opens every reference address of the comparison page once, prints the result, and exits (the only time the program contacts the internet).
	flag.BoolVar(&o.links, "check-links", false, "open every reference address of the comparison page once, print which answer, and exit (0 = all answered, 1 = at least one did not)")
	// Read the command line now, so the values above are filled in.
	flag.Parse()
	// What was written.
	return o
} // end of parseOptions

// modeCount says how many of the one-shot modes were given; they cannot be combined.
func (o options) modeCount() int {
	// How many so far.
	modes := 0
	// Count the modes that were given.
	for _, on := range []bool{o.check, o.models, o.links, o.launch, o.install} {
		// One more mode.
		if on {
			// Count it.
			modes++
		} // end of the mode check
	} // end of the loop
	// The count.
	return modes
} // end of modeCount

// prepare renames the old folders, reads the saved settings and decides the Ollama address; an unusable address ends the program with a clear message.
func prepare(o options) (*settingsStore, ollamaAddress) {
	// Before version 0.31.0 the program had another name (see legacyname.go) and its three folders carried it; rename them once, before anything reads or creates a folder, so the saved settings, results and history are found.
	for _, msg := range migrateLegacyRoots() {
		// Say so in the log.
		log.Print(msg)
	} // end of the rename loop
	// The saved settings are read first (a damaged file is ignored with a note).
	dir, dirNote := settingsFolder()
	// Version 0.25.0 kept the check history and the icon picture in the configuration folder; copy them once to the state and data folders (the old files are left in place).
	for _, msg := range migrateOldFiles(dir, dataRoot(), stateRoot()) {
		// Say so in the log.
		log.Print(msg)
	} // end of the copy loop
	// Open the store.
	store := openSettingsStore(dir, dirNote)
	// The check history belongs in the state folder.
	store.stateDir = stateRoot()
	// Tell the person when the file was ignored.
	if n := store.noteText(); n != "" {
		// Print the note.
		log.Print(n)
	} // end of the note check
	// The address: option, then environment variable, then saved setting, then default.
	addr, err := resolveWithSaved(o.ollama, ollamaFromEnv(os.Getenv), store.get().OllamaURL)
	// If the address is unusable, stop with a clear message and a failure exit code.
	if err != nil {
		// log.Fatalf prints the message and exits with code 1.
		log.Fatalf("%v", err)
	} // end of the address check
	// Print the address (any password shown as xxxxx) and which layer supplied it.
	log.Printf("Ollama address: %s (from %s)", addr.URL.Redacted(), addr.Source)
	// The settings and the address.
	return store, addr
} // end of prepare

// runCheck knocks once, prints the result, and returns the exit code (0 = online, 1 = offline).
func runCheck(addr ollamaAddress) int {
	// Ask Ollama once, waiting at most the default timeout.
	res := checkOllama(context.Background(), addr.URL, defaultCheckTimeout)
	// Print the single status line.
	fmt.Println(formatCheck(res))
	// Exit with 0 when online, so scripts can tell it worked.
	if res.Online {
		// The success code.
		return 0
	} // end of the online case
	// The failure code.
	return 1
} // end of runCheck

// runOneShot runs the mode that was asked for, if any; done is true when one ran, and then code is the exit code and the web page is not started.
func runOneShot(o options, addr ollamaAddress, store *settingsStore) (code int, done bool) {
	// The install mode: the System check, the plan, the question, then the steps (real input, output, Ollama address, program file and desktop).
	if o.install {
		// Run it.
		return runInstall(installEnv{in: os.Stdin, out: os.Stdout, ollama: addr.URL, exe: os.Executable, desktop: realDesktopEnv()}), true
	} // end of the install mode
	// In -models mode, print both tables and leave without starting the web page.
	if o.models {
		// Run it.
		return runModels(addr), true
	} // end of the models mode
	// In -check mode, knock once, print the result, and leave without starting the web page.
	if o.check {
		// Run it.
		return runCheck(addr), true
	} // end of the check mode
	// In -launch mode, open the page (starting the monitor first when needed) and leave.
	if o.launch {
		// The address the page is served on, by the same precedence as when serving.
		la, _ := chooseListen(o.listen, listenGiven())
		// Run it.
		return runLaunch(launchURL(la), store.stateFolder()), true
	} // end of the launch mode
	// No one-shot mode: the page is served.
	return 0, false
} // end of runOneShot

// buildMonitor builds the monitor and starts its background checks, so the charts have no gaps while the page is closed; they end with the program.
func buildMonitor(addr ollamaAddress, store *settingsStore, listenAddr, listenSource string) *monitor {
	// The monitor holds the counters and the history of checks.
	mon := newMonitorWith(store)
	// The real desktop, so the first-run banner and the Settings buttons can place the icon.
	mon.denv = realDesktopEnv()
	// The first start shows the System check.
	mon.firstRunCheck = true
	// Tell the Settings page how the program was started.
	mon.run = runInfo{Listen: listenAddr, ListenSource: listenSource}
	// Start the background checks; they end with the program.
	mon.start(context.Background(), addr.URL, defaultCheckTimeout, sampleEvery)
	// The running monitor.
	return mon
} // end of buildMonitor

// wireStop sets what every stop does (the Stop button, Ctrl+C, a termination request): save the history if switched on, shut the web server down, then close stopped. onceStop makes it run only the first time it is asked.
func wireStop(server *http.Server, store *settingsStore, mon *monitor, stopped chan struct{}) {
	// The last step of every stop.
	stopRequest = onceStop(func() {
		// In the background, so the request that asked for it can finish.
		go func() {
			// A time limit for the polite shutdown: at most 5 seconds for requests that are still running.
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			// Release the timer at the end.
			defer cancel()
			// With the history file switched on, write the checks one last time, so a stop loses nothing.
			if store.get().SaveHistory && !noSaveOnStop.Load() {
				// A failed write is not fatal.
				_ = store.saveSamples(mon.hist.all())
			} // end of the history write
			// Ask politely first.
			if err := server.Shutdown(ctx); err != nil {
				// Requests that would not finish are cut off.
				server.Close()
			} // end of the shutdown check
			// Tell main that it can leave.
			close(stopped)
		}() // end of the goroutine
	}) // end of stopRequest
} // end of wireStop

// serve starts the monitor and the web page and returns when the program is stopped; a failure to serve ends the program with an error code.
func serve(o options, addr ollamaAddress, store *settingsStore) {
	// The listen address: the -listen option if it was given, else this computer only.
	listenAddr, listenSource := chooseListen(o.listen, listenGiven())
	// The monitor, already checking in the background.
	mon := buildMonitor(addr, store, listenAddr, listenSource)
	// The server, with the monitor built into the web interface, wrapped in the Host-name check from guard.go.
	server := newServer(listenAddr, hostGuard(newWebHandlerWith(addr, defaultCheckTimeout, mon), listenAddr))
	// Take the port first, so a busy port gets a clear message and not a half-started program.
	ln, listenErr := net.Listen("tcp", listenAddr)
	// The port could not be taken.
	if listenErr != nil {
		// Say why in plain words, and what to do.
		log.Print(listenFailureMessage(listenAddr, listenErr))
		// Leave with the error code.
		os.Exit(1)
	} // end of the listen check
	// Tell the person which address we are about to serve on.
	log.Printf("LLMsControlDock listening on http://%s (from %s; press Ctrl+C to stop)", listenAddr, listenSource)
	// Closed when the shutdown that the Stop button started has finished.
	stopped := make(chan struct{})
	// What every stop does.
	wireStop(server, store, mon, stopped)
	// From here on Ctrl+C and a termination request (SIGTERM) stop the program as cleanly as the Stop button does; the first one asks politely, a second one quits at once.
	startStopSignals()
	// Start serving on the port we hold; this call blocks (waits) until the server stops or fails.
	err := server.Serve(ln)
	// A shutdown asked for by the Stop button is a normal end, not an error.
	if errors.Is(err, http.ErrServerClosed) {
		// Wait until the shutdown has finished.
		<-stopped
		// Say why the program ends: from its page, or by Ctrl+C or a termination request.
		log.Printf("LLMsControlDock stopped %s", currentStopReason())
		// Leave with the success code.
		return
	} // end of the normal stop
	// If we get here the server has stopped for another reason; log.Fatal prints it and exits with an error code.
	log.Fatal(err)
} // end of serve

// main is where every Go program starts running.
func main() {
	// Read the command line.
	o := parseOptions()
	// The monitor has no password and its buttons can unload, delete and stop, so it only ever listens on this computer's own address; anything else is refused before anything starts.
	if err := checkLocalListen(o.listen); err != nil {
		// Say why and what to do instead, on the error output.
		fmt.Fprintln(os.Stderr, err)
		// Leave with the usage error code.
		os.Exit(2)
	} // end of the listen check
	// The one-shot modes cannot be combined; ask the person to choose one.
	if o.modeCount() > 1 {
		// log.Fatal prints the message and exits with code 1.
		log.Fatal("use only one of -check, -models, -check-links, -launch and -install")
	} // end of the combination check
	// In -check-links mode, no Ollama is needed: open the reference addresses, print the result and leave.
	if o.links {
		// Run it and leave with its exit code.
		os.Exit(runCheckLinks(compareReferences, newLinkClient(), referencesChecked, os.Stdout))
	} // end of the links mode
	// The saved settings and the Ollama address: option, then environment variable, then saved setting, then default.
	store, addr := prepare(o)
	// A one-shot mode runs and leaves with its exit code.
	if code, done := runOneShot(o, addr, store); done {
		// Leave.
		os.Exit(code)
	} // end of the one-shot modes
	// Otherwise serve the page until the program is stopped.
	serve(o, addr, store)
} // end of main
