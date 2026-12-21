// Package main tells Go that this test belongs to the same program as charts.go.
package main

import ( // import lists the packages this test uses.
	"strings" // Searching the sentences.
	"testing" // The test framework.
	"time"    // Moments and lengths.
) // end of the import list

// splitNow is a fixed moment for the tests.
var splitNow = time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

// TestWindowSamples checks that only checks inside the window are kept, edges included, in their order.
func TestWindowSamples(t *testing.T) {
	// The window is the last 10 minutes.
	start := splitNow.Add(-10 * time.Minute)
	// One before, the start, one inside, the end, one after.
	all := []sample{{At: start.Add(-time.Second)}, {At: start}, {At: splitNow.Add(-time.Minute)}, {At: splitNow}, {At: splitNow.Add(time.Second)}}
	// Pick.
	got := windowSamples(all, start, splitNow)
	// Three are inside.
	if len(got) != 3 || !got[0].At.Equal(start) || !got[2].At.Equal(splitNow) {
		// Report it.
		t.Errorf("got %+v", got)
	} // end of the check
	// No samples: none.
	if len(windowSamples(nil, start, splitNow)) != 0 {
		// Report it.
		t.Error("samples from nothing")
	} // end of the empty check
} // end of TestWindowSamples

// TestClassifyBlocks checks the blocks and the numbers: a failure keeps its block bad, the end lands in the last block, and the answer times are tracked.
func TestClassifyBlocks(t *testing.T) {
	// A 60-minute window gives blocks of one minute.
	window := 60 * time.Minute
	// The start.
	start := splitNow.Add(-window)
	// An answer in block 0, a failure and an answer in block 5, and a check exactly at the end.
	in := []sample{
		{At: start, Online: true, Ms: 30},
		{At: start.Add(5 * time.Minute), Online: false},
		{At: start.Add(5*time.Minute + time.Second), Online: true, Ms: 10},
		{At: splitNow, Online: true, Ms: 20},
	}
	// Classify.
	classes, tally := classifyBlocks(in, start, window)
	// Sixty blocks.
	if len(classes) != stateCells {
		// Report it.
		t.Fatalf("%d blocks", len(classes))
	} // end of the length check
	// The first, the failed one that stays bad, an empty one and the last.
	if classes[0] != "ok" || classes[5] != "bad" || classes[6] != "none" || classes[stateCells-1] != "ok" {
		// Report it.
		t.Errorf("classes %v", classes)
	} // end of the classes check
	// The numbers.
	if tally.failed != 1 || tally.answered != 3 || tally.lo != 10 || tally.hi != 30 || tally.last != 20 || !tally.lastFail.Equal(start.Add(5*time.Minute)) {
		// Report it.
		t.Errorf("tally %+v", tally)
	} // end of the numbers check
} // end of TestClassifyBlocks

// TestStateBar checks the places and the counts of the blocks.
func TestStateBar(t *testing.T) {
	// Three blocks of each kind, the rest empty.
	classes := make([]string, stateCells)
	// Fill them.
	for i := range classes {
		// Default.
		classes[i] = "none"
	} // end of the loop
	// Some answered and some failed.
	classes[0], classes[1], classes[2], classes[3] = "ok", "ok", "bad", "ok"
	// Build.
	cells, ok, bad, none := stateBar(classes)
	// The counts.
	if len(cells) != stateCells || ok != 3 || bad != 1 || none != stateCells-4 {
		// Report it.
		t.Errorf("%d cells, %d ok, %d bad, %d none", len(cells), ok, bad, none)
	} // end of the counts check
	// The places step by the width of a block.
	if cells[0].X != 0 || cells[1].X != chartWidth/stateCells || cells[2].Class != "bad" {
		// Report it.
		t.Errorf("cells %+v", cells[:3])
	} // end of the places check
} // end of TestStateBar

// TestSummaryWords checks the sentence, the failure moment, the young-monitor note and the warning sign.
func TestSummaryWords(t *testing.T) {
	// The window.
	window := 30 * time.Minute
	// All answered, watched for the whole window: just the sentence, no sign.
	s, warn := summaryWords(10, chartTally{}, "30 minutes", window, window)
	// Check it.
	if s != "Ollama answered 100 % of 10 checks in the last 30 minutes; 0 failed." || warn {
		// Report it.
		t.Errorf("clean: %q %v", s, warn)
	} // end of the clean check
	// One of four failed, and a young monitor.
	when := time.Date(2026, 5, 1, 11, 59, 1, 0, time.UTC)
	// Build.
	s, warn = summaryWords(4, chartTally{failed: 1, lastFail: when}, "30 minutes", 90*time.Second, window)
	// The parts.
	for _, want := range []string{"75.0 % of 4 checks", "1 failed.", "Last failure at 11:59:01 UTC.", "Watching for 1 min 30 s so far."} {
		// Look for it.
		if !strings.Contains(s, want) {
			// Report it.
			t.Errorf("missing %q in %q", want, s)
		} // end of the check
	} // end of the loop
	// The sign is shown.
	if !warn {
		// Report it.
		t.Error("no warning sign for a failure")
	} // end of the sign check
	// A monitor watched for just under the window minus a minute is young; exactly that is not.
	if s, _ := summaryWords(1, chartTally{}, "30 minutes", window-time.Minute, window); strings.Contains(s, "Watching") {
		// Report it.
		t.Errorf("the edge counts as young: %q", s)
	} // end of the edge check
} // end of TestSummaryWords

// TestAnswerLines checks that failures and long pauses break the line, and that a lone point makes a dot but no line.
func TestAnswerLines(t *testing.T) {
	// The window and the interval.
	window, every := 10*time.Minute, 10*time.Second
	// The start.
	start := splitNow.Add(-window)
	// Two points, a failure, two points, a pause of more than three intervals, and one lone point.
	in := []sample{
		{At: start.Add(1 * time.Minute), Online: true, Ms: 10},
		{At: start.Add(70 * time.Second), Online: true, Ms: 20},
		{At: start.Add(80 * time.Second), Online: false},
		{At: start.Add(90 * time.Second), Online: true, Ms: 10},
		{At: start.Add(100 * time.Second), Online: true, Ms: 10},
		{At: start.Add(100*time.Second + 31*time.Second), Online: true, Ms: 10},
	}
	// Draw.
	segs, dots := answerLines(in, start, window, every, 50)
	// Two lines of two points, and five dots.
	if len(segs) != 2 || len(dots) != 5 || strings.Count(segs[0], " ") != 1 {
		// Report it.
		t.Errorf("%d lines %v, %d dots", len(segs), segs, len(dots))
	} // end of the check
	// Nothing answered: nothing drawn.
	if s, d := answerLines([]sample{{At: start, Online: false}}, start, window, every, 50); len(s) != 0 || len(d) != 0 {
		// Report it.
		t.Errorf("drawn from a failure: %v %v", s, d)
	} // end of the none check
} // end of TestAnswerLines

// TestAnswerAltWords checks both sentences.
func TestAnswerAltWords(t *testing.T) {
	// No answers.
	if s := answerAltWords(chartTally{}, 50, "5 minutes"); s != "No answer times: Ollama did not answer in the last 5 minutes." {
		// Report it.
		t.Errorf("none: %q", s)
	} // end of the none check
	// Some answers.
	s := answerAltWords(chartTally{answered: 2, lo: 3, hi: 90, last: 7}, 100, "5 minutes")
	// The numbers.
	if !strings.Contains(s, "scale 0 to 100 ms") || !strings.Contains(s, "lowest 3 ms, highest 90 ms, latest 7 ms") {
		// Report it.
		t.Errorf("some: %q", s)
	} // end of the numbers check
} // end of TestAnswerAltWords

// TestNumberRows checks the order, the dash for a failure, and the limit.
func TestNumberRows(t *testing.T) {
	// More checks than the table holds, oldest first.
	var in []sample
	// Build them.
	for i := 0; i < numbersRows+5; i++ {
		// One per second; every third fails.
		in = append(in, sample{At: splitNow.Add(time.Duration(i) * time.Second), Online: i%3 != 0, Ms: int64(i)})
	} // end of the loop
	// The rows.
	rows := numberRows(in)
	// The limit and the newest first.
	if len(rows) != numbersRows || rows[0].Time != in[len(in)-1].At.Format(chartRowLayout) {
		// Report it.
		t.Fatalf("%d rows, first %q", len(rows), rows[0].Time)
	} // end of the limit check
	// The oldest row kept is check 5, which answered.
	if last := rows[len(rows)-1]; last.Answer != "5 ms" || !last.Online {
		// Report it.
		t.Errorf("last row %+v", last)
	} // end of the oldest-row check
	// Row 0 is index 24: 24%3 == 0, a failure.
	if rows[0].Answer != "-" || rows[1].Answer != "23 ms" {
		// Report it.
		t.Errorf("answers %q %q", rows[0].Answer, rows[1].Answer)
	} // end of the answer check
	// No checks: no rows.
	if numberRows(nil) != nil {
		// Report it.
		t.Error("rows from nothing")
	} // end of the empty check
} // end of TestNumberRows
