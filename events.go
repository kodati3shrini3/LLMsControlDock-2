// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// fmt builds the texts of the lines.
	"fmt"
	// sort puts the names in a fixed order, so the lines of one check always come in the same order.
	"sort"
	// strconv writes the number that identifies an event.
	"strconv"
	// sync keeps two page requests from changing the log at the same moment.
	"sync"
	// time holds the moment of each line.
	"time"
) // end of imports

// maxEvents is how many lines the log keeps in memory; older ones are dropped.
const maxEvents = 200

// shownEvents is how many of the newest lines the panel shows.
const shownEvents = 10

// eventFullLayout is how the start of the monitor is written (date, time and zone name, like every time on every page).
const eventFullLayout = "2 Jan 2006 15:04:05 MST"

// eventDayLayout is how a line of today is written: the time and the zone name.
const eventDayLayout = "15:04:05 MST"

// eventOtherDayLayout is how a line of an earlier day is written: the day, the time and the zone name.
const eventOtherDayLayout = "2 Jan 15:04:05 MST"

// earlyMargin is how much of its timer a model must still have, when it disappears, to count as unloaded early; it is longer than one check, so a model whose timer simply ran out is never called early.
const earlyMargin = 30 * time.Second

// roomWindow is how long before or after an early unload the load of another model counts as the probable reason.
const roomWindow = 60 * time.Second

// ownUnloadWindow is how long a model that this program unloaded itself stays excused from the early-unload line.
const ownUnloadWindow = 2 * time.Minute

// stayLoadedAfter is the time left above which a model counts as set to stay loaded, which has no timer to end early (the same limit as the table's timer).
const stayLoadedAfter = 30 * 24 * time.Hour

// noticeWindow is how long an early unload stays worth a notice at the top of the page; after that it is only a line in the log.
const noticeWindow = 60 * time.Minute

// earlyLine is the first part of an early-unload line: the model and how much of its timer was left (%s marks each value).
const earlyLine = "Model unloaded early: %s, about %s before its timer ended."

// labelProbable leads the reason when another model loaded around the same time.
const labelProbable = "Probable reason:"

// labelUnknown leads the reason when nothing points to a cause.
const labelUnknown = "Reason not known to this monitor:"

// reasonRoomFormat is the probable reason, with the model that loaded (%s marks it).
const reasonRoomFormat = "Ollama unloaded it to make room for %s. Ollama does this when it estimates that a new model needs more memory than is free, and its estimate can be much higher than the real use."

// reasonUnknown is the reason sentence when nothing points to a cause.
const reasonUnknown = "Ollama, another app or a command stopped it."

// eventEntry is one line of the log.
type eventEntry struct {
	// At is the moment the change was seen.
	At time.Time
	// Symbol is the small sign in front of the words; the words carry the meaning too.
	Symbol string
	// Text says what changed, in plain words.
	Text string
	// Label is the bold lead-in of the reason; it stays empty for lines that carry no reason.
	Label string
	// Reason is the sentence after the label.
	Reason string
	// Early is true for a "Model unloaded early" line, whose reason may still be filled in by a model that loads a moment later.
	Early bool
	// Name is the model an early line is about.
	Name string
} // end of eventEntry

// eventRow is one line as the page draws it.
type eventRow struct {
	// Time is the moment with its zone name.
	Time string
	// Symbol is the sign in front of the words.
	Symbol string
	// Text says what changed.
	Text string
	// Label is the bold lead-in of the reason, empty when the line has none.
	Label string
	// Reason is the sentence after the label.
	Reason string
} // end of eventRow

// eventsView is the log as the page draws it.
type eventsView struct {
	// Rows are the newest lines, newest first.
	Rows []eventRow
	// Shown is how many lines are drawn.
	Shown int
	// Total is how many lines the log holds.
	Total int
	// Started is when the monitor started, with its zone name.
	Started string
} // end of eventsView

// eventLog remembers what Ollama looked like at the previous check and writes a line for each difference. It lives in memory only: it starts again when the monitor program starts, and it never holds any text of prompts or answers.
type eventLog struct {
	// mu protects every field below.
	mu sync.Mutex
	// seen is true after the first check; that check only sets the starting point.
	seen bool
	// started is the moment of the first check.
	started time.Time
	// online says whether Ollama answered at the previous check.
	online bool
	// version is the last version Ollama reported.
	version string
	// haveLists is true once the model lists were read at least once.
	haveLists bool
	// installed holds the names of the installed models at the last successful read.
	installed map[string]bool
	// loaded holds the names of the loaded models at the last successful read.
	loaded map[string]bool
	// expires holds the unload time of each loaded model at the last successful read.
	expires map[string]time.Time
	// loadedAt holds the moment each model was seen to load while this log has been running.
	loadedAt map[string]time.Time
	// entries are the lines, oldest first.
	entries []eventEntry
} // end of eventLog

// plural writes a count with the word in the right form, for example "1 model" and "6 models".
func plural(n int, word string) string {
	// One.
	if n == 1 {
		// Singular.
		return fmt.Sprintf("1 %s", word)
	} // end of the one check
	// Any other number.
	return fmt.Sprintf("%d %ss", n, word)
} // end of plural

// add appends one line and drops the oldest when there are too many; the caller holds the lock.
func (l *eventLog) add(at time.Time, symbol, text string) {
	// A line with no reason.
	l.addEntry(eventEntry{At: at, Symbol: symbol, Text: text})
} // end of add

// addEntry appends a finished line and drops the oldest when there are too many; the caller holds the lock.
func (l *eventLog) addEntry(e eventEntry) {
	// The new line.
	l.entries = append(l.entries, e)
	// Too many: keep the newest ones.
	if len(l.entries) > maxEvents {
		// Drop the oldest.
		l.entries = append([]eventEntry(nil), l.entries[len(l.entries)-maxEvents:]...)
	} // end of the size check
} // end of addEntry

// names returns the keys of a set in alphabetical order.
func names(set map[string]bool) []string {
	// The list.
	out := make([]string, 0, len(set))
	// Fill it.
	for n := range set {
		// One name.
		out = append(out, n)
	} // end of the loop
	// A fixed order.
	sort.Strings(out)
	// Hand it back.
	return out
} // end of names

// observe compares what Ollama reports now with what it reported at the previous check, and writes a line for each difference. listsOK is false when the model lists could not be read, and then no model line is written.
func (l *eventLog) observe(now time.Time, online bool, version, reason string, listsOK bool, installed []installedModel, loaded []loadedModel) {
	// One at a time.
	l.mu.Lock()
	// Release at the end.
	defer l.mu.Unlock()
	// The sets of names now, and the sizes of the loaded models for the lines.
	instNow, loadNow, loadSize := map[string]bool{}, map[string]bool{}, map[string]int64{}
	// Fill them only when the lists were read.
	if listsOK {
		// The installed names.
		for _, m := range installed {
			// One name.
			instNow[m.Name] = true
		} // end of the installed loop
		// The loaded names and sizes.
		for _, m := range loaded {
			// One name.
			loadNow[m.Name] = true
			// Its size.
			loadSize[m.Name] = m.Size
		} // end of the loaded loop
	} // end of the lists check
	// The first check only sets the starting point and writes the first line.
	if !l.seen {
		// Remember it.
		l.seen, l.started, l.online = true, now, online
		// The line depends on what is known.
		switch {
		// Offline at the start.
		case !online:
			// Say so, with the reason.
			l.add(now, "●", "Monitor started: Ollama offline ("+reason+")")
		// Online and the lists were read.
		case listsOK:
			// The loaded part.
			state := "none loaded"
			// Some are loaded.
			if len(loadNow) > 0 {
				// Count them.
				state = fmt.Sprintf("%d loaded", len(loadNow))
			} // end of the loaded check
			// Say it.
			l.add(now, "●", fmt.Sprintf("Monitor started: Ollama online, %s installed, %s", plural(len(instNow), "model"), state))
		// Online, lists not read.
		default:
			// Say so.
			l.add(now, "●", "Monitor started: Ollama online")
		} // end of the line choice
		// Keep the version.
		if online {
			// The version.
			l.version = version
		} // end of the version check
		// Keep the starting lists.
		if listsOK {
			// Remember them, with the unload times, and start the record of loads empty.
			l.installed, l.loaded, l.haveLists = instNow, loadNow, true
			// The unload times of the models loaded at the start, and no load moments yet.
			l.expires, l.loadedAt = expiryMap(loaded), map[string]time.Time{}
		} // end of the lists check
		// Nothing more to compare.
		return
	} // end of the first check
	// Ollama went offline or came back.
	if online != l.online {
		// It came back.
		if online {
			// Say so, with the version.
			l.add(now, "✔", "Ollama is back online (version "+version+")")
		} else { // it went away
			// Say so, with the reason.
			l.add(now, "✖", "Ollama went offline: "+reason)
		} // end of the direction check
	} // end of the online check
	// Remember the state.
	l.online = online
	// An online Ollama may have been updated.
	if online && version != "" {
		// A different version than the last one seen.
		if l.version != "" && l.version != version {
			// Say so.
			l.add(now, "↻", "Ollama updated from "+l.version+" to "+version)
		} // end of the version check
		// Remember it.
		l.version = version
	} // end of the version block
	// Model lines only when the lists were read now and before.
	if listsOK {
		// A starting point exists.
		if l.haveLists {
			// Loaded and unloaded models, in name order.
			for _, n := range names(loadNow) {
				// A model that was not loaded before.
				if !l.loaded[n] {
					// The size, when Ollama reports one.
					size := ""
					// A size is known.
					if loadSize[n] > 0 {
						// Write it.
						size = " (" + formatSize(loadSize[n]) + ")"
					} // end of the size check
					// Say so.
					l.add(now, "▲", "Model loaded: "+n+size)
					// Remember when it loaded, for the reason of an early unload around the same time.
					l.noteLoad(now, n)
				} // end of the new check
			} // end of the loaded loop
			// Models that are not loaded any more.
			for _, n := range names(l.loaded) {
				// Gone from the list.
				if !loadNow[n] {
					// Say so, with a reason when it left before its timer ended.
					l.noteGone(now, n, loadNow)
				} // end of the gone check
			} // end of the unloaded loop
			// Installed models.
			for _, n := range names(instNow) {
				// A model that was not there before.
				if !l.installed[n] {
					// Say so.
					l.add(now, "＋", "Model installed: "+n)
				} // end of the new check
			} // end of the installed loop
			// Removed models.
			for _, n := range names(l.installed) {
				// Gone from the list.
				if !instNow[n] {
					// Say so.
					l.add(now, "－", "Model removed: "+n)
				} // end of the gone check
			} // end of the removed loop
		} // end of the starting point check
		// Remember the lists for the next check.
		l.installed, l.loaded, l.haveLists = instNow, loadNow, true
		// And the unload times, which the next check needs to tell an early unload from a timer that ran out.
		l.expires = expiryMap(loaded)
	} // end of the lists block
} // end of observe

// expiryMap collects the unload time of each loaded model that reports a readable one.
func expiryMap(loaded []loadedModel) map[string]time.Time {
	// The result.
	out := map[string]time.Time{}
	// Go through the loaded models.
	for _, m := range loaded {
		// Keep the time only when it can be read.
		if t, ok := m.expiresTime(); ok {
			// Store it under the name.
			out[m.Name] = t
		} // end of the readable check
	} // end of the loop
	// Hand it back.
	return out
} // end of expiryMap

// ownUnloadList remembers the models that this program asked Ollama to unload, so that such an unload is never described as an early one.
type ownUnloadList struct {
	// mu protects the map.
	mu sync.Mutex
	// at holds the moment of the request for each model name.
	at map[string]time.Time
} // end of ownUnloadList

// ownUnloads is the one list of the program, because the unload code and the event log do not know each other.
var ownUnloads = &ownUnloadList{}

// mark records that an unload of the model was just requested; older marks are dropped.
func (o *ownUnloadList) mark(name string, now time.Time) {
	// One at a time.
	o.mu.Lock()
	// Release at the end.
	defer o.mu.Unlock()
	// Start the map on first use.
	if o.at == nil {
		// An empty map.
		o.at = map[string]time.Time{}
	} // end of the first-use check
	// Forget the old marks, so the map cannot grow without end.
	for n, t := range o.at {
		// Older than the window.
		if now.Sub(t) > ownUnloadWindow {
			// Drop it.
			delete(o.at, n)
		} // end of the age check
	} // end of the loop
	// Remember this one.
	o.at[name] = now
} // end of mark

// recent says whether this program asked for an unload of the model within the window.
func (o *ownUnloadList) recent(name string, now time.Time) bool {
	// One at a time.
	o.mu.Lock()
	// Release at the end.
	defer o.mu.Unlock()
	// The mark, if any.
	t, ok := o.at[name]
	// Marked, and not too long ago.
	return ok && now.Sub(t) <= ownUnloadWindow
} // end of recent

// leftText writes how much of the timer was left, in the same short words as the table ("4 min", "45 s").
func leftText(d time.Duration) string {
	// Hours and minutes for a long timer.
	if d >= time.Hour {
		// Whole hours, then the whole minutes.
		return fmt.Sprintf("%d h %d min", int(d/time.Hour), int(d%time.Hour/time.Minute))
	} // end of the hours case
	// Whole minutes, never rounded up.
	if d >= time.Minute {
		// Minutes.
		return fmt.Sprintf("%d min", int(d/time.Minute))
	} // end of the minutes case
	// Whole seconds.
	return fmt.Sprintf("%d s", int(d/time.Second))
} // end of leftText

// noteLoad remembers when a model loaded, and gives the reason to an early unload of the last minute that had none; the caller holds the lock.
func (l *eventLog) noteLoad(now time.Time, name string) {
	// Start the record on first use.
	if l.loadedAt == nil {
		// An empty record.
		l.loadedAt = map[string]time.Time{}
	} // end of the first-use check
	// Remember the moment.
	l.loadedAt[name] = now
	// Look at the newest lines first; they are the ones that can still be within the window.
	for i := len(l.entries) - 1; i >= 0; i-- {
		// One line.
		e := l.entries[i]
		// Older lines are too old.
		if now.Sub(e.At) > roomWindow {
			// Stop.
			break
		} // end of the age check
		// An early unload of another model that so far has no known reason.
		if e.Early && e.Label == labelUnknown && e.Name != name {
			// The loading of this model is now the probable reason.
			l.entries[i].Label, l.entries[i].Reason = labelProbable, fmt.Sprintf(reasonRoomFormat, name)
		} // end of the early check
	} // end of the loop
} // end of noteLoad

// recentLoad returns the model that loaded last within the window and is loaded now, other than the given one; empty when there is none.
func (l *eventLog) recentLoad(now time.Time, except string, loadNow map[string]bool) string {
	// The best so far.
	best, bestAt := "", time.Time{}
	// Go through the loads that are known.
	for n, at := range l.loadedAt {
		// Not the model itself, still loaded, and within the window.
		if n == except || !loadNow[n] || now.Sub(at) > roomWindow {
			// Skip it.
			continue
		} // end of the filter
		// The newest wins; a tie goes to the name that comes first, so the result never varies.
		if best == "" || at.After(bestAt) || at.Equal(bestAt) && n < best {
			// Keep it.
			best, bestAt = n, at
		} // end of the compare
	} // end of the loop
	// Hand it back.
	return best
} // end of recentLoad

// noteGone writes the line for a model that is no longer loaded; the caller holds the lock. A model that left well before its own timer, and that this program did not unload, gets an early line with a reason.
func (l *eventLog) noteGone(now time.Time, name string, loadNow map[string]bool) {
	// The unload time that was known at the previous check.
	exp, known := l.expires[name]
	// How much of the timer was left.
	left := exp.Sub(now)
	// An unload by this program, no timer, a timer that ran out, or one set to stay loaded: the plain line.
	if ownUnloads.recent(name, now) || !known || left <= earlyMargin || left > stayLoadedAfter {
		// Say it plainly.
		l.add(now, "▼", "Model unloaded: "+name)
		// Done.
		return
	} // end of the plain case
	// The line, without a reason yet.
	e := eventEntry{At: now, Symbol: "▼", Text: fmt.Sprintf(earlyLine, name, leftText(left)), Early: true, Name: name}
	// Another model that loaded around now is the probable reason.
	if other := l.recentLoad(now, name, loadNow); other != "" {
		// Name it, with the careful label.
		e.Label, e.Reason = labelProbable, fmt.Sprintf(reasonRoomFormat, other)
	} else { // nothing points to a cause
		// Say plainly that it is not known.
		e.Label, e.Reason = labelUnknown, reasonUnknown
	} // end of the reason choice
	// Keep the line.
	l.addEntry(e)
} // end of noteGone

// latestEarly returns the newest early-unload line that is not older than the notice window, and whether there is one.
func (l *eventLog) latestEarly(now time.Time) (eventRow, string, bool) {
	// One at a time.
	l.mu.Lock()
	// Release at the end.
	defer l.mu.Unlock()
	// From the newest line backwards.
	for i := len(l.entries) - 1; i >= 0; i-- {
		// One line.
		e := l.entries[i]
		// A line older than the window means every earlier one is older still.
		if now.Sub(e.At) > noticeWindow {
			// Nothing to show.
			break
		} // end of the age check
		// The newest early line.
		if e.Early {
			// The row as the page draws it, and the number that tells this event from any other.
			return eventRow{Time: eventTime(e.At, now), Symbol: e.Symbol, Text: e.Text, Label: e.Label, Reason: e.Reason}, strconv.FormatInt(e.At.UnixNano(), 10), true
		} // end of the early check
	} // end of the loop
	// None.
	return eventRow{}, "", false
} // end of latestEarly

// eventTime writes the moment of a line: the time of today with its zone name, or the day too for an earlier day.
func eventTime(at, now time.Time) string {
	// The same calendar day in the zone of the line.
	if at.Year() == now.In(at.Location()).Year() && at.YearDay() == now.In(at.Location()).YearDay() {
		// The time only.
		return at.Format(eventDayLayout)
	} // end of the day check
	// The day and the time.
	return at.Format(eventOtherDayLayout)
} // end of eventTime

// view copies the newest lines for the page, newest first.
func (l *eventLog) view(now time.Time) eventsView {
	// One at a time.
	l.mu.Lock()
	// Release at the end.
	defer l.mu.Unlock()
	// The view.
	v := eventsView{Total: len(l.entries)}
	// When the monitor started.
	if l.seen {
		// With its zone name.
		v.Started = l.started.Format(eventFullLayout)
	} // end of the started check
	// From the newest to older ones, at most the shown number.
	for i := len(l.entries) - 1; i >= 0 && len(v.Rows) < shownEvents; i-- {
		// One line.
		e := l.entries[i]
		// Add it.
		v.Rows = append(v.Rows, eventRow{Time: eventTime(e.At, now), Symbol: e.Symbol, Text: e.Text, Label: e.Label, Reason: e.Reason})
	} // end of the loop
	// How many are drawn.
	v.Shown = len(v.Rows)
	// Hand it back.
	return v
} // end of view
