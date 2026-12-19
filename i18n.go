// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// embed stores the language files inside the executable (requirement T3: nothing to install).
	"embed"
	// encoding/json reads the language files.
	"encoding/json"
	// fmt fills the numbers and names into a translated sentence.
	"fmt"
	// html/template makes the flag pictures safe to place in a page and provides the function table type.
	"html/template"
	// net/http provides cookies, redirects and status codes.
	"net/http"
	// strings checks the "back" address.
	"strings"
) // end of imports

// localeFiles holds the language files (locales/en.json, locales/de.json, locales/fr.json) inside the executable.
//
//go:embed locales/*.json
var localeFiles embed.FS

// langbarTemplateText is the shared language switch for the pages other than the main page; the page templates append it to their own text.
//
//go:embed web/langbar.html
var langbarTemplateText string

// langBar is what the shared language switch needs: the language in use, the page token and the page to return to after a choice.
type langBar struct {
	// Lang is the language in use.
	Lang string
	// Token is the page token of this monitor.
	Token string
	// Back is the page to return to (one of backPaths).
	Back string
} // end of langBar

// langCookieName is the name of the cookie that remembers the chosen language in this browser (it holds only en, de or fr).
const langCookieName = "occ_lang"

// langCookieMaxAge keeps the choice for one year, in seconds.
const langCookieMaxAge = 365 * 24 * 60 * 60

// defaultLang is the language used when nothing was chosen: English (the decision of 9 December 2026).
const defaultLang = "en"

// langInfo describes one language that the program offers.
type langInfo struct {
	// Code is the short code used in the cookie, the form and the language files (ISO 639-1).
	Code string
	// Name is the language written in itself, shown in the help bubble of its flag.
	Name string
} // end of langInfo

// supportedLangs lists the languages in the order their flags are shown in the header.
var supportedLangs = []langInfo{
	// English is the default.
	{Code: "en", Name: "English"},
	// German.
	{Code: "de", Name: "Deutsch"},
	// French.
	{Code: "fr", Name: "Français"},
} // end of supportedLangs

// catalogue holds every translated text: language code, then key, then text. It is filled once at start-up.
var catalogue = loadCatalogue()

// loadCatalogue reads the three language files; a broken file stops the program at start-up (like template.Must), which a test catches first.
func loadCatalogue() map[string]map[string]string {
	// The result: one map per language.
	out := map[string]map[string]string{}
	// Read each supported language.
	for _, l := range supportedLangs {
		// Read the embedded file of this language.
		raw, err := localeFiles.ReadFile("locales/" + l.Code + ".json")
		// A missing file is a build mistake.
		if err != nil {
			// Stop with a clear message.
			panic("i18n: missing language file for " + l.Code + ": " + err.Error())
		} // end of the read check
		// The file is one flat object: key to text.
		m := map[string]string{}
		// Decode it.
		if err := json.Unmarshal(raw, &m); err != nil {
			// Stop with a clear message.
			panic("i18n: broken language file for " + l.Code + ": " + err.Error())
		} // end of the decode check
		// Keep it.
		out[l.Code] = m
	} // end of the language loop
	// Hand back the catalogue.
	return out
} // end of loadCatalogue

// validLang says whether code is one of the offered languages.
func validLang(code string) bool {
	// Compare with each offered language.
	for _, l := range supportedLangs {
		// A match.
		if l.Code == code {
			// Known.
			return true
		} // end of the match check
	} // end of the loop
	// Not offered.
	return false
} // end of validLang

// langFromRequest reads the saved language from the cookie; a missing or unknown value gives English, so a changed cookie can never put other text into the page.
func langFromRequest(r *http.Request) string {
	// Read the cookie; an error means it is not there.
	c, err := r.Cookie(langCookieName)
	// No cookie: the default.
	if err != nil {
		// English.
		return defaultLang
	} // end of the cookie check
	// Only the offered codes are accepted.
	if validLang(c.Value) {
		// A valid choice.
		return c.Value
	} // end of the value check
	// Anything else is ignored.
	return defaultLang
} // end of langFromRequest

// tr returns the text for key in language lang; if the language lacks it the English text is used, and if English lacks it too the key itself is shown, so a missing text is easy to see.
func tr(lang, key string) string {
	// The chosen language first.
	if s, ok := catalogue[lang][key]; ok && s != "" {
		// Found.
		return s
	} // end of the chosen language
	// Fall back to English.
	if s, ok := catalogue[defaultLang][key]; ok {
		// Found in English.
		return s
	} // end of the English fallback
	// Nothing: show the key so the gap is visible.
	return key
} // end of tr

// trf is tr with values filled into the text (the texts use %v); the page templates use trfH, which also escapes the values.
func trf(lang, key string, args ...any) string {
	// Fill the values into the translated sentence.
	return fmt.Sprintf(tr(lang, key), args...)
} // end of trf

// htmlEscaper escapes the four characters that matter in text and in double-quoted attributes; the apostrophe is left alone, so the English page stays byte for byte what it was.
var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;")

// trH is tr for page templates: the text is escaped here, so the template engine does not turn an apostrophe into &#39;.
func trH(lang, key string) template.HTML {
	// Escape the developer-written text.
	return template.HTML(htmlEscaper.Replace(tr(lang, key)))
} // end of trH

// trfH is trf for page templates: the values (for example model names) are escaped before they are filled in, so they can never add markup.
func trfH(lang, key string, args ...any) template.HTML {
	// Escape every value as text.
	safe := make([]any, len(args))
	// Convert and escape each.
	for i, a := range args {
		// Any value is shown as its plain text.
		safe[i] = htmlEscaper.Replace(fmt.Sprint(a))
	} // end of the loop
	// Fill the escaped values into the escaped sentence.
	return template.HTML(fmt.Sprintf(htmlEscaper.Replace(tr(lang, key)), safe...))
} // end of trfH

// tpH is tp for page templates (escaped like trH).
func tpH(lang, english string) template.HTML {
	// Escape the translated or English phrase.
	return template.HTML(htmlEscaper.Replace(tp(lang, english)))
} // end of tpH

// flagSVG draws the flag of a language as a small inline picture; it uses only drawing attributes, so the strict Content Security Policy (no inline styles, no outside pictures) allows it.
func flagSVG(code string) template.HTML {
	// Each flag is 3:2 and is decoration; the button around it carries the text.
	const open = `<svg class="flag" viewBox="0 0 30 20" width="24" height="16" aria-hidden="true" focusable="false">`
	// Choose the flag.
	switch code {
	// German: three horizontal stripes, black, red, gold.
	case "de":
		// Black, red and gold bands.
		return template.HTML(open + `<rect width="30" height="20" fill="#000"/><rect y="6.67" width="30" height="6.67" fill="#D00"/><rect y="13.33" width="30" height="6.67" fill="#FFCE00"/></svg>`)
	// French: three vertical stripes, blue, white, red.
	case "fr":
		// Blue, white and red bands.
		return template.HTML(open + `<rect width="10" height="20" fill="#002395"/><rect x="10" width="10" height="20" fill="#fff"/><rect x="20" width="10" height="20" fill="#ED2939"/></svg>`)
	// English: the Union Jack (the flag of the United Kingdom), the usual sign for English.
	default:
		// Blue field, white and red diagonals, white and red cross.
		return template.HTML(open + `<rect width="30" height="20" fill="#012169"/><path d="M0,0 L30,20 M30,0 L0,20" stroke="#fff" stroke-width="4"/><path d="M0,0 L30,20 M30,0 L0,20" stroke="#C8102E" stroke-width="1.6"/><path d="M15,0 V20 M0,10 H30" stroke="#fff" stroke-width="6.5"/><path d="M15,0 V20 M0,10 H30" stroke="#C8102E" stroke-width="4"/></svg>`)
	} // end of the flag choice
} // end of flagSVG

// i18nFuncs is the function table that the page templates use: {{t .Lang "key"}}, {{tf .Lang "key" value}}, {{flag "de"}}.
var i18nFuncs = template.FuncMap{
	// t gives a translated text.
	"t": trH,
	// tf gives a translated text with values filled in.
	"tf": trfH,
	// flag gives the picture of a flag.
	"flag": flagSVG,
	// tp gives the translation of an English phrase (used for headings that Go code also uses).
	"tp": tpH,
	// langs gives the list of offered languages, for the switch in the header.
	"langs": func() []langInfo { return supportedLangs },
	// src gives the source of a model name in the chosen language: {{src .Lang .Model}}.
	"src": sourceFor,
	// tagsof bundles the tags with the source for the "tags" part of the main page.
	"tagsof": tagsOf,
	// nosrc is the empty source.
	"nosrc": noSource,
	// lbar builds the argument of the shared language switch.
	"lbar": func(lang, token, back string) langBar { return langBar{Lang: lang, Token: token, Back: back} },
} // end of i18nFuncs

// backPaths lists the pages the language switch may return to; anything else goes to the main page, so the form can never be used to bounce a person to another address.
var backPaths = map[string]bool{
	// The main page.
	"/": true,
	// The About page.
	"/about": true,
	// The Help page.
	"/help": true,
	// The Settings page.
	"/settings": true,
	// The Find LLM page.
	"/findllm": true,
	// The System check page.
	"/systemcheck": true,
} // end of backPaths

// safeBack turns the "back" field of the form into a safe local address.
func safeBack(raw string) string {
	// Only a known page is accepted; the address carries no query, so nothing is carried over.
	if backPaths[strings.TrimSpace(raw)] {
		// A known page.
		return strings.TrimSpace(raw)
	} // end of the check
	// Otherwise the main page.
	return "/"
} // end of safeBack

// langHandler handles the POST that a language flag sends: it checks where the request came from, checks the page token, saves the choice in a cookie and goes back to the page the person was on.
func langHandler(token string) http.HandlerFunc {
	// Return the handler function.
	return func(w http.ResponseWriter, r *http.Request) {
		// The form is tiny; refuse anything larger than 1 KB.
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		// Only a form on this very page may send this request.
		if !sameOrigin(r) {
			// Refuse.
			http.Error(w, "request did not come from this page", http.StatusForbidden)
			// Stop here.
			return
		} // end of the origin check
		// Read the form fields.
		if err := r.ParseForm(); err != nil {
			// A broken or too large form.
			http.Error(w, "bad form", http.StatusBadRequest)
			// Stop here.
			return
		} // end of the form check
		// The token proves the form came from a page this monitor made.
		if !tokenValid(token, r.PostFormValue("token")) {
			// Refuse.
			http.Error(w, "bad token", http.StatusForbidden)
			// Stop here.
			return
		} // end of the token check
		// The wanted language must be one of the offered ones.
		choice := r.PostFormValue("lang")
		// Refuse anything else.
		if !validLang(choice) {
			// A mistake.
			http.Error(w, "unknown language", http.StatusBadRequest)
			// Stop here.
			return
		} // end of the language check
		// Save it for one year; HttpOnly keeps it from page scripts, SameSite=Strict keeps it from other sites.
		http.SetCookie(w, &http.Cookie{Name: langCookieName, Value: choice, Path: "/", MaxAge: langCookieMaxAge, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		// Go back to where the person was (303 makes the browser use GET, so a reload does not send the form again).
		http.Redirect(w, r, safeBack(r.PostFormValue("back")), http.StatusSeeOther)
	} // end of the handler
} // end of langHandler
