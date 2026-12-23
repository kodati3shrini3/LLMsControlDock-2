// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// context carries the time limit of the website reads.
	"context"
	// html turns entities in the page back into plain characters.
	"html"
	// regexp finds the model file link and the detail rows.
	"regexp"
	// sort orders the sizes from small to large.
	"sort"
	// strconv reads the expert numbers.
	"strconv"
	// strings cuts tags apart.
	"strings"
	// sync guards the saved answers, because searches run side by side.
	"sync"
	// time limits how long the reads take and how long an answer is reused.
	"time"
) // end of imports

// typeBudget is the longest one search spends reading model types; sizes not read by then are shown as not known.
const typeBudget = 40 * time.Second

// maxTypeSizes is how many sizes of one model are checked, so one large family cannot cause a flood of requests.
const maxTypeSizes = 8

// modelFileLink finds the link to the model file's detail page on a version page (not the licence, settings or template links).
var modelFileLink = regexp.MustCompile(`href="(/library/[a-z0-9._-]+:[A-Za-z0-9._-]+/blobs/[0-9a-f]+)"[^>]*>\s*model\s*</a>`)

// detailRow finds one name and value row of the detail page.
var detailRow = regexp.MustCompile(`<div class="text-neutral-600 sm:text-black">([^<]*)</div>\s*<div class="sm:hidden font-mono font-medium py-1">\s*([^<]*?)\s*</div>`)

// modelType says whether a model is dense or a mixture of experts.
type modelType struct {
	// Kind is "dense", "moe" or empty when it could not be read (it is never guessed).
	Kind string
} // end of modelType

// sizeType is the type of one size of a model.
type sizeType struct {
	// Size is the size tag, for example "30b".
	Size string
	// Type is what was read for that size.
	Type modelType
} // end of sizeType

// typeBadge is one label next to the model name: a kind and the sizes it applies to.
type typeBadge struct {
	// Kind is "dense", "moe" or empty (not known).
	Kind string
	// Sizes lists the sizes; empty when every checked size is of this one kind.
	Sizes string
} // end of typeBadge

// typeBadges groups the sizes by kind, so a family with both kinds shows both labels.
func typeBadges(types []sizeType, skipped int) []typeBadge {
	// The labels.
	var badges []typeBadge
	// Dense first, then mixture of experts, then not known.
	for _, kind := range []string{"dense", "moe", ""} {
		// The sizes of this kind.
		var sizes []string
		// Look at each size.
		for _, t := range types {
			// Same kind.
			if t.Type.Kind == kind {
				// Keep its name.
				sizes = append(sizes, t.Size)
			} // end of the kind check
		} // end of the sizes
		// A kind with no size gets no label.
		if len(sizes) > 0 {
			// Add it.
			badges = append(badges, typeBadge{Kind: kind, Sizes: strings.Join(sizes, ", ")})
		} // end of the empty check
	} // end of the kinds
	// One kind for everything needs no list of sizes.
	if len(badges) == 1 && skipped == 0 {
		// Leave the list out.
		badges[0].Sizes = ""
	} // end of the single check
	// The finished labels.
	return badges
} // end of typeBadges

// parseModelType reads the type from a detail page: an expert count means a mixture of experts, a named architecture without one means dense.
func parseModelType(page string) modelType {
	// The rows by name.
	rows := map[string]string{}
	// Each row of the page.
	for _, m := range detailRow.FindAllStringSubmatch(page, -1) {
		// Keep the name and the value.
		rows[html.UnescapeString(strings.TrimSpace(m[1]))] = html.UnescapeString(strings.TrimSpace(m[2]))
	} // end of the rows
	// The architecture names the prefix of the other rows.
	arch := rows["general.architecture"]
	// Without it the page is not what we expect.
	if arch == "" {
		// Not known.
		return modelType{}
	} // end of the architecture check
	// The expert count, when there is one.
	text, present := rows[arch+".expert_count"]
	// No expert count: dense.
	if !present {
		// Dense.
		return modelType{Kind: "dense"}
	} // end of the presence check
	// Read the number.
	n, err := strconv.Atoi(text)
	// An unreadable number is not guessed about.
	if err != nil || n < 0 {
		// Not known.
		return modelType{}
	} // end of the number check
	// Zero experts is a dense model.
	if n == 0 {
		// Dense.
		return modelType{Kind: "dense"}
	} // end of the zero check
	// A mixture of experts.
	return modelType{Kind: "moe"}
} // end of parseModelType

// typeCache keeps the types already read, so a repeated search does not ask the website again.
var typeCache = struct {
	// mu guards the map.
	mu sync.Mutex
	// byPage is keyed by the full website address of the version.
	byPage map[string]cachedType
}{byPage: map[string]cachedType{}} // end of typeCache

// cachedType is one saved answer with the time it was read.
type cachedType struct {
	// t is the type read.
	t modelType
	// at is when it was read.
	at time.Time
} // end of cachedType

// fetchModelType reads the version page, follows its model file link and reads the type; any failure gives "not known".
func fetchModelType(ctx context.Context, tag string) modelType {
	// The path of the version page.
	path := "/library/" + tag
	// The key includes the site address, so tests with a fake site do not share answers.
	key := ollamaSite + path
	// Look for a saved answer.
	typeCache.mu.Lock()
	// The saved one.
	c, ok := typeCache.byPage[key]
	// Let go before any network use.
	typeCache.mu.Unlock()
	// A young enough answer is reused.
	if ok && time.Since(c.at) < findCacheTTL {
		// Reuse it.
		return c.t
	} // end of the cache check
	// Read the version page.
	page, err := fetchSitePage(ctx, path)
	// A failure.
	if err != nil {
		// Not known.
		return modelType{}
	} // end of the page check
	// The link to the model file's details.
	link := modelFileLink.FindStringSubmatch(page)
	// No link, or a link to some other model.
	if link == nil || !strings.HasPrefix(link[1], path+"/blobs/") {
		// Not known.
		return modelType{}
	} // end of the link check
	// Read the detail page.
	detail, err := fetchSitePage(ctx, link[1])
	// A failure.
	if err != nil {
		// Not known.
		return modelType{}
	} // end of the detail check
	// Read the type.
	t := parseModelType(detail)
	// Only real answers are saved.
	if t.Kind != "" {
		// Take the lock.
		typeCache.mu.Lock()
		// Save it.
		typeCache.byPage[key] = cachedType{t: t, at: time.Now()}
		// Let go.
		typeCache.mu.Unlock()
	} // end of the save check
	// Hand it back.
	return t
} // end of fetchModelType

// sizeTags picks the tags to check: the plain size tags, smallest first, or "latest" when a model has none; skipped counts sizes over the limit.
func sizeTags(tags []siteTag) (picked []string, skipped int) {
	// The plain size tags and the "latest" tag.
	var sizes []string
	// The fallback.
	latest := ""
	// Each version.
	for _, t := range tags {
		// Cloud versions do not run here.
		if isCloudTag(t.Tag) {
			// Next.
			continue
		} // end of the cloud check
		// The part after the colon.
		_, part, found := strings.Cut(t.Tag, ":")
		// A tag without a colon has no size.
		if !found {
			// Next.
			continue
		} // end of the colon check
		// Sort it.
		switch {
		// A plain size.
		case sizeLabel.MatchString(strings.ToLower(part)):
			// Keep it.
			sizes = append(sizes, t.Tag)
		// The default version.
		case part == "latest":
			// Remember it.
			latest = t.Tag
		} // end of the tag switch
	} // end of the versions
	// No plain size: use the default version.
	if len(sizes) == 0 && latest != "" {
		// Just that one.
		return []string{latest}, 0
	} // end of the fallback
	// Smallest first.
	sort.SliceStable(sizes, func(i, j int) bool {
		// The sizes in billions.
		a, _ := paramsBillions(sizeName(sizes[i]))
		// The other one.
		b, _ := paramsBillions(sizeName(sizes[j]))
		// Smaller first.
		return a < b
	}) // end of the sort
	// Over the limit: keep the smallest and the largest.
	if len(sizes) > maxTypeSizes {
		// How many are left out.
		skipped = len(sizes) - maxTypeSizes
		// Join the two ends.
		sizes = append(append([]string{}, sizes[:maxTypeSizes/2]...), sizes[len(sizes)-maxTypeSizes/2:]...)
	} // end of the limit check
	// The tags to check.
	return sizes, skipped
} // end of sizeTags

// sizeName is the part of a tag after the colon.
func sizeName(tag string) string {
	// Cut at the colon.
	_, part, _ := strings.Cut(tag, ":")
	// The size.
	return part
} // end of sizeName

// addModelTypes reads the type of each size of one model and writes it on the result, its versions and its size table.
func addModelTypes(ctx context.Context, r *resultView, tags []siteTag) {
	// The tags to check.
	picked, skipped := sizeTags(tags)
	// What was read, by full tag.
	byTag := map[string]modelType{}
	// One size at a time; several models are already read side by side.
	for _, tag := range picked {
		// Read it.
		t := fetchModelType(ctx, tag)
		// Keep it for the versions.
		byTag[tag] = t
		// And for the line under the model.
		r.Types = append(r.Types, sizeType{Size: sizeName(tag), Type: t})
	} // end of the sizes
	// Sizes not checked.
	r.TypesSkipped = skipped
	// The labels next to the model name.
	r.TypeBadges = typeBadges(r.Types, skipped)
	// The "latest" version is not a size, so it is read for its own line when it is listed.
	for _, list := range [][]versionView{r.Versions, r.SizeRows} {
		// Each listed version.
		for _, v := range list {
			// Only "latest", and only once.
			if _, done := byTag[v.Tag]; !done && strings.HasSuffix(v.Tag, ":latest") {
				// Read it.
				byTag[v.Tag] = fetchModelType(ctx, v.Tag)
			} // end of the latest check
		} // end of the versions
	} // end of the lists
	// Mark exactly the versions that were checked.
	for i := range r.Versions {
		// Not checked stays empty.
		r.Versions[i].Type = byTag[r.Versions[i].Tag]
	} // end of the versions
	// The same for the size table.
	for i := range r.SizeRows {
		// Not checked stays empty.
		r.SizeRows[i].Type = byTag[r.SizeRows[i].Tag]
	} // end of the rows
} // end of addModelTypes
