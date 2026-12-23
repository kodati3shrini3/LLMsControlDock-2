// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// bytes builds the page in memory.
	// embed lets the page template be stored inside the executable (the blank name means we only need its side effect).
	_ "embed"
	// fmt builds the path texts of the arrows.
	"fmt"
	// html/template fills the page and escapes every value.
	"html/template"
	// log writes the reason when the page cannot be built.
	// net/http provides requests and status codes.
	"net/http"
	// strings splits text into lines.
	"strings"
) // end of imports

// helpTemplateText holds the Help page, stored inside the executable at build time.
//
//go:embed web/help.html
var helpTemplateText string

// helpLanes are the lanes (rows of who does what) every diagram uses, in this order.
var helpLanes = []string{"You", "LLMsControlDock", "Ollama", "ollama.com"}

// helpStep is one step of a topic: the lane that does it (an index into helpLanes) and what is done, in one short sentence.
type helpStep struct {
	// Lane is the index of the lane in helpLanes.
	Lane int
	// Text is what happens in this step.
	Text string
} // end of helpStep

// helpTopic is one help topic: a title, a plain introduction and the steps of its swimlane diagram.
type helpTopic struct {
	// ID is the name used for the link to this topic on the page.
	ID string
	// Title is the heading of the topic.
	Title string
	// Intro is one or two plain sentences before the diagram.
	Intro string
	// Steps are the steps, in order; a guide topic has none.
	Steps []helpStep
	// Guide holds the parts of a reading guide; a topic has either steps (a diagram) or a guide (tables of figures).
	Guide []helpGuidePart
} // end of helpTopic

// helpGuidePart is one part of a reading guide: a heading, a plain paragraph and, when there is one, a table of figures.
type helpGuidePart struct {
	// Heading is the part's heading.
	Heading string
	// Text is a plain paragraph under the heading.
	Text string
	// Command is a command to type, shown on its own line under the paragraph and never translated; empty when the part has none.
	Command string
	// Rows are the figures of this part; empty for a part with text only.
	Rows []helpGuideRow
} // end of helpGuidePart

// helpGuideRow is one figure of the Performance page, explained: its name as the page shows it, what it tells you, which way is better, and a real example.
// Means and Example are left empty for every figure that has a help bubble on the Performance page: they are then taken from that bubble, so the guide and the page always say the same.
type helpGuideRow struct {
	// Figure is the name as the Performance page shows it.
	Figure string
	// Means is what the figure tells you, in plain words (empty: taken from the figure's help bubble).
	Means string
	// Better says which way is better.
	Better string
	// Example is a real figure measured on the developer's test machine (empty: taken from the figure's help bubble).
	Example string
} // end of helpGuideRow

// fillGuide returns a copy of a guide in which every empty explanation and example is taken from the help bubble of the same figure.
func fillGuide(parts []helpGuidePart) []helpGuidePart {
	// The copy.
	out := make([]helpGuidePart, len(parts))
	// Each part.
	for i, part := range parts {
		// The part itself.
		out[i] = part
		// Its own copy of the rows, so the shared list is never changed.
		out[i].Rows = make([]helpGuideRow, len(part.Rows))
		// Each row.
		for j, row := range part.Rows {
			// The bubble of this figure, when it has one.
			if tip, ok := helpFor(row.Figure); ok {
				// The explanation, when none is written here.
				if row.Means == "" {
					// From the bubble.
					row.Means = tip.Plain
				} // end of the explanation check
				// The example, when none is written here.
				if row.Example == "" {
					// From the bubble.
					row.Example = tip.Example
				} // end of the example check
			} // end of the bubble check
			// Keep the row.
			out[i].Rows[j] = row
		} // end of the row loop
	} // end of the part loop
	// The filled copy.
	return out
} // end of fillGuide

// helpPerfGuideID is the name of the reading guide; the Performance and Compare pages link to it.
const helpPerfGuideID = "read-performance"

// helpOtherComputerID is the name of the topic that explains how to reach the page from another computer over SSH.
const helpOtherComputerID = "other-computer"

// helpTopics are the topics of the Help page, in the order a person typically meets them (first start, finding and loading a model, tuning, testing, comparing, tidying up, settings, stopping, uninstalling); each one is checked against what the program really does.
var helpTopics = []helpTopic{
	{
		ID:    "install",
		Title: "Install (optional), and where the files go",
		Intro: "Installing is optional: the program runs from wherever you put it and makes each folder when it first needs it. Running it once with -install does everything up front, after asking, without administrator rights. The About page shows where every folder is, on this computer and on Linux, Windows and macOS.",
		Steps: []helpStep{
			{0, "Run the program once with -install in a terminal."},
			{1, "Runs the System check and prints it."},
			{2, "Answers with its version."},
			{1, "Lists the folders, the program copy and the icon."},
			{0, "Type yes to agree; anything else stops."},
			{1, "Creates the three folders."},
			{1, "Copies the program to its standard place."},
			{1, "Creates the desktop icon and reports each step."},
		},
	},
	{
		ID:    "system-check",
		Title: "System check: what this computer offers",
		Intro: "The first time the program starts, it shows this report before the monitor. It lists the processors, memory and graphics cards of this computer, checks that Ollama is found and states what the tool needs. If a problem stops the tool from working fully, an alert lists the steps to fix it. The report stays available later in the footer bar. On the About page, the button Estimate what this program uses runs it again and adds what the operating system reports for this program; the figures are an estimate from that one run, and the models that Ollama holds are not counted.",
		Steps: []helpStep{
			{0, "Start LLMsControlDock for the first time."},
			{1, "Opens the System check before the monitor."},
			{1, "Reads this computer: processors, memory, graphics cards."},
			{1, "Asks Ollama for its version."},
			{2, "Answers with its version, or does not answer."},
			{1, "Shows the report. A problem opens an alert with the fixes."},
			{0, "Read it and press Continue to the monitor."},
			{1, "Remembers the answer and opens the monitor."},
		},
	},
	{
		ID:    "find-llm",
		Title: "Find LLM: from your needs to a model you can install",
		Intro: "Find LLM lists the models of the official Ollama library that fit what you tick and what this computer has. Each result says which of your choices it matched, has a table to compare its sizes, and warns you, with the steps to update, when it needs a newer Ollama than yours. Decision models, which classify or score text and do not chat, have their own tick. A label that ollama.com shows and this program does not know yet is named in a notice. The results are sorted by the day ollama.com last updated each model, newest first (shown as rounded words such as 6 days ago); the Sort by choice switches to most downloaded or name A to Z without a new search. It never installs anything: you copy a command and run it yourself. If ollama.com cannot be reached, a saved copy of the list is shown with its date and without versions. To look for one family, type its name in Search by name (for example qwen or mistral, several separated by commas): the ticks are cleared and every matching model is listed newest first, up to 30, including those that do not fit this computer, which are marked. Each size is marked Dense or MoE (mixture of experts), read from the model file details on ollama.com; Not known means it could not be read.",
		Steps: []helpStep{
			{0, "Open Find LLM from the monitor."},
			{1, "Shows the choices, with free disk and memory filled in."},
			{0, "Tick what you need and press Find LLM."},
			{1, "Asks ollama.com for the library list."},
			{3, "Sends the public list. Your choices are not sent."},
			{1, "Keeps matching models, asks for each one's versions."},
			{3, "Sends sizes, context lengths and update ages."},
			{1, "Asks each one's page which Ollama version it needs."},
			{3, "Sends the model's page."},
			{1, "Asks Ollama which models are installed."},
			{2, "Lists the installed models."},
			{1, "Asks Ollama which version it is."},
			{2, "Reports its version."},
			{1, "Checks every version against your limits and lists them."},
			{0, "Copy the command of a version that fits."},
			{2, "Downloads the model when you run the command."},
		},
	},
	{
		ID:    "load-model",
		Title: "Load a model into memory",
		Intro: "Loading puts an installed model into memory, so that it answers quickly. Nothing is loaded until you confirm. If the free memory is short or close to what the model needs, the page warns you first.",
		Steps: []helpStep{
			{0, "Press Load on the model's row in the monitor."},
			{1, "Shows the free memory and the memory the model needs."},
			{0, "Choose how long it stays loaded and confirm."},
			{1, "Asks Ollama to load the model."},
			{2, "Reads the model from disk into memory."},
			{1, "Asks Ollama until the model is listed as loaded."},
			{2, "Reports its loaded models."},
			{1, "Shows the result and the time before Ollama unloads it."},
		},
	},
	{
		ID:    "tune-model",
		Title: "Tune a model: inference parameters",
		// The introduction: where the parameters are stored, and why thinking is not one of them.
		Intro: "Inference parameters are stored inside the model in Ollama, so every program that loads the model without a value of its own uses them. The model must not be loaded: a loaded model keeps the settings it was loaded with. A saved setting can be changed but never emptied. The Modelfile button only shows the model's Modelfile, read-only. Thinking cannot be saved in a model. Each program chooses it for every request; the settings page shows how to turn it off.",
		Steps: []helpStep{
			{0, "Press the inference parameters icon on an unloaded model."},
			// The app asks Ollama on this computer (POST /api/show).
			{1, "Asks Ollama about the model."},
			// Ollama sends both in the same reply.
			{2, "Answers with the saved values and the thinking choices."},
			// The page is drawn from that reply.
			{1, "Shows the values, new fields and the thinking box."},
			{0, "Type the new values and press Review the changes."},
			{1, "Shows now and after saving, and warns that the model changes."},
			{0, "Press Yes, save them into the model."},
			{1, "Asks Ollama to save the values in the model."},
			{2, "Stores them inside the model."},
			{1, "Asks Ollama again what it reports and shows the result."},
		},
	},
	{
		ID:    "performance-test",
		Title: "Performance test of a model",
		Intro: "The test measures how fast a model runs on this machine. It uses the same fixed prompt every time and saves only numbers, never any text. Do not run it while the model is in use: a loaded model is refused, and the page warns when the machine looks busy.",
		Steps: []helpStep{
			{0, "Press Performance on an unloaded model's row."},
			{1, "Shows the cautions, the steps of the test and its time."},
			{0, "Make sure nobody uses the model and press Run."},
			{1, "Sends a warm-up request; its load time is the cold figure."},
			{2, "Loads the model from disk and answers."},
			{1, "Sends three timed requests and keeps the median."},
			{2, "Answers each timed request."},
			{1, "Reads Ollama's report and the machine; saves numbers only."},
			{2, "Unloads the model, so memory is left as it was found."},
			{1, "Shows the speed and the tests saved for this model."},
		},
	},
	{
		ID:    helpPerfGuideID,
		Title: "Read the results of a performance test",
		Intro: "The Performance page shows figures measured on this machine. Read them in three steps: check that the test was fair, read the main figures, then compare. Ollama publishes no official limits for fast or slow, so this guide gives none: compare models with each other, on the same machine. The examples were measured on the developer's test machine.",
		Guide: []helpGuidePart{
			{
				Heading: "1. Check that the test was fair",
				Text:    "Look at the warnings at the top of the results and at the table Machine condition during the test. When the machine was busy, the figures come out too low: run the test again when it is quiet.",
				Rows: []helpGuideRow{
					{Figure: "The machine looked busy (warning)", Means: "Other work was running when the test started.", Better: "No warning", Example: "The page names the reason: the graphics card was more than 10% busy, or the processor load was above half of its cores."},
					{Figure: "Other models loaded", Better: "None"},
					{Figure: "CPU load", Better: "At most half the number of cores (above that, the page warns)"},
					{Figure: "Swap in use", Better: "0"},
					{Figure: "GPU", Better: "At most 10% busy (above that, the page warns)"},
				},
			},
			{
				Heading: "2. Read the main figures (models that write text)",
				Text:    "Tokens are pieces of words; a short English word is often one token. Speeds are the middle value (median) of three timed runs.",
				Rows: []helpGuideRow{
					{Figure: "Answer speed", Better: "Higher"},
					{Figure: "Prompt reading speed", Better: "Higher"},
					{Figure: "Time to first word", Better: "Lower"},
					{Figure: "Total time", Better: "Lower"},
					{Figure: "Load time", Better: "Lower"},
					{Figure: "Processor split", Better: "100% on the graphics card"},
					{Figure: "Memory used", Better: "Lower leaves room for other models"},
				},
			},
			{
				Heading: "Embedding models (they turn text into numbers for search)",
				Text:    "An embedding model writes no text, so the page shows two other figures.",
				Rows: []helpGuideRow{
					{Figure: "Embedding time", Better: "Lower"},
					{Figure: "Vector length", Better: "Neither: it must fit your search system"},
				},
			},
			{
				Heading: "3. Compare fairly",
				Text:    "Compare only results from this same machine. One run can differ a little from the next, so when two models are close, run the test again before you decide. The Compare page puts the tested models side by side.",
				Rows: []helpGuideRow{
					{Figure: "Tokens counted", Better: "The same prompt version on both sides"},
					{Figure: "Change since the previous run", Better: "Up for speeds, down for times"},
				},
			},
			{
				Heading: "Which figure matters for your work",
				Text:    "For a chat, look first at Answer speed and Time to first word. For long documents, look at Prompt reading speed. If you switch models often, look at Load time. When a model is slow and Processor split shows a share on the processor, a smaller model or a smaller version may fit on the graphics card.",
			},
		},
	},
	{
		ID:    "compare-models",
		Title: "Compare tested models, and re-test",
		Intro: "Compare lists the models that already went through a performance test, in groups, with the reason for each group and how to read the figures. A re-test adds new results for a group and keeps the old ones. A loaded model is left alone, because it may be in use. A deleted model stays in the list with its name struck through and is not ranked; after you install it again, the name is shown as usual, or marked older copy, re-test, if its contents changed.",
		Steps: []helpStep{
			{0, "Press Compare tested models on the monitor."},
			{1, "Groups the tested models and shows their figures."},
			{0, "Read the groups. Save a PDF or CSV if you wish."},
			{0, "Press Re-test this group to add new results."},
			{1, "Shows which models will be tested. Nothing runs yet."},
			{0, "Press Yes, re-test."},
			{1, "Tests the models one after another, as in a performance test."},
			{2, "Loads each model, answers, and unloads it."},
			{1, "Saves a new result for each model. Old results stay."},
			{0, "Press Show the comparison to see the new figures."},
		},
	},
	{
		ID:    "unload-model",
		Title: "Unload a model from memory",
		Intro: "Unloading frees the memory of a loaded model. The monitor cannot see whether a model is working on a request right now, so the page warns you first. If you do nothing, Ollama unloads the model by itself after its time runs out.",
		Steps: []helpStep{
			{0, "Press Unload on a loaded model's row."},
			{1, "Warns that it cannot see whether the model is in use."},
			{0, "Press Yes, unload it now, only if nothing uses the model."},
			{1, "Asks Ollama to unload the model now."},
			{2, "Unloads the model."},
			{1, "Checks that it left the loaded list and tells you."},
		},
	},
	{
		ID:    "delete-restore",
		Title: "Delete a model, and restore it later",
		Intro: "Delete removes a model from this computer and frees its disk space; the tuning you made is lost. Restore downloads the latest version of the same name again. A model you made yourself, from a Modelfile or an import, cannot be downloaded again. A loaded model asks for a hold, or for its name typed to force the delete.",
		Steps: []helpStep{
			{0, "Press Delete on the model's row."},
			{1, "Explains what you lose and how much space it frees."},
			{0, "Press Yes, delete it."},
			{1, "Saves a snapshot of the model's inference parameters."},
			{1, "Asks Ollama to delete the model."},
			{2, "Removes the model and frees the disk space."},
			{1, "Remembers name, size and time; greys the row out."},
			{0, "Press Restore when you want the model back."},
			{1, "Shows the pull command for each way Ollama runs."},
			{0, "Run the command where Ollama runs."},
			{3, "Sends the latest version of that name."},
			{2, "Stores it; the greyed row disappears."},
		},
	},
	{
		ID:    "settings",
		Title: "Settings",
		Intro: "Settings holds the Ollama address, the check interval, the timeout, the chart history and whether the check history is saved to a file. Values marked restart are used the next time the monitor starts; the others apply at once. The desktop icon is created, updated or removed on the same page. The monitor page updates itself every 10 seconds; its Pause button stops that, the choice is remembered in this browser for a year, and Resume starts it again. The page also pauses by itself while the key to the symbols or the numbers of the charts are open.",
		Steps: []helpStep{
			{0, "Press Settings in the monitor's top bar."},
			{1, "Shows each setting: in use now, new value and default."},
			{0, "Change what you need and press Save settings."},
			{1, "Checks every value. A wrong one is refused with a reason."},
			{1, "Saves the values in the settings folder."},
			{1, "Applies at once what is not marked restart."},
			{0, "Stop and start the program for settings marked restart."},
		},
	},
	{
		ID:    helpOtherComputerID,
		Title: "Use it from another computer",
		Intro: "LLMsControlDock opens only on the computer it runs on, because its page has no password. To use it from another computer, send the page through a secure SSH link. Your SSH login is then the password.",
		Guide: []helpGuidePart{
			{
				Heading: "What you need",
				Text:    "An SSH login to the computer that runs LLMsControlDock, and the program running there.",
			},
			{
				Heading: "Step 1: open the link",
				Text:    "On the other computer, open a terminal and run the command below. Replace <port> with the number after the colon in the address you use on the first computer, and <user> with your login name there. Leave this window open.",
				Command: "ssh -L <port>:127.0.0.1:<port> <user>@<the-computer-that-runs-it>",
			},
			{
				Heading: "Step 2: open the page",
				Text:    "On the other computer, open http://127.0.0.1:<port> in your browser. That is the program's page, sent through the secure link.",
			},
			{
				Heading: "Step 3: close it",
				Text:    "Close the page, then press Ctrl+C in the terminal window to close the link.",
			},
			{
				Heading: "Good to know",
				Text:    "The program refuses other network addresses on purpose. Anyone who can log in with SSH can use every button of the page, so give SSH access only to people you trust.",
			},
		},
	},
	{
		ID:    "stop-program",
		Title: "Stop the program",
		Intro: "Stopping closes LLMsControlDock. Ollama and its models are not touched: whatever is loaded stays loaded.",
		Steps: []helpStep{
			{0, "Press Stop in the monitor's top bar."},
			{1, "Asks first, and says what is running right now."},
			{0, "Press Yes, stop the monitor."},
			{1, "Closes the program."},
			{2, "Stays as it was. Loaded models stay loaded."},
			{0, "Start the program again when you need it."},
		},
	},
	{
		ID:    "uninstall",
		Title: "Uninstall",
		Intro: "Uninstalling deletes what this tool collected on this computer: its settings, the performance results and saved comparisons, the list of deleted models, the check history and the desktop icon, and the program copy that -install placed. Ollama, its models and a program file you started from anywhere else are not touched; you delete that file yourself.",
		Steps: []helpStep{
			{0, "Open System check and press Uninstall this tool."},
			{1, "Lists what would be removed, and where."},
			{0, "If data was saved, type uninstall and press OK."},
			{1, "Deletes those items and stops the program."},
			{2, "Not touched. Its models stay."},
			{0, "Delete any other program file yourself."},
		},
	},
} // end of helpTopics

// The measures of a diagram, in the units of its drawing area.
const (
	// helpLaneW is the width of one lane.
	helpLaneW = 190
	// helpHeaderH is the height of the lane names at the top.
	helpHeaderH = 36
	// helpBoxW is the width of a step box.
	helpBoxW = 170
	// helpBoxH is the height of a step box (three lines of text).
	helpBoxH = 64
	// helpGap is the space between two boxes, where the arrow runs.
	helpGap = 30
	// helpWrap is the longest line of text inside a box, in characters.
	helpWrap = 23
	// helpMaxLines is the most lines a box can hold.
	helpMaxLines = 3
) // end of the measures

// helpLine is one line of text inside a box.
type helpLine struct {
	// X and Y are the place of the line.
	X, Y int
	// Text is the words.
	Text string
} // end of helpLine

// helpBox is one step as drawn.
type helpBox struct {
	// X, Y, W and H are the place and size of the box.
	X, Y, W, H int
	// Lines are the lines of text.
	Lines []helpLine
	// Arrow is the path of the arrow that leaves this box towards the next one; empty for the last.
	Arrow string
} // end of helpBox

// helpLaneView is one lane as drawn.
type helpLaneView struct {
	// Name is the lane's name.
	Name string
	// X is the left edge and W the width.
	X, W int
	// NameX and NameY are where the name is written.
	NameX, NameY int
	// Odd is true for every second lane, which gets a tinted background.
	Odd bool
} // end of helpLaneView

// helpListItem is one step as the numbered list under the diagram shows it.
type helpListItem struct {
	// Lane is the lane's name.
	Lane string
	// Text is the step's sentence.
	Text string
} // end of helpListItem

// helpTopicView is one topic ready for the page.
type helpTopicView struct {
	// ID, Title and Intro come from the topic.
	ID, Title, Intro string
	// Width and Height are the size of the drawing area.
	Width, Height int
	// Lanes are the lanes.
	Lanes []helpLaneView
	// Boxes are the steps.
	Boxes []helpBox
	// List is the same steps as text, for people who cannot see the picture.
	List []helpListItem
	// Description is a sentence for screen readers that says what the picture is.
	Description string
	// Guide holds the parts of a reading guide; empty for a diagram topic.
	Guide []helpGuidePart
	// Open is true when the page was asked to show this topic open (from a link on another page).
	Open bool
} // end of helpTopicView

// wrapText cuts a sentence into lines of at most width characters, breaking only between words; a word longer than the width stays whole.
func wrapText(s string, width int) []string {
	// The lines.
	var lines []string
	// The line being built.
	cur := ""
	// Each word.
	for _, w := range strings.Fields(s) {
		// The first word of a line.
		if cur == "" {
			// Start it.
			cur = w
			// Next word.
			continue
		} // end of the start check
		// It still fits on the line.
		if len(cur)+1+len(w) <= width {
			// Add it.
			cur += " " + w
		} else {
			// Close the line and start the next.
			lines = append(lines, cur)
			// The word starts the next line.
			cur = w
		} // end of the fit check
	} // end of the word loop
	// The last line.
	if cur != "" {
		// Keep it.
		lines = append(lines, cur)
	} // end of the last-line check
	// The lines.
	return lines
} // end of wrapText

// buildHelpTopic works out where every lane, box, line of text and arrow goes, in English.
func buildHelpTopic(t helpTopic) helpTopicView {
	// The English lanes and words.
	return buildHelpTopicIn(t, helpLanes, defaultLang)
} // end of buildHelpTopic

// helpBoxHeight is the height of a box that holds this many lines: the standard box for up to three lines, a taller one for more (translated sentences can be longer).
func helpBoxHeight(lines int) int {
	// Up to the usual number of lines the standard box is enough.
	if lines <= helpMaxLines {
		// The standard height.
		return helpBoxH
	} // end of the standard case
	// Every extra line needs its own height.
	return helpBoxH + (lines-helpMaxLines)*16
} // end of helpBoxHeight

// buildHelpTopicIn works out where every lane, box, line of text and arrow goes, with the lane names and the sentence for screen readers in the given language; the topic's own texts must already be in that language.
func buildHelpTopicIn(t helpTopic, lanes []string, lang string) helpTopicView {
	// The basic facts.
	v := helpTopicView{ID: t.ID, Title: t.Title, Intro: t.Intro, Width: helpLaneW * len(lanes), Guide: fillGuide(t.Guide)}
	// A guide has no diagram, so nothing more is worked out.
	if len(t.Guide) > 0 {
		// The finished view.
		return v
	} // end of the guide check
	// The margin above the first box: the header and a gap.
	top := helpHeaderH + 14
	// The words of every box first, because the height of a box depends on how many lines its words need.
	wrapped := make([][]string, len(t.Steps))
	// Go through the steps.
	for i, s := range t.Steps {
		// The words, with the step number in front.
		wrapped[i] = wrapText(fmt.Sprintf("%d. %s", i+1, s.Text), helpWrap)
	} // end of the wrap loop
	// Where each box starts, and the total height.
	tops := make([]int, len(t.Steps))
	// The running position.
	y := top
	// Go through the steps again.
	for i := range t.Steps {
		// This box starts here.
		tops[i] = y
		// The next one starts after this box and a gap.
		y += helpBoxHeight(len(wrapped[i])) + helpGap
	} // end of the position loop
	// The total height.
	v.Height = y
	// The lanes.
	for i, name := range lanes {
		// One lane.
		v.Lanes = append(v.Lanes, helpLaneView{Name: name, X: i * helpLaneW, W: helpLaneW, NameX: i*helpLaneW + helpLaneW/2, NameY: 23, Odd: i%2 == 1})
	} // end of the lane loop
	// The steps.
	for i, s := range t.Steps {
		// The box: centred in its lane.
		b := helpBox{X: s.Lane*helpLaneW + (helpLaneW-helpBoxW)/2, Y: tops[i], W: helpBoxW, H: helpBoxHeight(len(wrapped[i]))}
		// The words.
		for j, line := range wrapped[i] {
			// One line, centred in the box.
			b.Lines = append(b.Lines, helpLine{X: b.X + b.W/2, Y: b.Y + 21 + j*16, Text: line})
		} // end of the line loop
		// The arrow to the next step.
		if i+1 < len(t.Steps) {
			// Where it starts: the middle of the bottom edge.
			x1, y1 := b.X+b.W/2, b.Y+b.H
			// Where it ends: the middle of the next box's top edge.
			x2, y2 := t.Steps[i+1].Lane*helpLaneW+helpLaneW/2, tops[i+1]
			// The same lane: straight down.
			if x1 == x2 {
				// A vertical line.
				b.Arrow = fmt.Sprintf("M%d %d V%d", x1, y1, y2)
			} else {
				// Down, across, down.
				b.Arrow = fmt.Sprintf("M%d %d V%d H%d V%d", x1, y1, y1+helpGap/2, x2, y2)
			} // end of the lane check
		} // end of the arrow check
		// Keep the box.
		v.Boxes = append(v.Boxes, b)
		// And the list item.
		v.List = append(v.List, helpListItem{Lane: lanes[s.Lane], Text: s.Text})
	} // end of the step loop
	// The sentence for screen readers.
	if lang == defaultLang {
		// English, as it always was.
		v.Description = fmt.Sprintf("Swimlane diagram with %d lanes (%s) and %d numbered steps from top to bottom; the same steps are listed below it.", len(lanes), strings.Join(lanes, ", "), len(t.Steps))
	} else {
		// The catalogue form.
		v.Description = trf(lang, "help.desc", len(lanes), strings.Join(lanes, ", "), len(t.Steps))
	} // end of the language check
	// The finished view.
	return v
} // end of buildHelpTopicIn

// helpPage is what the Help template needs.
type helpPage struct {
	// Theme is the saved colour theme, or empty to follow the system.
	Theme string
	// Lang is the chosen language code (en, de or fr).
	Lang string
	// Token is the page token of this monitor; the language switch needs it.
	Token string
	// Size is the saved text size, or empty for the browser's own size.
	Size string
	// Topics are the topics to show.
	Topics []helpTopicView
} // end of helpPage

// helpHandler builds the handler of the read-only Help page; it changes nothing and needs no token.
func helpHandler(token string) http.HandlerFunc {
	// Read the template once; Must stops the program at start-up if it is broken, which a test would catch first.
	page := template.Must(template.New("help").Funcs(i18nFuncs).Parse(helpTemplateText + langbarTemplateText))
	// The topics are fixed, so their drawings are worked out once for each language.
	views := map[string][]helpTopicView{}
	// Each language.
	for _, l := range supportedLangs {
		// Its drawings.
		views[l.Code] = buildHelpViews(l.Code)
	} // end of the language loop
	// The handler itself.
	return func(w http.ResponseWriter, r *http.Request) {
		// The topic asked to be shown open, for example by the link on the Performance page; only a known name is used, nothing is echoed.
		want := r.URL.Query().Get("topic")
		// The language of this request.
		lang := langFromRequest(r)
		// The drawings of that language.
		topics := views[lang]
		// A copy of the topics for this request, so the shared list is never changed.
		shown := make([]helpTopicView, len(topics))
		// Copy them.
		copy(shown, topics)
		// Mark the wanted one open.
		for i := range shown {
			// Only an exact match.
			shown[i].Open = shown[i].ID == want
		} // end of the open loop
		// What the template shows.
		data := helpPage{Theme: themeFromRequest(r), Lang: lang, Token: token, Size: sizeFromRequest(r), Topics: shown}
		// Draw the page in the one shared place.
		renderPage(w, page, "help page", data, pageOptions{Policy: contentSecurityPolicyWithScript})
	} // end of the handler
} // end of helpHandler
