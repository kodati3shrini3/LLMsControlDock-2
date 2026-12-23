// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// context limits how long the reads may take.
	"context"
	// embed stores the page template inside the program.
	_ "embed"
	// fmt builds the number texts.
	"fmt"
	// html/template fills the page and escapes every value.
	"html/template"
	// net/http is the web server.
	"net/http"
	// os reads the home folder and one environment variable.
	"os"
	// regexp matches the keywords that assign a model to a field of use.
	"regexp"
	// sort orders the results.
	"sort"
	// strconv turns typed text into numbers.
	"strconv"
	// strings trims and joins text.
	"strings"
	// sync runs the tag reads side by side.
	"sync"
	// time gives the reading time its zone.
	"time"
) // end of imports

// findLLMTemplateText is the Find LLM page, stored inside the executable at build time.
//
//go:embed web/findllm.html
var findLLMTemplateText string

// maxFindResults is how many models get their tags page read and are shown; the most popular come first.
const maxFindResults = 10

// maxFindVersions is how many versions are listed under one model; the rest are counted.
const maxFindVersions = 6

// maxFindCloud is how many cloud-only models are shown in the cloud section; the rest are counted.
const maxFindCloud = 10

// maxNameResults is how many models a search by name shows; more than a tick search, because the person asked for one family.
const maxNameResults = 30

// maxNameRunes is the longest text the name box accepts, so an oversized entry is refused.
const maxNameRunes = 100

// maxNameTerms is how many comma-separated names one search accepts.
const maxNameTerms = 5

// The texts of the state icons' tooltips. Each is one short line, at most 130 characters, with no markup characters.
const (
	// tipCloud is for a cloud model.
	tipCloud = "Cloud model: runs on Ollama's servers, not on this computer, and may need an Ollama account. Nothing is downloaded here."
	// tipModelFits is for a model with at least one version that fits.
	tipModelFits = "At least one version of this model can be installed here with your choices."
	// tipModelNoFit is for a model with no version that fits.
	tipModelNoFit = "No version of this model can be installed here with your choices; the reasons are written under each version."
	// tipVersionFits is for a version that fits.
	tipVersionFits = "This version can be installed here: it fits your free disk space, memory and choices."
	// tipModelOld is for a model that fits the disk and memory but needs a newer Ollama than the running one.
	tipModelOld = "This model fits your disk and memory, but it needs a newer Ollama than yours. Update Ollama first (see the warning under the name); until then downloading it fails."
	// tipVersionOld is the same for one version.
	tipVersionOld = "This version fits your disk, memory and choices, but it needs a newer Ollama than yours. Update Ollama first."
	// tipVersionNoFit is for a version that does not fit.
	tipVersionNoFit = "This version cannot be installed here with your choices; the reason is written under it."
)

// iconView is a state icon with its tooltip: Kind is fits, nofit, warn or cloud (empty means no icon), Label is the hidden name for screen readers, ID names the tooltip, Text is the tooltip.
type iconView struct {
	// Kind picks the drawing and the colour.
	Kind string
	// Label is read by screen readers.
	Label string
	// ID links the icon to its tooltip.
	ID string
	// Text is the tooltip.
	Text string
} // end of iconView

// modelIcon makes the icon of a model from its state: fits, nofit, cloud, or empty for none.
func modelIcon(state, id string) iconView {
	// By state.
	switch state {
	// At least one version fits.
	case "fits":
		// The check mark.
		return iconView{Kind: "fits", Label: "Can be installed", ID: id, Text: tipModelFits}
	// No version fits.
	case "nofit":
		// The cross.
		return iconView{Kind: "nofit", Label: "Cannot be installed", ID: id, Text: tipModelNoFit}
	// A cloud model.
	case "cloud":
		// The cloud.
		return iconView{Kind: "cloud", Label: "Cloud model", ID: id, Text: tipCloud}
	} // end of the state switch
	// Unknown: no icon, never a guess.
	return iconView{}
} // end of modelIcon

// versionIcon makes the icon of one version: the check mark when it fits, the cross when it does not.
func versionIcon(fits bool, id string) iconView {
	// Fits.
	if fits {
		// The check mark.
		return iconView{Kind: "fits", Label: "Can be installed", ID: id, Text: tipVersionFits}
	} // end of the fit check
	// Does not fit.
	return iconView{Kind: "nofit", Label: "Cannot be installed", ID: id, Text: tipVersionNoFit}
} // end of versionIcon

// findParallel is how many tags pages are read at the same time.
const findParallel = 5

// paramClasses are the plain-language size classes, with the biggest number of billions each one holds (the last has no limit).
var paramClasses = []struct {
	// Key is the form field name.
	Key string
	// Label is the plain word shown.
	Label string
	// Range says what it means in numbers.
	Range string
	// Max is the largest number of billions in the class; 0 means no limit.
	Max float64
}{
	// Up to one billion.
	{"tiny", "Tiny", "up to 1 billion", 1},
	// Over one up to four.
	{"small", "Small", "over 1 up to 4 billion", 4},
	// Over four up to fourteen.
	{"medium", "Medium", "over 4 up to 14 billion", 14},
	// Over fourteen up to forty.
	{"large", "Large", "over 14 up to 40 billion", 40},
	// Over forty.
	{"huge", "Very large", "over 40 billion", 0},
} // end of paramClasses

// contextClasses are the plain-language classes for how much a model can remember of a conversation, with the biggest length in thousands each one holds (the last has no limit).
var contextClasses = []struct {
	// Key is the form field name.
	Key string
	// Label is the plain word shown.
	Label string
	// Range says what it means in numbers.
	Range string
	// Max is the largest length in thousands in the class; 0 means no limit.
	Max float64
}{
	// Under eight thousand.
	{"short", "Short", "under 8K", 7.999},
	// Eight up to thirty-two thousand.
	{"medium", "Medium", "8K to 32K", 32},
	// Over thirty-two up to one hundred twenty-eight.
	{"long", "Long", "over 32K to 128K", 128},
	// Over one hundred twenty-eight.
	{"verylong", "Very long", "over 128K", 0},
} // end of contextClasses

// paramsBillions turns a size label such as 0.6b, 350m or e4b into billions; ok is false for a label it cannot read.
func paramsBillions(label string) (float64, bool) {
	// The label in lower case.
	l := strings.ToLower(label)
	// A mixture such as 8x7b is 8 parts of 7 billion: all parts must be loaded, so the sizes are multiplied.
	mult := 1.0
	// The mixture sign must have a number in front of it.
	if i := strings.Index(l, "x"); i > 0 {
		// The number of parts.
		f, err := strconv.ParseFloat(l[:i], 64)
		// Not a number: unreadable.
		if err != nil {
			// Unknown.
			return 0, false
		} // end of the parts check
		// Keep the number of parts and read the rest as a normal size.
		mult = f
		// The size of one part.
		l = l[i+1:]
	} // end of the mixture check
	// An effective-size label such as e4b counts as its number.
	l = strings.TrimPrefix(l, "e")
	// The last letter is the unit.
	if len(l) < 2 {
		// Too short to read.
		return 0, false
	} // end of the length check
	// The number part.
	n, err := strconv.ParseFloat(l[:len(l)-1], 64)
	// Not a number.
	if err != nil {
		// Unknown.
		return 0, false
	} // end of the number check
	// Choose by unit.
	switch l[len(l)-1] {
	// Billions.
	case 'b':
		// As it is, times the number of parts.
		return n * mult, true
	// Millions.
	case 'm':
		// A thousandth of a billion, times the number of parts.
		return n / 1000 * mult, true
	} // end of the unit switch
	// Unknown unit.
	return 0, false
} // end of paramsBillions

// paramClassOf returns the key of the size class of a number of billions.
func paramClassOf(b float64) string {
	// The first class that is large enough.
	for _, c := range paramClasses {
		// A class without a limit takes everything left.
		if c.Max == 0 || b <= c.Max {
			// Found it.
			return c.Key
		} // end of the limit check
	} // end of the class loop
	// Not reached: the last class has no limit.
	return "huge"
} // end of paramClassOf

// contextThousands turns a context text such as 128K, 40K or 1M into thousands of tokens; ok is false for text it cannot read.
func contextThousands(text string) (float64, bool) {
	// Nothing shown on the page.
	if text == "" {
		// Unknown.
		return 0, false
	} // end of the empty check
	// The unit is the last letter, the number is the rest.
	unit := text[len(text)-1]
	// The number part.
	n, err := strconv.ParseFloat(text[:len(text)-1], 64)
	// Not a number.
	if err != nil {
		// Unknown.
		return 0, false
	} // end of the number check
	// Choose by unit.
	switch unit {
	// Thousands.
	case 'K', 'k':
		// As it is.
		return n, true
	// Millions count as a thousand thousands.
	case 'M', 'm':
		// Thousands of tokens.
		return n * 1000, true
	} // end of the unit switch
	// Unknown unit.
	return 0, false
} // end of contextThousands

// contextClassOf returns the key of the class of a number of thousands.
func contextClassOf(k float64) string {
	// The first class that is large enough.
	for _, c := range contextClasses {
		// A class without a limit takes everything left.
		if c.Max == 0 || k <= c.Max {
			// Found it.
			return c.Key
		} // end of the limit check
	} // end of the class loop
	// Not reached: the last class has no limit.
	return "verylong"
} // end of contextClassOf

// pullsNumber turns a download count such as 120.9M, 3.4K or 87 into a number, for sorting; unreadable text counts as 0.
func pullsNumber(text string) float64 {
	// Nothing.
	if text == "" {
		// Zero.
		return 0
	} // end of the empty check
	// The multiplier for the last letter.
	mult := 1.0
	// The number part starts as the whole text.
	num := text
	// Choose by unit.
	switch text[len(text)-1] {
	// Thousands.
	case 'K':
		// A thousand.
		mult, num = 1e3, text[:len(text)-1]
	// Millions.
	case 'M':
		// A million.
		mult, num = 1e6, text[:len(text)-1]
	// Billions.
	case 'B':
		// A billion.
		mult, num = 1e9, text[:len(text)-1]
	} // end of the unit switch
	// Read the number.
	f, err := strconv.ParseFloat(num, 64)
	// Unreadable.
	if err != nil {
		// Zero.
		return 0
	} // end of the number check
	// The value.
	return f * mult
} // end of pullsNumber

// findSelection is what the person chose on the page.
type findSelection struct {
	// Chat is true when "Chat and writing" is ticked: the model is not a search-and-similarity model and not a decision model.
	Chat bool
	// Abilities are the ticked abilities (tools, vision, audio, thinking, embedding, decision).
	Abilities map[string]bool
	// Sort is how the models are ordered: "updated" (the default, also when empty or unknown: the most recently updated first), "downloads" (most downloaded first) or "name" (A to Z); sortOrder turns any text into one of these three.
	Sort string
	// Domains are the ticked fields of use (keys of findDomains); empty means no filter.
	Domains map[string]bool
	// DomainAny is true when the person chose "Match ANY ticked" for the fields of use; false (the default) is "Match ALL ticked".
	DomainAny bool
	// Any is true when the person chose "Match ANY ticked": a model needs at least one ticked ability; false (the default) is "Match ALL ticked": it needs every one.
	Any bool
	// Sizes are the ticked size classes (empty means any size).
	Sizes map[string]bool
	// Contexts are the ticked memory classes (empty means any).
	Contexts map[string]bool
	// DiskGB is the free disk space in gigabytes; negative means not known.
	DiskGB float64
	// MemGB is the memory in gigabytes; negative means not known.
	MemGB float64
	// Name is the text typed in the "Search by name" box, kept so the box shows it again.
	Name string
	// Terms are the lower-case names taken from that text; when there is at least one, the tick boxes do not apply.
	Terms []string
} // end of findSelection

// abilityKeys are the ability tick boxes, in the order shown; each is also the label the library list page uses.
var abilityKeys = []string{"tools", "vision", "audio", "thinking", "embedding", "decision"}

// parseGB reads a typed number of gigabytes; empty text means "not known" (-1); a bad or absurd number is an error.
func parseGB(text string) (float64, error) {
	// Trim spaces and allow a decimal comma.
	t := strings.ReplaceAll(strings.TrimSpace(text), ",", ".")
	// Empty: not known.
	if t == "" {
		// Not known.
		return -1, nil
	} // end of the empty check
	// Read it.
	f, err := strconv.ParseFloat(t, 64)
	// Not a number, or outside a sensible range.
	if err != nil || f < 0 || f > 100000 {
		// Refuse.
		return 0, fmt.Errorf("%q is not a number between 0 and 100000", strings.TrimSpace(text))
	} // end of the number check
	// A good number.
	return f, nil
} // end of parseGB

// parseFindForm reads the form fields into a selection; problems lists what was typed wrongly.
func parseFindForm(get func(string) string) (findSelection, []string) {
	// Start empty.
	sel := findSelection{Abilities: map[string]bool{}, Domains: map[string]bool{}, Sizes: map[string]bool{}, Contexts: map[string]bool{}}
	// The problems found.
	var problems []string
	// Chat and writing.
	sel.Chat = get("ab_chat") == "on"
	// Match ANY only when that exact choice was sent; anything else, or nothing, is the default Match ALL.
	sel.Any = get("ab_mode") == "any"
	// The order of the results: Name A to Z or Most downloaded only when that exact choice was sent; anything else, or nothing, is the default, most recently updated first.
	sel.Sort = sortOrder(get("sort"))
	// The same for the fields of use.
	sel.DomainAny = get("dom_mode") == "any"
	// Each known field of use that is ticked.
	for _, d := range findDomains {
		// Ticked.
		if get("dom_"+d.Key) == "on" {
			// Remember it.
			sel.Domains[d.Key] = true
		} // end of the tick check
	} // end of the fields
	// Each ability.
	for _, k := range abilityKeys {
		// Ticked.
		if get("ab_"+k) == "on" {
			// Keep it.
			sel.Abilities[k] = true
		} // end of the tick check
	} // end of the ability loop
	// Each size class.
	for _, c := range paramClasses {
		// Ticked.
		if get("sz_"+c.Key) == "on" {
			// Keep it.
			sel.Sizes[c.Key] = true
		} // end of the tick check
	} // end of the size loop
	// Each memory class.
	for _, c := range contextClasses {
		// Ticked.
		if get("cx_"+c.Key) == "on" {
			// Keep it.
			sel.Contexts[c.Key] = true
		} // end of the tick check
	} // end of the context loop
	// The disk figure.
	d, err := parseGB(get("disk_gb"))
	// A bad figure.
	if err != nil {
		// Say which.
		problems = append(problems, "Free disk space: "+err.Error())
	} // end of the disk check
	// Keep it.
	sel.DiskGB = d
	// The memory figure.
	m, err := parseGB(get("mem_gb"))
	// A bad figure.
	if err != nil {
		// Say which.
		problems = append(problems, "Memory: "+err.Error())
	} // end of the memory check
	// Keep it.
	sel.MemGB = m
	// A search by name: read the box and, when it names something, clear every tick.
	sel, problems = applyNameSearch(sel, get("name_q"), problems)
	// The result.
	return sel, problems
} // end of parseFindForm

// applyNameSearch reads the "Search by name" box; with at least one name it returns a selection with all ticks cleared, newest first, that keeps only the machine figures.
func applyNameSearch(sel findSelection, typed string, problems []string) (findSelection, []string) {
	// Drop the spaces around the text.
	text := strings.TrimSpace(typed)
	// An empty box: the ticks apply as before.
	if text == "" {
		// Unchanged.
		return sel, problems
	} // end of the empty check
	// Refuse an oversized entry.
	if len([]rune(text)) > maxNameRunes {
		// Say what to correct; the text is not kept.
		return sel, append(problems, "Search by name: type at most 100 characters.")
	} // end of the length check
	// The names found.
	var terms []string
	// Each comma-separated part.
	for _, part := range strings.Split(text, ",") {
		// Compare without spaces and capitals.
		if t := strings.ToLower(strings.TrimSpace(part)); t != "" {
			// Keep it.
			terms = append(terms, t)
		} // end of the part check
	} // end of the parts
	// Only commas were typed: nothing to search by.
	if len(terms) == 0 {
		// Unchanged.
		return sel, problems
	} // end of the nothing check
	// Too many names.
	if len(terms) > maxNameTerms {
		// Say what to correct.
		problems = append(problems, "Search by name: type at most 5 names, separated by commas.")
	} // end of the count check
	// A fresh selection: no ticks, newest first, the machine figures kept to mark what does not fit.
	return findSelection{Abilities: map[string]bool{}, Domains: map[string]bool{}, Sizes: map[string]bool{}, Contexts: map[string]bool{}, Sort: sortOrder(""), DiskGB: sel.DiskGB, MemGB: sel.MemGB, Name: text, Terms: terms}, problems
} // end of applyNameSearch

// nameHits returns the typed names that are part of the model's name.
func nameHits(name string, terms []string) []string {
	// Compare without capitals.
	low := strings.ToLower(name)
	// The names that match.
	var hits []string
	// Each typed name.
	for _, t := range terms {
		// Part of the model name.
		if strings.Contains(low, t) {
			// A match.
			hits = append(hits, t)
		} // end of the match check
	} // end of the names
	// Done.
	return hits
} // end of nameHits

// nameMatch says whether a model passes the name search; with no names every model passes.
func nameMatch(sel findSelection, m siteModel) bool {
	// No name search, or at least one typed name is part of the model name.
	return len(sel.Terms) == 0 || len(nameHits(m.Name, sel.Terms)) > 0
} // end of nameMatch

// domainDef describes one field of use: how a model is assigned to it, from its name and from the first words of its description.
type domainDef struct {
	// Key is the short code in the form field name (dom_<key>).
	Key string
	// Label is the wording on the page.
	Label string
	// Tip is the very short help line; one line, no markup characters.
	Tip string
	// Name matches the library name of the model.
	Name *regexp.Regexp
	// Lead matches the first words of the description (the part that says what the model is for).
	Lead *regexp.Regexp
} // end of domainDef

// domainLeadRunes is how many characters of the description count: the opening, which says what the model is for, not the long list of side abilities after it.
const domainLeadRunes = 100

// findDomains are the fields of use of the first version. Pharma, legal and finance are left out until the official list has models for them.
var findDomains = []domainDef{
	// Healthcare and medicine.
	{"health", "Healthcare and medicine", "Medical models. Not validated for clinical use.",
		regexp.MustCompile(`(?i)\bmed(llama|gemma|iton)`),
		regexp.MustCompile(`(?i)\bmedical\b|\bmedicine\b|\bhealth(care)?\b|\bclinical\b|\bbiomedical\b|\bpatients?\b|\bdoctors?\b|\bdiagnos\w*`)},
	// Code and software.
	{"code", "Code and software", "Models made for writing and fixing code.",
		regexp.MustCompile(`(?i)code|devstral`),
		regexp.MustCompile(`(?i)\bcode (generation|completion|llm|language model|model|models)\b|\bcoding (model|models|agents|tasks)\b|\bcoding-focused\b|\bcode-specific\b|\bcode intelligence\b`)},
	// SQL and data.
	{"sql", "SQL and data", "Models that turn questions into SQL queries.",
		regexp.MustCompile(`(?i)sql`),
		regexp.MustCompile(`(?i)\bsql\b|\btext-to-sql\b`)},
	// Maths and science.
	{"math", "Maths and science", "Models made for maths problems and science.",
		regexp.MustCompile(`(?i)math`),
		regexp.MustCompile(`(?i)\bmath (language )?models?\b|\bmath problems\b|\bmath reasoning\b|\bscientific discovery\b|\btheorem`)},
	// Documents and OCR.
	{"docs", "Documents and OCR", "Models that read scans, pages and forms.",
		regexp.MustCompile(`(?i)ocr|docling|nuextract|reader-lm`),
		regexp.MustCompile(`(?i)\bocr\b|\binformation extraction\b|\bhtml (content )?to markdown\b|\bdocument understanding\b`)},
	// Translation and languages.
	{"lang", "Translation and languages", "Translation and models built for many languages.",
		regexp.MustCompile(`(?i)translate|^aya|sailor`),
		regexp.MustCompile(`(?i)\btranslat\w*|\bmultilingual\b|\bbilingual\b|\b\d+ languages\b|\b(chinese|korean|japanese|arabic|german) (dialogue|language)`)},
	// Safety and moderation.
	{"safety", "Safety and moderation", "Models that check prompts and answers for risk.",
		regexp.MustCompile(`(?i)guard|shield|safeguard`),
		regexp.MustCompile(`(?i)\bcontent safety\b|\bmoderat\w*|\bsafety (classification|reasoning)\b`)},
} // end of findDomains

// modelDomains returns the keys of the fields of use a model belongs to, judged from its name and the opening of its description. This is a guess from words, not a certification.
func modelDomains(m siteModel) map[string]bool {
	// The opening of the description, cut by characters so no letter is split.
	lead := []rune(m.Description)
	// Cut it.
	if len(lead) > domainLeadRunes {
		// Keep the opening.
		lead = lead[:domainLeadRunes]
	} // end of the cut
	// The result.
	out := map[string]bool{}
	// Each field of use.
	for _, d := range findDomains {
		// The name or the opening matches.
		if d.Name.MatchString(m.Name) || d.Lead.MatchString(string(lead)) {
			// The model belongs to it.
			out[d.Key] = true
		} // end of the match
	} // end of the fields
	// Done.
	return out
} // end of modelDomains

// domainMatch says whether a model satisfies the ticked fields of use: Match ALL (the default) needs every ticked field, Match ANY at least one; nothing ticked lets every model pass.
func domainMatch(sel findSelection, m siteModel) bool {
	// Nothing ticked: no filter.
	if len(sel.Domains) == 0 {
		// Every model passes.
		return true
	} // end of the empty check
	// The fields of this model.
	has := modelDomains(m)
	// How many ticked fields the model belongs to.
	hits := 0
	// Count them.
	for k := range sel.Domains {
		// A hit.
		if has[k] {
			// One more.
			hits++
		} // end of the hit
	} // end of the count
	// Match ANY: one is enough.
	if sel.DomainAny {
		// At least one.
		return hits > 0
	} // end of the any check
	// Match ALL: every ticked field.
	return hits == len(sel.Domains)
} // end of domainMatch

// sortOrder turns the text of the Sort by choice into one of the three known orders: "name" (A to Z), "downloads" (most downloaded first), and for anything else, also an empty or unknown text, the default "updated" (the most recently updated first).
func sortOrder(s string) string {
	// The two orders that must be asked for by their exact words.
	if s == "name" || s == "downloads" {
		// Keep it.
		return s
	} // end of the exact-words check
	// Everything else is the default.
	return "updated"
} // end of sortOrder

// updatedBefore says whether a model updated aWords ago comes before one updated bWords ago: the more recent first, a model without readable update words last, equal words by name so the list is stable.
func updatedBefore(aWords, aName, bWords, bName string) bool {
	// The ages in hours; -1 means not known.
	ha, hb := updatedHours(aWords), updatedHours(bWords)
	// Different ages decide.
	if ha != hb {
		// A model with no age goes after one with an age.
		if ha < 0 {
			// a is after b.
			return false
		} // end of the a check
		// A model with no age goes after one with an age.
		if hb < 0 {
			// a is before b.
			return true
		} // end of the b check
		// The smaller age is the more recent update.
		return ha < hb
	} // end of the age check
	// The same words: by name.
	return aName < bName
} // end of updatedBefore

// modelBefore says whether model a is listed before model b: by name for the choice Name A to Z, by download counts for Most downloaded (equal counts by name), otherwise, which is the default, by update words with the most recent first.
func modelBefore(sel findSelection, a, b siteModel) bool {
	// The chosen order, with an empty or unknown choice turned into the default.
	order := sortOrder(sel.Sort)
	// Most recently updated first (the default).
	if order == "updated" {
		// By the update words.
		return updatedBefore(a.Updated, a.Name, b.Updated, b.Name)
	} // end of the updated order
	// Name A to Z.
	if order == "name" {
		// By name.
		return a.Name < b.Name
	} // end of the name order
	// Most downloaded first: the download counts.
	pa, pb := pullsNumber(a.Pulls), pullsNumber(b.Pulls)
	// The higher count first.
	if pa != pb {
		// Decide by count.
		return pa > pb
	} // end of the count check
	// Then by name.
	return a.Name < b.Name
} // end of modelBefore

// abilitiesMatch says whether a model with the abilities in has satisfies the ticks of "What it should do": with Match ALL (the default) every ticked item must hold, with Match ANY at least one; with nothing ticked every model passes. "Chat and writing" holds for a model that is not a search-and-similarity model.
func abilitiesMatch(sel findSelection, has map[string]bool) bool {
	// How many items are ticked and how many of them the model satisfies.
	ticked, hits := 0, 0
	// Chat and writing: holds when the model is neither an embedding model nor a decision model (a decision model answers with a choice and probabilities, not with text).
	if sel.Chat {
		// One more ticked item.
		ticked++
		// Satisfied by a model that is not an embedding or a decision model.
		if !has["embedding"] && !has["decision"] {
			// One more hit.
			hits++
		} // end of the chat check
	} // end of the chat item
	// Each ticked ability.
	for a := range sel.Abilities {
		// One more ticked item.
		ticked++
		// The model has it.
		if has[a] {
			// One more hit.
			hits++
		} // end of the ability check
	} // end of the ability loop
	// Nothing ticked: no filter.
	if ticked == 0 {
		// Every model passes.
		return true
	} // end of the empty check
	// Match ANY: one hit is enough.
	if sel.Any {
		// At least one.
		return hits > 0
	} // end of the any check
	// Match ALL: every ticked item.
	return hits == ticked
} // end of abilitiesMatch

// findCandidates applies the choices that the list page can answer: cloud-only models are left out, abilities and size classes are checked; the count of models without a readable size is returned when a size class is chosen. A model that carries the cloud label but also lists sizes (for example gemma4 or gpt-oss) has versions that run on this computer, so it stays; its cloud versions are dropped later, when its versions are listed.
func findCandidates(models []siteModel, sel findSelection) (out []siteModel, noSize int, cloud int) {
	// Look at every model.
	for _, m := range models {
		// A search by name leaves out every other model.
		if !nameMatch(sel, m) {
			// Next.
			continue
		} // end of the name check
		// Cloud-only models run on Ollama's servers, not on this computer, and may need an account; a cloud label together with sizes means local versions exist too.
		if m.Cloud && len(m.Sizes) == 0 {
			// Count and skip.
			cloud++
			// Next.
			continue
		} // end of the cloud check
		// The model's abilities as a set.
		has := map[string]bool{}
		// Fill it.
		for _, a := range m.Abilities {
			// One ability.
			has[a] = true
		} // end of the fill
		// The ticks of "What it should do": all of them or any of them, as chosen.
		if !abilitiesMatch(sel, has) {
			// Next.
			continue
		} // end of the ability check
		// The ticked fields of use: all of them or any of them, as chosen.
		if !domainMatch(sel, m) {
			// Next.
			continue
		} // end of the field check
		// Size classes: at least one of the model's sizes must be in a ticked class.
		if len(sel.Sizes) > 0 {
			// Whether any size matches, and whether any size could be read.
			match, readable := false, false
			// Check each size label.
			for _, s := range m.Sizes {
				// Read it.
				if b, ok := paramsBillions(s); ok {
					// At least one size is readable.
					readable = true
					// In a ticked class.
					if sel.Sizes[paramClassOf(b)] {
						// A match.
						match = true
					} // end of the class check
				} // end of the read check
			} // end of the size loop
			// No readable size: count it, and leave the model out of a size search.
			if !readable {
				// Count it.
				noSize++
				// Next.
				continue
			} // end of the readable check
			// No matching size.
			if !match {
				// Next.
				continue
			} // end of the match check
		} // end of the size filter
		// It passed.
		out = append(out, m)
	} // end of the model loop
	// The chosen order: most recently updated first (the default), Most downloaded, or Name A to Z.
	sort.SliceStable(out, func(i, j int) bool {
		// Compare as chosen.
		return modelBefore(sel, out[i], out[j])
	}) // end of the sort
	// The result.
	return out, noSize, cloud
} // end of findCandidates

// findCloudModels returns the cloud-only models that match the ticked abilities, most downloaded first, for the cloud section; skipped is true when a size or memory class is ticked, because those classes describe this computer and do not apply to a model that runs on Ollama's servers (its size is not listed either).
func findCloudModels(models []siteModel, sel findSelection) (out []siteModel, skipped bool) {
	// A class describes what runs on this computer: leave the cloud models out of such a search.
	if len(sel.Sizes) > 0 || len(sel.Contexts) > 0 {
		// Say that they were left out.
		return nil, true
	} // end of the class check
	// Look at every model.
	for _, m := range models {
		// Only cloud-only models: the cloud label and no local size.
		if !m.Cloud || len(m.Sizes) > 0 {
			// Next.
			continue
		} // end of the cloud-only check
		// The model's abilities as a set.
		has := map[string]bool{}
		// Fill it.
		for _, a := range m.Abilities {
			// One ability.
			has[a] = true
		} // end of the fill
		// The ticks of "What it should do": all of them or any of them, as chosen.
		if nameMatch(sel, m) && abilitiesMatch(sel, has) && domainMatch(sel, m) {
			// Keep the match.
			out = append(out, m)
		} // end of the match check
	} // end of the model loop
	// The chosen order: most recently updated first (the default), Most downloaded, or Name A to Z.
	sort.SliceStable(out, func(i, j int) bool {
		// Compare as chosen.
		return modelBefore(sel, out[i], out[j])
	}) // end of the sort
	// The result.
	return out, false
} // end of findCloudModels

// cloudView makes the view of a cloud-only model: no versions are read for it, because nothing is downloaded.
func cloudView(m siteModel) resultView {
	// The basic facts, with the cloud state.
	return resultView{Name: m.Name, Description: m.Description, Abilities: strings.Join(m.Abilities, ", "), Pulls: m.Pulls, Updated: m.Updated, URL: ollamaSite + "/library/" + m.Name, State: "cloud"}
} // end of cloudView

// versionReason says why a version does not fit this computer; empty text means it fits.
func versionReason(t siteTag, sel findSelection) string {
	// The size in gigabytes (decimal), when the page showed one.
	gb := float64(t.SizeBytes) / 1e9
	// Disk space.
	if sel.DiskGB >= 0 && t.SizeBytes > 0 && gb > sel.DiskGB {
		// Too big for the disk.
		return fmt.Sprintf("needs %s of disk space; you have %s free", findGBText(gb), findGBText(sel.DiskGB))
	} // end of the disk check
	// Memory: a model larger than all the memory cannot be loaded completely.
	if sel.MemGB >= 0 && t.SizeBytes > 0 && gb > sel.MemGB {
		// Too big for the memory.
		return fmt.Sprintf("needs about %s of memory; you have %s", findGBText(gb), findGBText(sel.MemGB))
	} // end of the memory check
	// Memory-of-conversation classes.
	if len(sel.Contexts) > 0 {
		// Read the context length.
		k, ok := contextThousands(t.Context)
		// Unknown length: leave the version out of a context search.
		if !ok {
			// Say so.
			return "the page does not show its context length"
		} // end of the readable check
		// Not in a ticked class.
		if !sel.Contexts[contextClassOf(k)] {
			// Say so.
			return "its context length (" + t.Context + ") is not in the classes you ticked"
		} // end of the class check
	} // end of the context check
	// It fits.
	return ""
} // end of versionReason

// findGBText writes a number of gigabytes for a person.
func findGBText(gb float64) string {
	// One decimal, and the unit.
	return strconv.FormatFloat(gb, 'f', 1, 64) + " GB"
} // end of findGBText

// versionView is one version as the page shows it.
type versionView struct {
	// Tag is the full name to download.
	Tag string
	// Command is the command that downloads it.
	Command string
	// Size is the download size as the page writes it.
	Size string
	// Context is the context length as the page writes it.
	Context string
	// Input is what it accepts.
	Input string
	// Fits is true when it fits this computer and the ticked classes.
	Fits bool
	// Reason says why it does not fit.
	Reason string
	// Installed is true when this exact version is installed in Ollama now.
	Installed bool
	// Note is the line shown for an installed version: its saved answer speed with the date of the test, or that it was not tested yet (empty when not installed).
	Note string
	// Age is how long ago the version was updated, as ollama.com writes it (empty when not shown).
	Age string
	// ageHours and sizeBytes order the versions: newest first, then the smaller one first.
	ageHours, sizeBytes int64
	// NeedsUpdate is true when the version fits this computer but the model needs a newer Ollama than the running one.
	NeedsUpdate bool
	// Icon is the can-be-installed or cannot-be-installed symbol with its tooltip.
	Icon iconView
	// Type says dense or mixture of experts, for the versions that were checked.
	Type modelType
} // end of versionView

// resultView is one model as the page shows it.
type resultView struct {
	// Name is the library name.
	Name string
	// Description is the one-line description.
	Description string
	// Abilities and Sizes are the labels shown.
	Abilities, Sizes string
	// Pulls is the download count as written on the page.
	Pulls string
	// Updated is how long ago ollama.com says the model was updated, for example "1 month ago" (empty when not shown); the Updated order uses it.
	Updated string
	// URL is the official model page.
	URL string
	// Versions are the versions listed (the ones that fit first).
	Versions []versionView
	// More counts the versions not listed.
	More int
	// FitCount is how many versions fit.
	FitCount int
	// Unavailable says the tags page could not be read (empty when it was).
	Unavailable string
	// State is fits (at least one version fits), nofit (none does), cloud (runs on Ollama's servers) or empty (not known).
	State string
	// Icon is the symbol of the state with its tooltip.
	Icon iconView
	// Because lists the choices of the person that this model matched (empty when nothing was ticked).
	Because []string
	// SizeRows compare the plain size versions of the model by download size, smallest first (empty when there are fewer than two).
	SizeRows []versionView
	// NeedsOllama is the Ollama version the model page says the model needs (empty when the page says nothing).
	NeedsOllama string
	// OllamaState is old (the running Ollama is older), ok (new enough) or unknown (the running version could not be read); empty when NeedsOllama is empty.
	OllamaState string
	// OllamaNote is the sentence shown for it.
	OllamaNote string
	// Installed is true when any version of this model is installed in Ollama now.
	Installed bool
	// TypeBadges are the Dense and MoE labels next to the model name.
	TypeBadges []typeBadge
	// Types is dense or mixture of experts for each checked size.
	Types []sizeType
	// TypesSkipped counts the sizes that were not checked.
	TypesSkipped int
} // end of resultView

// isCloudTag says whether a version name is a cloud version: Ollama names them name:cloud or name:size-cloud.
func isCloudTag(tag string) bool {
	// The part after the colon.
	part := tag
	// Cut at the colon.
	if i := strings.LastIndex(tag, ":"); i >= 0 {
		// The tag part.
		part = tag[i+1:]
	} // end of the cut
	// Exactly cloud, or ending in -cloud.
	return part == "cloud" || strings.HasSuffix(part, "-cloud")
} // end of isCloudTag

// installedFirst puts the installed versions before the others and keeps the order inside each part, so an installed version is never hidden among "more versions".
func installedFirst(vs []versionView) []versionView {
	// The two parts.
	var have, other []versionView
	// Sort each version into its part.
	for _, v := range vs {
		// Installed ones go first.
		if v.Installed {
			// Keep it.
			have = append(have, v)
		} else {
			// The rest.
			other = append(other, v)
		} // end of the part check
	} // end of the loop
	// Installed first.
	return append(have, other...)
} // end of installedFirst

// sortVersions orders versions by update age (newest first) and then by download size (smaller first); a version without an age or size comes after those that have one. The sort is stable, so equal versions keep the page's order.
func sortVersions(vs []versionView) {
	// A stable sort.
	sort.SliceStable(vs, func(i, j int) bool {
		// The ages; unknown (-1) counts as the oldest.
		ai, aj := vs[i].ageHours, vs[j].ageHours
		// Unknown last.
		if ai < 0 {
			// Treated as very old.
			ai = 1 << 60
		} // end of the first check
		// Unknown last.
		if aj < 0 {
			// Treated as very old.
			aj = 1 << 60
		} // end of the second check
		// The newer one first.
		if ai != aj {
			// Decide by age.
			return ai < aj
		} // end of the age check
		// The sizes; unknown (0) counts as the largest.
		si, sj := vs[i].sizeBytes, vs[j].sizeBytes
		// Unknown last.
		if si == 0 {
			// Treated as very large.
			si = 1 << 60
		} // end of the first size check
		// Unknown last.
		if sj == 0 {
			// Treated as very large.
			sj = 1 << 60
		} // end of the second size check
		// The smaller one first.
		return si < sj
	}) // end of the sort
} // end of sortVersions

// installedName makes a model name comparable: Ollama writes a model without a tag as name:latest.
func installedName(name string) string {
	// No tag part: it is the latest one.
	if !strings.Contains(name, ":") {
		// Add the tag Ollama adds.
		return name + ":latest"
	} // end of the tag check
	// Already complete.
	return name
} // end of installedName

// speedNote writes the line for an installed version from the saved tests: the newest answer speed with the date, or that it was not tested yet. An embedding model has no answer speed; it says so when an embedding test is saved.
func speedNote(store *perfStore, name string) string {
	// No saved tests at all.
	if store == nil {
		// Never guess.
		return "Installed, not tested yet"
	} // end of the store check
	// The chat tests, newest first.
	for _, r := range store.forModel(name, "generate") {
		// The newest one that measured a speed.
		if r.AnswerSpeed > 0 {
			// The speed and the date, with the computer's own time zone.
			return "Installed \u00b7 " + strconv.FormatFloat(r.AnswerSpeed, 'f', 1, 64) + " tokens per second \u00b7 tested " + r.Time.Local().Format("2 Jan 2006 15:04 MST")
		} // end of the speed check
	} // end of the loop
	// An embedding model is tested differently and writes no answers.
	if emb := store.forModel(name, "embedding"); len(emb) > 0 {
		// Say what was tested.
		return "Installed \u00b7 embedding test saved " + emb[0].Time.Local().Format("2 Jan 2006 15:04 MST") + " (no answer speed for embedding models)"
	} // end of the embedding check
	// Nothing saved for this version.
	return "Installed, not tested yet"
} // end of speedNote

// installedMarker makes the function that says, for a version name, whether it is installed and what to show; a nil list (Ollama could not be read) gives nil, so nothing is marked.
func installedMarker(list []installedModel, store *perfStore, ok bool) func(string) (bool, string) {
	// Ollama could not be read: mark nothing rather than guess.
	if !ok {
		// No marker.
		return nil
	} // end of the read check
	// The installed names, in the complete form.
	have := map[string]string{}
	// Walk the list.
	for _, m := range list {
		// Keep the name as Ollama wrote it, for the saved tests.
		have[installedName(m.Name)] = m.Name
	} // end of the loop
	// The marker.
	return func(tag string) (bool, string) {
		// The installed model of that name, if any.
		name, found := have[installedName(tag)]
		// Not installed.
		if !found {
			// No mark.
			return false, ""
		} // end of the found check
		// Installed: the line from the saved tests.
		return true, speedNote(store, name)
	}
} // end of installedMarker

// classLabelOf returns the plain word of the size class with the given key.
func classLabelOf(key string) string {
	// Look it up.
	for _, c := range paramClasses {
		// The same key.
		if c.Key == key {
			// Its word.
			return c.Label
		} // end of the key check
	} // end of the loop
	// Not found: the key itself.
	return key
} // end of classLabelOf

// qualifyReasons lists, in plain words, the choices of the person that this model matched, so the results say why a model is listed.
func qualifyReasons(m siteModel, sel findSelection) []string {
	// The abilities of the model, by label.
	has := map[string]bool{}
	// Fill it.
	for _, a := range m.Abilities {
		// One ability.
		has[a] = true
	} // end of the ability loop
	// The reasons.
	var out []string
	// A search by name: say which typed names matched.
	if hits := nameHits(m.Name, sel.Terms); len(hits) > 0 {
		// One line with all of them.
		out = append(out, fmt.Sprintf("Name contains: %v", strings.Join(hits, ", ")))
	} // end of the name reason
	// Chat and writing: the model is neither an embedding nor a decision model.
	if sel.Chat && !has["embedding"] && !has["decision"] {
		// The reason.
		out = append(out, "Chat and writing")
	} // end of the chat check
	// The ticked abilities the model has, in the order of the page.
	for _, k := range abilityKeys {
		// Ticked and present.
		if sel.Abilities[k] && has[k] {
			// The plain word.
			out = append(out, findAbilityLabels[k])
		} // end of the ability check
	} // end of the ability loop
	// The ticked fields of use the model belongs to (a guess from its name and description).
	fields := modelDomains(m)
	// In the order of the page.
	for _, d := range findDomains {
		// Ticked and matched.
		if sel.Domains[d.Key] && fields[d.Key] {
			// The reason.
			out = append(out, "Field of use: "+d.Label)
		} // end of the field check
	} // end of the field loop
	// The sizes of the model that are in a ticked class.
	for _, s := range m.Sizes {
		// Readable and in a ticked class.
		if b, ok := paramsBillions(s); ok && sel.Sizes[paramClassOf(b)] {
			// For example: Size 8b (Medium).
			out = append(out, "Size "+s+" ("+classLabelOf(paramClassOf(b))+")")
		} // end of the size check
	} // end of the size loop
	// The memory-of-a-conversation classes apply to the versions, so the reason is general.
	if len(sel.Contexts) > 0 {
		// The reason.
		out = append(out, "Memory of a conversation: only versions in your ticked classes fit")
	} // end of the context check
	// The reasons.
	return out
} // end of qualifyReasons

// sizeRows compares the plain size versions of a model (tags such as 8b, 70b or 8x7b, and latest when it is a size of its own) by download size, smallest first; it returns nothing when there are fewer than two rows, because one row compares nothing.
func sizeRows(all []versionView) []versionView {
	// The rows.
	var rows []versionView
	// Look at every version.
	for _, v := range all {
		// The part after the colon.
		part := strings.ToLower(v.Tag)
		// Cut at the colon.
		if i := strings.LastIndex(part, ":"); i >= 0 {
			// The tag part.
			part = part[i+1:]
		} // end of the cut
		// Only plain size tags and latest.
		if part == "latest" || sizeLabel.MatchString(part) {
			// Keep it.
			rows = append(rows, v)
		} // end of the tag check
	} // end of the loop
	// Latest is dropped when another row has exactly the same download size (it is that row).
	var kept []versionView
	// Check each row.
	for _, v := range rows {
		// Is this latest, and does another row have its size?
		dup := false
		// Only latest can be dropped.
		if strings.HasSuffix(strings.ToLower(v.Tag), ":latest") && v.sizeBytes > 0 {
			// Look for another row of the same size.
			for _, o := range rows {
				// A different tag with the same size.
				if o.Tag != v.Tag && o.sizeBytes == v.sizeBytes {
					// It is a duplicate.
					dup = true
				} // end of the same-size check
			} // end of the other-row loop
		} // end of the latest check
		// Keep the others.
		if !dup {
			// Keep it.
			kept = append(kept, v)
		} // end of the keep check
	} // end of the loop
	// One row compares nothing.
	if len(kept) < 2 {
		// No table.
		return nil
	} // end of the count check
	// Smallest first; rows without a size come last; equal sizes keep the tag order.
	sort.SliceStable(kept, func(i, j int) bool {
		// A row without a size goes last.
		if (kept[i].sizeBytes == 0) != (kept[j].sizeBytes == 0) {
			// The one with a size first.
			return kept[i].sizeBytes != 0
		} // end of the unknown-size check
		// Smaller first.
		if kept[i].sizeBytes != kept[j].sizeBytes {
			// By size.
			return kept[i].sizeBytes < kept[j].sizeBytes
		} // end of the size check
		// Then by tag.
		return kept[i].Tag < kept[j].Tag
	}) // end of the sort
	// A long table keeps the six smallest and the six largest.
	if len(kept) > 12 {
		// Join the two ends.
		kept = append(append([]versionView{}, kept[:6]...), kept[len(kept)-6:]...)
	} // end of the cut
	// The rows.
	return kept
} // end of sizeRows

// applyOllamaNeed records on a result which Ollama version the model page says the model needs, and whether the running Ollama is new enough; run is the answer of the version check.
func applyOllamaNeed(r *resultView, need string, run checkResult) {
	// Keep the version.
	r.NeedsOllama = need
	// The version that is running, when it could be read.
	cur, curOK := parseOllamaVersion(run.Version)
	// The version needed (read before, so it is valid).
	req, _ := parseOllamaVersion(need)
	// Judge.
	switch {
	// The running version could not be read: say what is needed and that nothing can be compared.
	case !run.Online || !curOK:
		// Unknown.
		r.OllamaState = "unknown"
		// The sentence.
		r.OllamaNote = "Needs Ollama " + need + " or newer (the model page on ollama.com says so). This monitor could not read the version of your Ollama, so it cannot say whether yours is new enough."
	// Older than needed: pulling fails with "requires a newer version of Ollama".
	case compareVersions(cur, req) < 0:
		// Old.
		r.OllamaState = "old"
		// The sentence.
		r.OllamaNote = "Needs Ollama " + need + " or newer (the model page on ollama.com says so). Your Ollama is " + run.Version + ", so downloading it would fail with \"requires a newer version of Ollama\". Update Ollama first."
		// The versions that fit the computer cannot be installed until Ollama is updated.
		for i := range r.Versions {
			// Only a version that fits is affected.
			r.Versions[i].NeedsUpdate = r.Versions[i].Fits
		} // end of the version loop
		// The same in the size table.
		for i := range r.SizeRows {
			// Only a row that fits is affected.
			r.SizeRows[i].NeedsUpdate = r.SizeRows[i].Fits
		} // end of the row loop
	// New enough.
	default:
		// Fine.
		r.OllamaState = "ok"
		// The sentence.
		r.OllamaNote = "Needs Ollama " + need + " or newer (the model page says so); yours (" + run.Version + ") is new enough."
	} // end of the judgement
} // end of applyOllamaNeed

// buildResult turns a model and its versions into the view; tags is nil when the tags page could not be read, and why says what went wrong.
func buildResult(m siteModel, tags []siteTag, why string, sel findSelection, mark func(string) (bool, string)) resultView {
	// The basic facts.
	r := resultView{Name: m.Name, Description: m.Description, Abilities: strings.Join(m.Abilities, ", "), Sizes: strings.Join(m.Sizes, ", "), Pulls: m.Pulls, Updated: m.Updated, URL: ollamaSite + "/library/" + m.Name}
	// Which choices of the person this model matched.
	r.Because = qualifyReasons(m, sel)
	// The tags page could not be read: say so, never guess.
	if tags == nil {
		// The reason.
		r.Unavailable = "details are not available right now (" + why + ")"
		// Done.
		return r
	} // end of the unavailable case
	// Judge every version.
	var fit, nofit []versionView
	// Look at each.
	for _, t := range tags {
		// A cloud version runs on Ollama's servers, not on this computer: it is not offered here.
		if isCloudTag(t.Tag) {
			// Next version.
			continue
		} // end of the cloud check
		// Its view.
		v := versionView{Tag: t.Tag, Command: "ollama pull " + t.Tag, Size: t.SizeText, Context: t.Context, Input: t.Input, Age: t.Age, ageHours: t.AgeHours, sizeBytes: t.SizeBytes}
		// Whether this version is installed here, and what the saved tests say about it.
		if mark != nil {
			// Ask the marker.
			v.Installed, v.Note = mark(t.Tag)
		} // end of the marker check
		// One installed version marks the whole model.
		r.Installed = r.Installed || v.Installed
		// Why it does not fit, if it does not.
		v.Reason = versionReason(t, sel)
		// Fits when there is no reason.
		v.Fits = v.Reason == ""
		// Sort into the two lists.
		if v.Fits {
			// Fits.
			fit = append(fit, v)
		} else {
			// Does not fit.
			nofit = append(nofit, v)
		} // end of the sorting
	} // end of the version loop
	// Every version was a cloud version: nothing here can run on this computer.
	if len(fit)+len(nofit) == 0 {
		// Say so; the template adds the pointer to the official page.
		r.Unavailable = "all its versions run on Ollama's servers (cloud), not on this computer"
		// It is a cloud model after all.
		r.State = "cloud"
		// Done.
		return r
	} // end of the empty check
	// The count that fit.
	r.FitCount = len(fit)
	// The state of the model: at least one version fits, or none does.
	r.State = "nofit"
	// At least one fits.
	if r.FitCount > 0 {
		// The check mark state.
		r.State = "fits"
	} // end of the state choice
	// Inside each group: the most recently updated first, then the smaller download first (versions with no age, or no size, come last).
	sortVersions(fit)
	// The same for the others.
	sortVersions(nofit)
	// The size comparison uses every plain size version, not only the ones listed below.
	r.SizeRows = sizeRows(append(append([]versionView{}, fit...), nofit...))
	// A model with a fitting version also matched the typed disk space and memory.
	if r.FitCount > 0 && (sel.DiskGB >= 0 || sel.MemGB >= 0) {
		// The figures that were used.
		var figs []string
		// The disk.
		if sel.DiskGB >= 0 {
			// For example: 3419.9 GB free disk.
			figs = append(figs, findGBText(sel.DiskGB)+" free disk")
		} // end of the disk check
		// The memory.
		if sel.MemGB >= 0 {
			// For example: 130.7 GB memory.
			figs = append(figs, findGBText(sel.MemGB)+" memory")
		} // end of the memory check
		// The reason.
		r.Because = append(r.Because, "A version fits "+strings.Join(figs, " and "))
	} // end of the disk and memory reason
	// The versions that fit first, then the others; inside each group the installed ones come first, then the order above.
	all := append(installedFirst(fit), installedFirst(nofit)...)
	// Cut the list.
	if len(all) > maxFindVersions {
		// Count the rest.
		r.More = len(all) - maxFindVersions
		// Keep the first ones.
		all = all[:maxFindVersions]
	} // end of the cut
	// Keep them.
	r.Versions = all
	// The finished view.
	return r
} // end of buildResult

// findMachine is what this computer says about itself, for the prefilled fields.
type findMachine struct {
	// DiskGB is the free disk space in gigabytes, or -1 when not known.
	DiskGB float64
	// DiskWhere is the folder the figure was taken from.
	DiskWhere string
	// MemGB is the total memory in gigabytes, or -1 when not known.
	MemGB float64
	// GPU is the graphics card name, or empty when none was found.
	GPU string
	// Remote is true when Ollama runs on another computer, so none of these figures describe it.
	Remote bool
} // end of findMachine

// readFindMachine reads the machine facts; for Ollama on another computer it reports only that.
func readFindMachine(ctx context.Context, local bool) findMachine {
	// Start with "not known".
	fm := findMachine{DiskGB: -1, MemGB: -1, Remote: !local}
	// Another computer: these figures would describe the wrong one.
	if !local {
		// Stop.
		return fm
	} // end of the remote case
	// The memory and the graphics card come from the same reading the monitor uses.
	snap := snapshotMachine(ctx, true)
	// Memory.
	if snap.MemTotalGB > 0 {
		// Keep it.
		fm.MemGB = snap.MemTotalGB
	} // end of the memory check
	// The graphics card.
	fm.GPU = snap.GPUName
	// The folder whose disk matters: the model folder when it is set, otherwise the home folder.
	where := os.Getenv("OLLAMA_MODELS")
	// Not set or not there: the home folder.
	if st, err := os.Stat(where); where == "" || err != nil || !st.IsDir() {
		// The home folder.
		where, _ = os.UserHomeDir()
	} // end of the folder choice
	// Read the free space.
	if where != "" {
		// Ask the system.
		if free, err := osFreeDiskBytes(where); err == nil {
			// In gigabytes (decimal, like every size shown).
			fm.DiskGB = float64(free) / 1e9
			// Where it was read.
			fm.DiskWhere = where
		} // end of the read check
	} // end of the folder check
	// The facts.
	return fm
} // end of readFindMachine

// findPage is everything the Find LLM template shows.
type findPage struct {
	// Theme and Size are the saved look choices.
	Theme, Size string
	// Lang is the chosen language code (en, de or fr).
	Lang string
	// Token proves the form comes from this page.
	Token string
	// Tips are the help bubbles by name.
	Tips map[string]tipView
	// Abilities are the tick boxes with their state.
	Abilities []findTick
	// Sizes and Contexts are the class tick boxes with their state.
	Sizes, Contexts []findTick
	// Chat is whether "Chat and writing" is ticked.
	Chat bool
	// AnyMode is whether "Match ANY ticked" is chosen; false means "Match ALL ticked".
	AnyMode bool
	// Domains are the boxes of the fields of use.
	Domains []domainTick
	// SortName is whether Name A to Z is chosen.
	SortName bool
	// SortUpdated is whether Updated: new to old is chosen, which is the default; when neither this nor SortName is true, Most downloaded is chosen.
	SortUpdated bool
	// UpdatedNote explains the Updated order under the results (rounded words, ties by name); empty for the other orders.
	UpdatedNote string
	// DomainAnyMode is whether "Match ANY ticked" is chosen for the fields of use.
	DomainAnyMode bool
	// NameQuery is the text of the "Search by name" box.
	NameQuery string
	// Disk and Mem are the typed numbers, as text.
	Disk, Mem string
	// DiskNote and MemNote explain where the numbers come from.
	DiskNote, MemNote string
	// GPU is the graphics card line.
	GPU string
	// Problems are the things wrong with what was typed.
	Problems []string
	// Searched is true after a search, so the results block is drawn.
	Searched bool
	// Error is the reason the library could not be read (empty when it could).
	Error string
	// ReadAt is when the list was read, with its zone.
	ReadAt string
	// Results are the models shown.
	Results []resultView
	// Summary is the sentence above the results: how many models match, which are shown, when the list was read, and what was left out.
	Summary string
	// CopyNote says that the list is a saved copy, with its date and why; empty when the list was read live.
	CopyNote string
	// AgeNote is true when at least one version shows an update age, so the page explains how the ages are written and used.
	AgeNote bool
	// CanResort is true when models are listed, so the Sort by choice re-sorts them at once (the page then carries the small sort script).
	CanResort bool
	// ShowCopy is true when at least one version fits, so the page carries Copy buttons and the monitor's own copy script.
	ShowCopy bool
	// CloudResults are the cloud-only models shown in their own section.
	CloudResults []resultView
	// CloudMore counts the cloud-only models that match but are not shown.
	CloudMore int
	// InstalledCount is how many of the listed versions are installed here.
	InstalledCount int
	// InstalledNote says that the installed models could not be read, so no version is marked (empty when they could).
	InstalledNote string
} // end of findPage

// domainTick is one box of the fields of use.
type domainTick struct {
	// Name is the form field name.
	Name string
	// Label is the wording.
	Label string
	// Tip is the very short help line.
	Tip string
	// TipID is the id of its tooltip.
	TipID string
	// On is true when ticked.
	On bool
} // end of domainTick

// findTick is one tick box.
type findTick struct {
	// Name is the form field name.
	Name string
	// Label is the plain wording.
	Label string
	// Range is the number explanation (for classes).
	Range string
	// On is true when ticked.
	On bool
	// Tip is the help bubble.
	Tip tipView
} // end of findTick

// findKept is the last successful search, kept in memory only: it is gone when the program stops, so it is empty at every start.
type findKept struct {
	// sel holds the choices that were ticked and typed.
	sel findSelection
	// results are the models found, with their versions.
	results []resultView
	// cloudRes are the cloud-only models shown.
	cloudRes []resultView
	// cloudMore counts the cloud-only models that match but are not shown.
	cloudMore int
	// total, cloud and noSize are the counts the summary line needs.
	total, cloud, noSize int
	// readAt says when the list was read, with its zone.
	readAt string
	// copyNote and instNote are the notes that were shown with the results.
	copyNote, instNote string
} // end of findKept

// findReadLayout is how the time a list was read is written, with its zone.
const findReadLayout = "2006-01-02 15:04:05 MST (UTC-07:00)"

// findView is everything that one drawing of the Find LLM page needs besides the request; a struct, because a list of seventeen loose values is easy to mix up.
type findView struct {
	// sel holds the choices that were ticked and typed.
	sel findSelection
	// fm is what is known about the machine.
	fm findMachine
	// problems are the typing mistakes to show.
	problems []string
	// searched is true when results (even none) are being shown.
	searched bool
	// results are the models found, with their versions.
	results []resultView
	// cloudRes are the cloud-only models shown.
	cloudRes []resultView
	// cloudMore counts the cloud-only models that match but are not shown.
	cloudMore int
	// total, cloud and noSize are the counts the summary line needs.
	total, cloud, noSize int
	// errText is the reason nothing could be shown (empty when all is well).
	errText string
	// readAt says when the list was read, with its zone.
	readAt string
	// copyNote and instNote are the notes shown with the results.
	copyNote, instNote string
	// status is the HTTP status line to send.
	status int
} // end of findView

// view makes the drawing of a kept search: exactly as it was found.
func (k *findKept) view(fm findMachine) findView {
	// Everything comes from the kept search; only the machine is read again.
	return findView{sel: k.sel, fm: fm, searched: true, results: k.results, cloudRes: k.cloudRes, cloudMore: k.cloudMore, total: k.total, cloud: k.cloud, noSize: k.noSize, readAt: k.readAt, copyNote: k.copyNote, instNote: k.instNote, status: http.StatusOK}
} // end of view

// findSite holds what the four handlers of the Find LLM page share.
type findSite struct {
	// addr is where Ollama runs.
	addr ollamaAddress
	// token is the page token that every form must carry.
	token string
	// store holds the performance history (it marks installed versions).
	store *perfStore
	// page is the template, parsed once.
	page *template.Template
	// local says whether Ollama runs on this computer.
	local bool
	// tips are the help bubbles, by name.
	tips map[string]tipView
	// mu guards kept, because requests run side by side.
	mu sync.Mutex
	// kept is the last successful search; nil when there is none.
	kept *findKept
} // end of findSite

// newFindSite parses the template once and builds the help bubbles.
func newFindSite(addr ollamaAddress, token string, store *perfStore) *findSite {
	// The shared values.
	s := &findSite{addr: addr, token: token, store: store, local: isLocalAddress(addr.URL), tips: map[string]tipView{}}
	// Parse the template once.
	s.page = template.Must(template.New("findllm").Funcs(i18nFuncs).Parse(findLLMTemplateText + tipsTemplateText + langbarTemplateText))
	// Build the bubbles from the table of texts.
	for key, heading := range findTipHeadings {
		// One bubble.
		s.tips[key] = makeFindTip("tip-find-"+key, heading)
	} // end of the bubble loop
	// Ready.
	return s
} // end of newFindSite

// findLLMHandlers makes the four handlers of the Find LLM page: the first shows the choices (or the kept results of the last search), the second reads the library and shows the models, the third forgets the kept search, the fourth sorts the kept results again; the second asks the public website, and only the address of its page leaves this computer.
func findLLMHandlers(addr ollamaAddress, token string, store *perfStore) (http.HandlerFunc, http.HandlerFunc, http.HandlerFunc, http.HandlerFunc) {
	// One shared state for all four.
	s := newFindSite(addr, token, store)
	// Hand back all four.
	return s.show, s.search, s.reset, s.resort
} // end of findLLMHandlers

// keptNow returns the kept search (nil when there is none).
func (s *findSite) keptNow() *findKept {
	// Take the lock.
	s.mu.Lock()
	// Release it at the end.
	defer s.mu.Unlock()
	// The kept search.
	return s.kept
} // end of keptNow

// setKept keeps a search in memory, so a visit to the monitor and back shows it again; nil forgets it.
func (s *findSite) setKept(k *findKept) {
	// Take the lock.
	s.mu.Lock()
	// Release it at the end.
	defer s.mu.Unlock()
	// Keep it.
	s.kept = k
} // end of setKept

// tokenOK checks the page token of a form and answers 403 itself when it is wrong.
func (s *findSite) tokenOK(w http.ResponseWriter, r *http.Request) bool {
	// Only the page's own form may do this.
	if !tokenValid(s.token, r.PostFormValue("token")) {
		// Refuse.
		http.Error(w, "forbidden", http.StatusForbidden)
		// Stop.
		return false
	} // end of the token check
	// Allowed.
	return true
} // end of tokenOK

// machineNotes says where the disk number, the memory number and the graphics card text come from.
func machineNotes(fm findMachine) (diskNote, memNote, gpu string) {
	// Where the disk number comes from.
	switch {
	// Ollama is elsewhere.
	case fm.Remote:
		// Say so.
		diskNote = "Ollama is on another computer, so nothing was measured here. Type the free space on that computer, or leave it empty to skip this check."
	// Measured.
	case fm.DiskWhere != "":
		// Say where.
		diskNote = "Measured on the disk of " + fm.DiskWhere + ". If Ollama runs in Docker or keeps its models on another disk, type the free space of that disk instead."
	// Not measured.
	default:
		// Say so.
		diskNote = "The free space could not be measured. Type it, or leave it empty to skip this check."
	} // end of the disk note
	// Where the memory number comes from.
	switch {
	// Ollama is elsewhere.
	case fm.Remote:
		// Say so.
		memNote = "Type the memory of the computer Ollama runs on, or leave it empty to skip this check."
	// Measured.
	case fm.MemGB >= 0:
		// Say so.
		memNote = "Measured: the total memory of this computer. On a computer with a graphics card that has its own memory, use that memory instead."
	// Not measured.
	default:
		// Say so.
		memNote = "The memory could not be measured. Type it, or leave it empty to skip this check."
	} // end of the memory note
	// The graphics card.
	switch {
	// Ollama is elsewhere.
	case fm.Remote:
		// Say so.
		gpu = "Not known (Ollama is on another computer)"
	// Found.
	case fm.GPU != "":
		// The name.
		gpu = "Found: " + fm.GPU
	// Not found.
	default:
		// Say so.
		gpu = "Not found by the graphics tool; models would run on the processor"
	} // end of the graphics note
	// All three.
	return diskNote, memNote, gpu
} // end of machineNotes

// pageFor makes the page data for one drawing: the tick boxes, the typed numbers and the notes about the machine; the icons and flags are added afterwards.
func (s *findSite) pageFor(r *http.Request, v findView) findPage {
	// The basic data.
	data := findPage{Theme: themeFromRequest(r), Lang: langFromRequest(r), Size: sizeFromRequest(r), Token: s.token, Tips: s.tips, Chat: v.sel.Chat, AnyMode: v.sel.Any, DomainAnyMode: v.sel.DomainAny, SortName: sortOrder(v.sel.Sort) == "name", SortUpdated: sortOrder(v.sel.Sort) == "updated", UpdatedNote: updatedNote(v.sel.Sort, v.results, v.cloudRes), Problems: v.problems, Searched: v.searched, Error: v.errText, ReadAt: v.readAt, CopyNote: v.copyNote, InstalledNote: v.instNote, CloudResults: v.cloudRes, CloudMore: v.cloudMore, Results: v.results, Summary: findSummaryL(langFromRequest(r), len(v.results), v.total, v.cloud, v.noSize, v.sel.Sort, v.readAt)}
	// Show the typed names again in their box.
	data.NameQuery = v.sel.Name
	// A name search that matched nothing needs its own advice, not "tick fewer".
	if len(v.sel.Terms) > 0 && v.total == 0 {
		// The advice, then when the list was read.
		data.Summary = tp(data.Lang, "No model name in the official library contains what you typed. Check the spelling or type a shorter part.") + " " + fp(data.Lang, "The library list was read on %v.", v.readAt)
	} // end of the no-name case
	// The abilities.
	for _, k := range abilityKeys {
		// One box.
		data.Abilities = append(data.Abilities, findTick{Name: "ab_" + k, Label: findAbilityLabels[k], On: v.sel.Abilities[k], Tip: s.tips[k]})
	} // end of the abilities
	// The size classes.
	for _, c := range paramClasses {
		// One box.
		data.Sizes = append(data.Sizes, findTick{Name: "sz_" + c.Key, Label: c.Label, Range: c.Range, On: v.sel.Sizes[c.Key]})
	} // end of the sizes
	// The memory classes.
	for _, c := range contextClasses {
		// One box.
		data.Contexts = append(data.Contexts, findTick{Name: "cx_" + c.Key, Label: c.Label, Range: c.Range, On: v.sel.Contexts[c.Key]})
	} // end of the contexts
	// The boxes of the fields of use.
	for _, d := range findDomains {
		// One box.
		data.Domains = append(data.Domains, domainTick{Name: "dom_" + d.Key, Label: d.Label, Tip: d.Tip, TipID: "tip-dom-" + d.Key, On: v.sel.Domains[d.Key]})
	} // end of the fields
	// The typed numbers.
	data.Disk, data.Mem = numberText(v.sel.DiskGB), numberText(v.sel.MemGB)
	// Where the numbers and the graphics card come from.
	data.DiskNote, data.MemNote, data.GPU = machineNotes(v.fm)
	// Ready.
	return data
} // end of pageFor

// markFindIcons gives each result its state icon, each with its own tooltip name, so no two tooltips share a name.
func markFindIcons(data *findPage) {
	// The state icons.
	for ri := range data.Results {
		// The model's icon.
		data.Results[ri].Icon = modelIcon(data.Results[ri].State, fmt.Sprintf("tipstate-%d", ri))
		// A model that fits but needs a newer Ollama gets the warning symbol instead of the check mark.
		if data.Results[ri].State == "fits" && data.Results[ri].OllamaState == "old" {
			// The triangle.
			data.Results[ri].Icon = iconView{Kind: "warn", Label: "Needs a newer Ollama", ID: fmt.Sprintf("tipstate-%d", ri), Text: tipModelOld}
		} // end of the model warning
		// Each version's icon.
		for vi := range data.Results[ri].Versions {
			// One version.
			data.Results[ri].Versions[vi].Icon = versionIcon(data.Results[ri].Versions[vi].Fits, fmt.Sprintf("tipver-%d-%d", ri, vi))
			// A version that fits but needs a newer Ollama gets the warning symbol too.
			if data.Results[ri].Versions[vi].NeedsUpdate {
				// The triangle.
				data.Results[ri].Versions[vi].Icon = iconView{Kind: "warn", Label: "Needs a newer Ollama", ID: fmt.Sprintf("tipver-%d-%d", ri, vi), Text: tipVersionOld}
			} // end of the version warning
		} // end of the version loop
	} // end of the model loop
	// The cloud section's icons.
	for ci := range data.CloudResults {
		// One cloud model.
		data.CloudResults[ci].Icon = modelIcon("cloud", fmt.Sprintf("tipcloud-%d", ci))
	} // end of the cloud loop
} // end of markFindIcons

// countFindFlags counts the installed versions and sets the flags that depend on what is listed: copy buttons are offered only next to versions that fit.
func countFindFlags(data *findPage) {
	// Look at each model.
	for _, res := range data.Results {
		// Look at each version.
		for _, v := range res.Versions {
			// Count the installed versions.
			if v.Installed {
				// One more.
				data.InstalledCount++
			} // end of the installed count
			// An update age is shown.
			if v.Age != "" {
				// Explain the ages once.
				data.AgeNote = true
			} // end of the age check
			// One that fits is enough.
			if v.Fits {
				// Show the buttons.
				data.ShowCopy = true
			} // end of the fit check
		} // end of the version loop
	} // end of the model loop
} // end of countFindFlags

// render draws the page for one view.
func (s *findSite) render(w http.ResponseWriter, r *http.Request, v findView) {
	// The tick boxes, the numbers and the notes.
	data := s.pageFor(r, v)
	// The icons.
	markFindIcons(&data)
	// The flags.
	countFindFlags(&data)
	// Models are listed: a change of the Sort by choice may re-sort them.
	data.CanResort = v.searched && len(v.results)+len(v.cloudRes) > 0
	// Translate what was built in Go (English stays as it is).
	data.localize()
	// Draw the page in the one shared place.
	renderPage(w, s.page, "find LLM page", data, pageOptions{Status: v.status, Policy: policyIf(data.ShowCopy || data.CanResort, contentSecurityPolicyWithScript)})
} // end of render

// show draws the choices with the defaults and the measured machine figures; it asks nothing from the internet.
func (s *findSite) show(w http.ResponseWriter, r *http.Request) {
	// Read the machine.
	fm := readFindMachine(r.Context(), s.local)
	// Show the last successful search again, exactly as it was found, until a new search or the reset.
	if k := s.keptNow(); k != nil {
		// Draw the kept choices and results.
		s.render(w, r, k.view(fm))
		// Done.
		return
	} // end of the kept check
	// The starting choices: chat and writing, small and medium models, no ability or memory filter.
	sel := findSelection{Chat: true, Abilities: map[string]bool{}, Sizes: map[string]bool{"small": true, "medium": true}, Contexts: map[string]bool{}, DiskGB: fm.DiskGB, MemGB: fm.MemGB}
	// Draw.
	s.render(w, r, findView{sel: sel, fm: fm, status: http.StatusOK})
} // end of show

// libraryList is the list of models that a search works with, and the note when it is only a saved copy.
type libraryList struct {
	// models are the models of the library.
	models []siteModel
	// at is when the list was read.
	at time.Time
	// copyNote says that the list is a saved copy (empty for a live reading).
	copyNote string
} // end of libraryList

// readLibraryList reads the current list from the library; when that fails it uses the saved copy, clearly dated; when there is no copy either it returns the reason as the second value, and nothing is shown.
func readLibraryList(ctx context.Context) (libraryList, string) {
	// Read the current list from the library.
	models, at, err := liveSiteList(ctx, time.Now)
	// A live reading is kept for the next time ollama.com cannot be reached.
	if err == nil {
		// Keep it.
		saveLibraryCopy(models, at)
		// Use it.
		return libraryList{models: models, at: at}, ""
	} // end of the live check
	// The saved copy of the last successful reading.
	saved, savedAt, cerr := loadLibraryCopy()
	// No usable copy: say why, show no data.
	if cerr != nil {
		// The reason.
		return libraryList{}, "The Ollama library could not be read just now: " + err.Error() + ". No saved copy of the list exists yet (one is saved after each successful search), so nothing is shown rather than something that may be out of date."
	} // end of the copy check
	// Work with the copy, with the reason and the date.
	return libraryList{models: saved, at: savedAt, copyNote: "ollama.com could not be reached just now (" + err.Error() + "). This is a saved copy of the library list from " + savedAt.Format(findReadLayout) + ", so it may be out of date. The versions and sizes of each model cannot be checked now; open the official page of a model to see them."}, ""
} // end of readLibraryList

// fillResults reads the tags page of each shown model, side by side (at most findParallel at the same time), and puts the models with a fitting version first.
func fillResults(ctx context.Context, shown []siteModel, sel findSelection, copyNote string, mark func(string) (bool, string), runVer checkResult) []resultView {
	// The results, filled side by side.
	results := make([]resultView, len(shown))
	// Wait for all of them.
	var wg sync.WaitGroup
	// At most findParallel at the same time.
	gate := make(chan struct{}, findParallel)
	// All type reads of this search share one time limit.
	typeCtx, stopTypes := context.WithTimeout(ctx, typeBudget)
	// Release the timer at the end.
	defer stopTypes()
	// Start one read per model.
	for i := range shown {
		// One more to wait for.
		wg.Add(1)
		// Take a place.
		gate <- struct{}{}
		// Run it.
		go func(i int) {
			// Free the place and report done.
			defer func() { <-gate; wg.Done() }()
			// A saved copy means ollama.com is not reachable: do not wait for it again for every model.
			if copyNote != "" {
				// Never guess: the model is listed without versions.
				results[i] = buildResult(shown[i], nil, "ollama.com could not be reached", sel, mark)
				// Done.
				return
			} // end of the copy check
			// Read the tags page.
			tags, terr := fetchSiteTags(ctx, shown[i].Name)
			// A failure.
			if terr != nil {
				// Never guess: the model is listed without versions.
				results[i] = buildResult(shown[i], nil, terr.Error(), sel, mark)
				// Done.
				return
			} // end of the failure check
			// The model with its versions.
			results[i] = buildResult(shown[i], tags, "", sel, mark)
			// Dense or mixture of experts, per size.
			addModelTypes(typeCtx, &results[i], tags)
			// The model's own page may say which Ollama version it needs; when the page cannot be read, nothing is said about it.
			if txt, perr := fetchSiteModelText(ctx, shown[i].Name); perr == nil {
				// A sentence of the kind "requires Ollama 0.35.1 or later".
				if need, ok := ollamaNeeded(txt); ok {
					// Record it and judge it against the running version.
					applyOllamaNeed(&results[i], need, runVer)
				} // end of the sentence check
			} // end of the page check
		}(i) // end of the goroutine
	} // end of the model loop
	// Wait.
	wg.Wait()
	// A search by name keeps the newest-first order, so models that do not fit stay in their place.
	if len(sel.Terms) > 0 {
		// Done.
		return results
	} // end of the name search check
	// Models with a fitting version first (the order of popularity is kept inside each group).
	sort.SliceStable(results, func(i, j int) bool {
		// A model that fits somewhere comes first.
		return (results[i].FitCount > 0) && (results[j].FitCount == 0)
	}) // end of the sort
	// Done.
	return results
} // end of fillResults

// searchNotes makes the note under the results: when the installed models could not be read it says so (not needed for a saved copy, which shows no versions), and a label on ollama.com that this program does not know is reported instead of ignored.
func searchNotes(instErr error, copyNote string, models []siteModel) string {
	// The note.
	var instNote string
	// The reading failed while versions are shown.
	if instErr != nil && copyNote == "" {
		// The reason, in plain words.
		instNote = "The installed models could not be read just now (" + instErr.Error() + "), so installed versions are not marked."
	} // end of the note check
	// A label that this program does not know.
	if lab := unknownLabelNote(models); lab != "" {
		// Keep an earlier note and add this one.
		if instNote != "" {
			// A space between the two sentences.
			instNote += " "
		} // end of the space check
		// Add the sentence.
		instNote += lab
	} // end of the label note
	// Done.
	return instNote
} // end of searchNotes

// cloudSection makes the cloud-only models: they get their own section, and no versions are read for them, because nothing is downloaded; it returns the ones shown, how many more match, and the count that counts as left out.
func cloudSection(models []siteModel, sel findSelection, cloud int) ([]resultView, int, int) {
	// The cloud-only models.
	cloudModels, cloudSkipped := findCloudModels(models, sel)
	// How many are shown and how many are only counted.
	var cloudRes []resultView
	// The first ones of the chosen order.
	for i, m := range cloudModels {
		// Stop at the limit.
		if i >= maxFindCloud {
			// The rest are counted.
			break
		} // end of the limit check
		// One more.
		cloudRes = append(cloudRes, cloudView(m))
	} // end of the cloud loop
	// The ones not shown.
	cloudMore := len(cloudModels) - len(cloudRes)
	// Cloud-only models count as "left out" only when a size or memory class was ticked, which does not apply to them; otherwise they are shown below.
	cloudLeft := 0
	// A class was ticked.
	if cloudSkipped {
		// Say how many were left out.
		cloudLeft = cloud
	} // end of the class check
	// Done.
	return cloudRes, cloudMore, cloudLeft
} // end of cloudSection

// search reads the library and shows the models.
func (s *findSite) search(w http.ResponseWriter, r *http.Request) {
	// Only the page's own form may start a search (it reads the internet).
	if !s.tokenOK(w, r) {
		// Stop.
		return
	} // end of the token check
	// Read the machine again, for the notes.
	fm := readFindMachine(r.Context(), s.local)
	// The typed choices.
	sel, problems := parseFindForm(r.PostFormValue)
	// Typed wrongly: show the form again, read nothing.
	if len(problems) > 0 {
		// Draw with the problems.
		s.render(w, r, findView{sel: sel, fm: fm, problems: problems, status: http.StatusBadRequest})
		// Stop.
		return
	} // end of the problem check
	// Read the list: live, or the saved copy, or the reason why there is nothing to show.
	lib, why := readLibraryList(r.Context())
	// Nothing to show.
	if why != "" {
		// Draw with the reason.
		s.render(w, r, findView{sel: sel, fm: fm, searched: true, errText: why, status: http.StatusOK})
		// Stop.
		return
	} // end of the reason check
	// Apply the choices the list can answer.
	cands, noSize, cloud := findCandidates(lib.models, sel)
	// The first ones get their tags pages read.
	shown := cands
	// How many to show: more for a search by name.
	limit := maxFindResults
	// A name search.
	if len(sel.Terms) > 0 {
		// The larger limit.
		limit = maxNameResults
	} // end of the limit choice
	// Cut the list.
	if len(shown) > limit {
		// Keep the first ones of the chosen order.
		shown = shown[:limit]
	} // end of the cut
	// What is installed here now, so installed versions can be marked; if Ollama cannot be read, nothing is marked and the page says so.
	inst, instErr := fetchInstalled(r.Context(), s.addr.URL, defaultCheckTimeout)
	// The marker for the versions (nil when the list could not be read).
	mark := installedMarker(inst, s.store, instErr == nil)
	// The version of the Ollama that is running, to judge the models that need a newer one.
	runVer := checkOllama(r.Context(), s.addr.URL, defaultCheckTimeout)
	// The models, with their versions.
	results := fillResults(r.Context(), shown, sel, lib.copyNote, mark, runVer)
	// The cloud-only models.
	cloudRes, cloudMore, cloudLeft := cloudSection(lib.models, sel, cloud)
	// Keep this search in memory, so a visit to the monitor and back shows it again; the time the list was read comes with its zone.
	k := &findKept{sel: sel, results: results, cloudRes: cloudRes, cloudMore: cloudMore, total: len(cands), cloud: cloudLeft, noSize: noSize, readAt: lib.at.Format(findReadLayout), copyNote: lib.copyNote, instNote: searchNotes(instErr, lib.copyNote, lib.models)}
	// Keep it.
	s.setKept(k)
	// Draw the results.
	s.render(w, r, k.view(fm))
} // end of search

// reset forgets the kept search and shows the starting choices again.
func (s *findSite) reset(w http.ResponseWriter, r *http.Request) {
	// Only the page's own form may do this.
	if !s.tokenOK(w, r) {
		// Stop.
		return
	} // end of the token check
	// Forget the kept search.
	s.setKept(nil)
	// Back to the page with the starting choices; a redirect keeps a reload from sending the form again.
	http.Redirect(w, r, "/findllm", http.StatusSeeOther)
} // end of reset

// resort sorts the kept results again for the chosen order, without reading anything from the internet.
func (s *findSite) resort(w http.ResponseWriter, r *http.Request) {
	// Only the page's own form may do this.
	if !s.tokenOK(w, r) {
		// Stop.
		return
	} // end of the token check
	// Change the kept search under the lock.
	s.mu.Lock()
	// Only when there is a kept search.
	if s.kept != nil {
		// The new order: Name A to Z, Most downloaded or, by default, most recently updated first.
		s.kept.sel.Sort = sortOrder(r.PostFormValue("sort"))
		// Sort the local models, keeping the ones with a fitting version first.
		resortViews(s.kept.results, s.kept.sel.Sort, len(s.kept.sel.Terms) == 0)
		// Sort the cloud-only models (they have no versions to fit).
		resortViews(s.kept.cloudRes, s.kept.sel.Sort, false)
	} // end of the kept check
	// Release the lock.
	s.mu.Unlock()
	// Back to the page at the Sort by choice; a redirect keeps a reload from sending the form again.
	http.Redirect(w, r, "/findllm#sortby", http.StatusSeeOther)
} // end of resort

// resortViews puts shown models in order again: order "name" is Name A to Z, "downloads" is most downloaded first (equal counts by name), anything else is the default, the most recently updated first (same words by name); with fitFirst a model that has a fitting version stays ahead of the others.
func resortViews(list []resultView, order string, fitFirst bool) {
	// An empty or unknown order is the default.
	order = sortOrder(order)
	// A stable sort, so equal models keep their places.
	sort.SliceStable(list, func(i, j int) bool {
		// Fitting models first, when asked.
		if fitFirst && (list[i].FitCount > 0) != (list[j].FitCount > 0) {
			// The fitting one is first.
			return list[i].FitCount > 0
		} // end of the fit check
		// By name.
		if order == "name" {
			// A to Z.
			return list[i].Name < list[j].Name
		} // end of the name order
		// By the update words.
		if order == "updated" {
			// The more recent first.
			return updatedBefore(list[i].Updated, list[i].Name, list[j].Updated, list[j].Name)
		} // end of the updated order
		// The download counts.
		pi, pj := pullsNumber(list[i].Pulls), pullsNumber(list[j].Pulls)
		// The higher count first.
		if pi != pj {
			// Decide by count.
			return pi > pj
		} // end of the count check
		// Then by name.
		return list[i].Name < list[j].Name
	}) // end of the sort
} // end of resortViews

// updatedNote explains the order Updated: new to old under the results; it is empty for the other orders and when no model is listed. It says so when no listed model carries update words (a saved copy made before this field existed has none).
func updatedNote(order string, lists ...[]resultView) string {
	// Only for the Updated order (the default, also for an empty or unknown order).
	if sortOrder(order) != "updated" {
		// Nothing to explain.
		return ""
	} // end of the order check
	// How many models are listed and how many of them carry readable update words.
	total, known := 0, 0
	// Each list (local and cloud-only).
	for _, l := range lists {
		// Each model.
		for _, v := range l {
			// One more model.
			total++
			// It carries update words.
			if updatedHours(v.Updated) >= 0 {
				// One more with words.
				known++
			} // end of the words check
		} // end of the model loop
	} // end of the list loop
	// No model is listed: nothing to explain.
	if total == 0 {
		// Empty.
		return ""
	} // end of the empty check
	// No model has update words: say why the order is the name order.
	if known == 0 {
		// The honest reason.
		return "No update words are available for these models (a saved copy of the list made by an older version of this program has none), so they are in name order."
	} // end of the none check
	// The usual explanation.
	return "Models are ordered by the update words ollama.com shows for each model, such as \"1 month ago\", the most recent first. The words are rounded and give no exact date, so models with the same words are in name order, and a model without update words comes last."
} // end of updatedNote

// findSummary writes the sentence above the results in correct singular and plural, in English.
func findSummary(shown, total, cloud, noSize int, order, readAt string) string {
	// English is the default language.
	return findSummaryL(defaultLang, shown, total, cloud, noSize, order, readAt)
} // end of findSummary

// fp fills values into a phrase of the chosen language; with no translation the English phrase is filled the same way.
func fp(lang, pattern string, args ...any) string {
	// Translate the pattern, then fill it.
	return fmt.Sprintf(tp(lang, pattern), args...)
} // end of fp

// findSummaryL writes the sentence above the results in the chosen language.
func findSummaryL(lang string, shown, total, cloud, noSize int, order, readAt string) string {
	// The sentence about when the list was read.
	read := fp(lang, "The library list was read on %v.", readAt)
	// Nothing matched.
	if total == 0 {
		// Say so, with the same facts.
		return tp(lang, "No model matches your choices. Try ticking fewer of them.") + " " + read + findLeftOutL(lang, cloud, noSize)
	} // end of the empty case
	// How many are shown.
	which := tp(lang, "all are shown")
	// Fewer shown than matching.
	if shown < total {
		// The words depend on the order chosen.
		switch sortOrder(order) {
		// By name.
		case "name":
			// The first ones by name.
			which = fp(lang, "the first %v by name are shown", shown)
		// By downloads.
		case "downloads":
			// The most downloaded.
			which = fp(lang, "the %v most downloaded are shown", shown)
		// By update.
		default:
			// The most recently updated.
			which = fp(lang, "the %v most recently updated are shown", shown)
		} // end of the order check
	} // end of the count check
	// The verb depends on one or many.
	pattern := "%v match your choices; %v."
	// One model.
	if total == 1 {
		// Singular.
		pattern = "%v matches your choices; %v."
	} // end of the verb choice
	// The sentence, then when the list was read, then what was left out.
	return fp(lang, pattern, localizeCount(lang, countText(total)), which) + " " + read + findLeftOutL(lang, cloud, noSize)
} // end of findSummaryL

// findLeftOutL says what was left out of the list because of the chosen size or memory class, in the chosen language.
func findLeftOutL(lang string, cloud, noSize int) string {
	// Start empty.
	s := ""
	// Cloud models are not shown when a size or memory class is chosen.
	switch {
	// One.
	case cloud == 1:
		// The sentence.
		s += " " + tp(lang, "1 cloud model (it runs on Ollama's servers, not on this computer) is not shown because you chose a size or a memory class, which does not apply to it.")
	// Several.
	case cloud > 1:
		// The sentence with the number.
		s += " " + fp(lang, "%v cloud models (they run on Ollama's servers, not on this computer) are not shown because you chose a size or a memory class, which does not apply to them.", cloud)
	} // end of the cloud switch
	// Models with no size are left out when a size is chosen.
	switch {
	// One.
	case noSize == 1:
		// The sentence.
		s += " " + tp(lang, "1 model that shows no size was left out because you chose a size.")
	// Several.
	case noSize > 1:
		// The sentence with the number.
		s += " " + fp(lang, "%v models that show no size were left out because you chose a size.", noSize)
	} // end of the size switch
	// The result.
	return s
} // end of findLeftOutL

// numberText writes a number for a text box: empty when not known.
func numberText(v float64) string {
	// Not known.
	if v < 0 {
		// Empty.
		return ""
	} // end of the unknown case
	// One decimal.
	return strconv.FormatFloat(v, 'f', 1, 64)
} // end of numberText
