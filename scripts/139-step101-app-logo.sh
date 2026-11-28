#!/usr/bin/env bash
# Script 139 (the program's own logo): the wide LLMsControlDock logo becomes the main heading of the monitor page (on a light plate, so it reads in the dark theme too) and sits above the heading on the About and Help pages. New files: web/logo.png (908 by 96 pixels, 45 KB, embedded in the program) and logo_test.go (four tests). Changed: about.go (embed), web.go (route /logo.png), web/index.html, web/about.html, web/help.html, web/app.css. The version stays 0.34.0 until the release script.
# Run it on a NEW branch, never on main: cd ~/LLMsControlDock-2 && git switch main && git pull && git switch -c feature/app-logo && bash scripts/139-step101-app-logo.sh
#
# Stop at the first error, on an unset variable, or on a failed step inside a pipe.
set -euo pipefail

# Count of passed checks.
PASS=0
# pass prints one PASS line and counts it.
pass() { echo "PASS  $1"; PASS=$((PASS + 1)); }
# fail prints one FAIL line and stops the script at once.
fail() { echo "FAIL  $1"; echo "Result: $PASS passed, 1 failed"; exit 1; }
# sha prints the sha256 of one file.
sha() { sha256sum "$1" | cut -d' ' -f1; }

# The files this script changes, with the sha256 each must have BEFORE the change (as on main at 5b22f80).
declare -A BEFORE=(
  [about.go]="2801e8e9e1c23459a6625f195bb5c9c6fbaaaecb8c4863144f08daacada43800"
  [web.go]="4baabafbf27e87f716a63c9cda53e79508c1275e53b43aad4faef2be7ae67ffd"
  [web/about.html]="3c158e54bac80bb023f63e38bdace8a2aa332709a3ef2263256c7497d77f182c"
  [web/app.css]="7686d68b38e797bf2f37d3f5fce5e76c5f29dee9f0bfc69bb3e7caedb4d604a9"
  [web/help.html]="47bde9010484fb8860bd2842ef397e1ad8664652c6951f40a9b675464d7af4eb"
  [web/index.html]="5a68852630bd637f60acd78be864393e734295bb0c45bc1e50bbe2fa42ef7ccf"
)
# The files this script leaves behind, with the sha256 each must have AFTER the change (the two new files included).
declare -A AFTER=(
  [about.go]="b4f01aa2403048e1a75cd276e3e5bae209024cb6ed3805c08c3b0015b84585dc"
  [web.go]="9aa77d5de74d4beebf22aad25ffc7865f6626ccf48d3d167af8eabf33a0db604"
  [web/about.html]="f54d353faeea231d59363e64aa27007c1fbcb15113b1cdebecf133bbfefea2a4"
  [web/app.css]="96513e2fb3c4801df1636474ad0398405418c13755c23b744f18862139584fa0"
  [web/help.html]="5ceb5029e8330eda5c7ace0b6a03b3d374f3c8248c7376442186352c39c1ed28"
  [web/index.html]="eb79500e6a8d0afa2feeebb8deec7db59c86df122f4e7c2d5ba58f44d2dbd97e"
  [web/logo.png]="0c50ace8b0e76ffbd2b3d13344f7ed92b1de62ed3e5efab017ea66d58efe2a57"
  [logo_test.go]="9d10df3c3bdfac2d26a79d0d3c62e45f3c4371d5de12b02a7a0e5875438fabbb"
)
# The two new files; neither may exist yet.
NEWFILES="web/logo.png logo_test.go"

# Go to the top folder of the git project this script was started in.
cd "$(git rev-parse --show-toplevel)"
# The project must be the right one.
[ -f main.go ] && [ -f go.mod ] || fail "this is not the project folder (main.go or go.mod missing)"
# Say where we are.
echo "Project folder: $(pwd)"

# The branch we are on.
BRANCH="$(git rev-parse --abbrev-ref HEAD)"
# Never change main directly.
[ "$BRANCH" != "main" ] || fail "you are on main; create the branch first: git switch -c feature/app-logo"
# Report the branch.
pass "on branch $BRANCH (not main)"

# Refuse to run twice: the new files are the sign.
for f in $NEWFILES; do [ ! -e "$f" ] || fail "$f already exists: this script was already applied"; done
# Report it.
pass "this change is not applied yet"

# Every file to change must be exactly the version the patch was made against.
for f in "${!BEFORE[@]}"; do [ "$(sha "$f")" = "${BEFORE[$f]}" ] || fail "$f is not the expected version (sha256 differs); tell Claude which state you are in"; done
# Report it.
pass "all ${#BEFORE[@]} files to change are the expected versions"

# The temporary file for the patch.
PATCH_FILE="$(mktemp)"
# Remove the temporary file at the end, whatever happens.
trap 'rm -f "$PATCH_FILE"' EXIT
# Write the embedded patch into the temporary file; the quoted marker stops the shell from changing anything inside.
cat > "$PATCH_FILE" <<'OCC_PATCH_139_END'
diff --git a/about.go b/about.go
index 83a0b2d..beb3ac5 100644
--- a/about.go
+++ b/about.go
@@ -97,6 +97,11 @@ var companyServices = []companyService{
 //go:embed web/termgate-logo.png
 var companyLogo []byte
 
+// appLogo is the program's own wide logo (908 by 96 pixels, shown at 454 by 48 so it stays sharp), stored inside the executable so nothing is downloaded from another site.
+//
+//go:embed web/logo.png
+var appLogo []byte
+
 // readBuildInfo reads the facts the Go tool recorded in the program; a test replaces it.
 var readBuildInfo = debug.ReadBuildInfo
 
diff --git a/logo_test.go b/logo_test.go
new file mode 100644
index 0000000..51cc3ac
--- /dev/null
+++ b/logo_test.go
@@ -0,0 +1,134 @@
+package main
+
+// The imports this test file needs.
+import (
+	// bytes turns the picture text into something the PNG reader can read.
+	"bytes"
+	// image/png decodes the picture, so a damaged file fails the test.
+	"image/png"
+	// net/http provides the method and status names.
+	"net/http"
+	// strings searches the pages.
+	"strings"
+	// testing is Go's test framework.
+	"testing"
+)
+
+// TestAppLogoIsServedAsAValidPNG checks the logo route sends a decodable PNG of the expected size, and only on GET.
+func TestAppLogoIsServedAsAValidPNG(t *testing.T) {
+	// Build the rig.
+	rig := newThemeRig(t)
+	// Fetch the logo.
+	status, header, body := get(t, rig.h, http.MethodGet, "/logo.png")
+	// It must be a PNG.
+	if status != http.StatusOK || header.Get("Content-Type") != "image/png" {
+		// Stop the test.
+		t.Fatalf("status %d, type %q", status, header.Get("Content-Type"))
+	} // end of the status check
+	// Decode it: a damaged or wrong file fails here.
+	img, err := png.Decode(bytes.NewReader([]byte(body)))
+	// A failure means the file is not a PNG.
+	if err != nil {
+		// Stop the test.
+		t.Fatalf("the logo is not a valid PNG: %v", err)
+	} // end of the decode check
+	// The size the pages expect (twice the displayed size of 454 by 48, so it stays sharp).
+	if b := img.Bounds(); b.Dx() != 908 || b.Dy() != 96 {
+		// Report the problem.
+		t.Errorf("logo is %dx%d, want 908x96", b.Dx(), b.Dy())
+	} // end of the size check
+	// The logo must stay light on the wire.
+	if len(body) > 60*1024 {
+		// Report the problem.
+		t.Errorf("logo is %d bytes, want at most 60 KB", len(body))
+	} // end of the weight check
+	// Only GET is allowed.
+	if status, _, _ := get(t, rig.h, http.MethodPost, "/logo.png"); status != http.StatusMethodNotAllowed {
+		// Report the problem.
+		t.Errorf("POST /logo.png = %d, want 405", status)
+	} // end of the method check
+} // end of TestAppLogoIsServedAsAValidPNG
+
+// TestAppLogoIsTheMainHeading checks the main page heading is the logo, with the program name as its text alternative.
+func TestAppLogoIsTheMainHeading(t *testing.T) {
+	// Build the rig.
+	rig := newThemeRig(t)
+	// The main page.
+	_, _, main := get(t, rig.h, http.MethodGet, "/")
+	// The heading is the logo on its plate, and screen readers still hear the name.
+	want := `<h1 class="logoh1"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt="LLMsControlDock"></span></h1>`
+	// Look for it.
+	if !strings.Contains(main, want) {
+		// Report the problem.
+		t.Errorf("the main heading is not the logo; want %s", want)
+	} // end of the heading check
+	// The old text heading must be gone, so there is only one main heading.
+	if strings.Contains(main, "<h1>LLMsControlDock</h1>") {
+		// Report the problem.
+		t.Errorf("the old text heading is still on the main page")
+	} // end of the old heading check
+	// There must be exactly one main heading.
+	if n := strings.Count(main, "<h1"); n != 1 {
+		// Report the problem.
+		t.Errorf("the main page has %d h1 headings, want 1", n)
+	} // end of the count check
+	// The small icon stays: it is the browser tab and desktop icon too.
+	if !strings.Contains(main, `<img class="appicon" src="/icon.png" width="44" height="44" alt="">`) {
+		// Report the problem.
+		t.Errorf("the small icon is missing from the main page header")
+	} // end of the icon check
+} // end of TestAppLogoIsTheMainHeading
+
+// TestAppLogoSitsAboveTheHeadingOnAboutAndHelp checks both pages show the logo as decoration above their own heading.
+func TestAppLogoSitsAboveTheHeadingOnAboutAndHelp(t *testing.T) {
+	// Build the rig.
+	rig := newThemeRig(t)
+	// The pages and the heading each one keeps.
+	for path, heading := range map[string]string{"/about": "<h1>About LLMsControlDock</h1>", "/help": "<h1>Help</h1>"} {
+		// Fetch the page.
+		status, _, body := get(t, rig.h, http.MethodGet, path)
+		// The page must exist.
+		if status != http.StatusOK {
+			// Report the problem and go on with the next page.
+			t.Errorf("%s: status %d", path, status)
+			// Next page.
+			continue
+		} // end of the status check
+		// The logo block: decoration, so its text alternative is empty.
+		logo := `<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt=""></span></div>`
+		// Where the logo block and the heading are.
+		i, j := strings.Index(body, logo), strings.Index(body, heading)
+		// Both must be there, the logo first.
+		if i < 0 || j < 0 || i > j {
+			// Report the problem.
+			t.Errorf("%s: logo block at %d, heading at %d; want the logo before the heading", path, i, j)
+		} // end of the order check
+	} // end of the loop over the pages
+} // end of TestAppLogoSitsAboveTheHeadingOnAboutAndHelp
+
+// TestLogoPlateIsLightInBothThemes checks the plate has a fixed light colour, because the word "Control" in the logo is dark navy.
+func TestLogoPlateIsLightInBothThemes(t *testing.T) {
+	// Build the rig.
+	rig := newThemeRig(t)
+	// Fetch the stylesheet.
+	_, _, css := get(t, rig.h, http.MethodGet, "/app.css")
+	// Find the rule of the plate.
+	start := strings.Index(css, ".logoplate {")
+	// The rule must exist.
+	if start < 0 {
+		// Stop the test.
+		t.Fatalf("the .logoplate rule is missing from the stylesheet")
+	} // end of the rule check
+	// Cut out the rule up to its closing brace.
+	rule := css[start : start+strings.Index(css[start:], "}")]
+	// The plate colour is a fixed white, not a theme colour that turns dark.
+	if !strings.Contains(rule, "background: #ffffff;") {
+		// Report the problem.
+		t.Errorf("the logo plate is not a fixed white:\n%s", rule)
+	} // end of the colour check
+	// No theme variable may decide the plate colour.
+	if strings.Contains(rule, "var(--") {
+		// Report the problem.
+		t.Errorf("the logo plate uses a theme colour, so it would turn dark in the dark theme:\n%s", rule)
+	} // end of the variable check
+} // end of TestLogoPlateIsLightInBothThemes
diff --git a/web.go b/web.go
index f9cc9d1..c08aafe 100644
--- a/web.go
+++ b/web.go
@@ -477,6 +477,13 @@ func newWebHandlerWith(addr ollamaAddress, timeout time.Duration, mon *monitor)
 		// Send it.
 		w.Write(companyLogo)
 	}) // end of the logo route
+	// Route: a GET request for "/logo.png" sends the program's own wide logo.
+	mux.HandleFunc("GET /logo.png", func(w http.ResponseWriter, r *http.Request) {
+		// Tell the browser this is a PNG image.
+		w.Header().Set("Content-Type", "image/png")
+		// Send it.
+		w.Write(appLogo)
+	}) // end of the program logo route
 	// Wrap the router so every reply carries the safety headers.
 	return secureHeaders(mux)
 } // end of newWebHandler
diff --git a/web/about.html b/web/about.html
index 0e28668..1d1159f 100644
--- a/web/about.html
+++ b/web/about.html
@@ -19,6 +19,8 @@
 <section class="panel aboutcard">
 {{/* The back arrow in the top right corner of this box: a round link to the monitor; its words are in its tooltip and in its accessible name. It only follows a link and changes nothing. */}}
 <span class="tipbox backtop"><a class="backcircle" href="/" aria-label="Back to the monitor" aria-describedby="tipback"><svg class="ico" viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" focusable="false" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 12H5"/><path d="M11 6l-6 6 6 6"/></svg></a><span class="tip tip-icon" role="tooltip" id="tipback">Back to the monitor</span></span>
+{{/* The program's logo on a light plate; decoration here, because the heading below names the page. */}}
+<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt=""></span></div>
 {{/* The name of the program. */}}
 <h1>About LLMsControlDock</h1>
 {{/* One line that says what it is. */}}
diff --git a/web/app.css b/web/app.css
index 6b15a43..f4746c6 100644
--- a/web/app.css
+++ b/web/app.css
@@ -3214,3 +3214,45 @@ button.helpclose[hidden] {
   /* Really hidden, even though the circle sets its own display. */
   display: none;
 } /* end of rule */
+
+/* The plate behind the wide logo: always light, in both themes, because the word "Control" in the logo is dark navy. */
+.logoplate {
+  /* Only as big as the picture. */
+  display: inline-block;
+  /* A light plate in light and dark theme alike. */
+  background: #ffffff;
+  /* A thin outline so the plate shows on a light page too. */
+  border: 1px solid #c9ced6;
+  /* Softly rounded, like the boxes. */
+  border-radius: 0.6rem;
+  /* A little air around the logo. */
+  padding: 0.3rem 0.7rem;
+  /* The picture sits level inside, with no gap below it. */
+  line-height: 0;
+  /* Never wider than the window. */
+  max-width: 100%;
+} /* end of rule */
+
+/* The wide logo: it keeps its shape and shrinks in a narrow window. */
+.applogo {
+  /* The picture keeps its shape. */
+  height: auto;
+  /* Never wider than its plate. */
+  max-width: 100%;
+  /* No gap below a picture inside a line. */
+  vertical-align: top;
+} /* end of rule */
+
+/* The logo as the main heading: no extra space around it, and no heading margin. */
+.logoh1 {
+  /* The plate gives the air. */
+  margin: 0;
+  /* The line height of the heading must not add a gap. */
+  line-height: 0;
+} /* end of rule */
+
+/* The logo block above the heading on the About and Help pages. */
+.pagelogo {
+  /* A little space before the heading. */
+  margin-bottom: 0.9rem;
+} /* end of rule */
diff --git a/web/help.html b/web/help.html
index 23ef9d8..f904c02 100644
--- a/web/help.html
+++ b/web/help.html
@@ -19,6 +19,8 @@
 <section class="panel helpcard">
 {{/* The back arrow in the top right corner of this box. */}}
 <span class="tipbox backtop"><a class="backcircle" href="/" aria-label="Back to the monitor" aria-describedby="tipback"><svg class="ico" viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" focusable="false" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 12H5"/><path d="M11 6l-6 6 6 6"/></svg></a><span class="tip tip-icon" role="tooltip" id="tipback">Back to the monitor</span></span>
+{{/* The program's logo on a light plate; decoration here, because the heading below names the page. */}}
+<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt=""></span></div>
 {{/* The name of the page. */}}
 <h1>Help</h1>
 {{/* What the page is. */}}
diff --git a/web/index.html b/web/index.html
index e25c6eb..601b96a 100644
--- a/web/index.html
+++ b/web/index.html
@@ -50,8 +50,8 @@
 <div class="brandrow">
 {{/* The program's icon; it is decoration, so its text alternative is empty. */}}
 <img class="appicon" src="/icon.png" width="44" height="44" alt="">
-{{/* The main heading. */}}
-<h1>LLMsControlDock</h1>
+{{/* The main heading: the logo on a light plate; its text alternative is the program name, so screen readers still hear the heading. */}}
+<h1 class="logoh1"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt="LLMsControlDock"></span></h1>
 {{/* End of the icon and heading. */}}
 </div>
 {{/* A quiet line under the title: who is behind the program, with a link that opens in a new window. */}}
diff --git a/web/logo.png b/web/logo.png
new file mode 100644
index 0000000000000000000000000000000000000000..a20a0d03ee8428d78487fe07620b3cd5284f509b
GIT binary patch
literal 45400
zcmd3t<8vim@aAtO$;7s8+nCt4ZQIGjwr$(Cbz@^PnHV=Vw!XjJt^F7F-FbEDsjjZ>
z{ye8ol#+rZ0xT{p002OcmJ(9|0Kj7b0DuwnPXGX*QTj0s05lOvi~Umb+Pc*D^wS$#
z74SUnyXvt?KiZ4q>oj%}FE-^BBNdhsLDfOkdCLfuk|9Y9Wrv0kAznd_GRdall)9F`
z?t7-Kk=5Ow{ruX{C&LHdO4B0-C5C;N*?R8#vUy&29qA2*Bj9n`Z8RE>{Qq!x!4J9A
zHTu6&oNZn$XLtI!h)v!(w;C5cm|c6kllnmaPi^j<f~{nK0s`JQ95thbGi@KR>gR|7
zDW~1W;0gB+LlqSf3JMBpCMGI$%wp!-h$DcK0U|)Fr#(?tW>D<bu*ESC0gqEbdju1x
zv|!u70OUsJn;l9&PK_#<z%wPaX#|xc;Mt2>)0{OovwF%p)U(;ByEbmx-S^+Wm|QZu
zRJC{W-hGn7Zc<cDm@SPJmzIW3Z{HGz0c2!kI$K-S4p(BIU;tO$<D>59sx0brvuXy2
z&ZEoM#JRC2KKu=k6{q(j-wLC703~yCildVgThgVo>yzne88E=>>nko`8@L*dfL9@7
z;k;O_z8j_A@YZ+zyO!Zt&5z?}C@})7lCI|WXsI*VS3{<DYPlm*75-^wtn_Q(ClNX(
zChOm?A2KpB8;ln%&ZNp38k8~7(JQ%Qbc{emGa=H}8yfSd6>3ybnJR`Md3lDo4n=IX
zkKJb0baC-gyWvb`a)PcZzPHc*%Kfu@FX({Z*Cb;JW_VPS-l#Aq2bmJjLsS*7ilBmw
zl(d7H1z16vP&gHA07`1Kws0&1M(k*@d(oTHm3fA|1E4U$-RR%(v5L8QnV>qjCa2xT
zi%Cgw@h~+tbz`+g{lL%>Oz%y^KwqR1`A-^(h4BChQW0kK@zh((Ke;X8YnPk-Me7)v
zdMF?K`6IUgr>@C42J%AG*Vorv?!YVJf;hx|&lybz?^k5pdVjw?*BfpDsj`SnXlU_~
zPXE91r=@IP0ybvfc*!8R9&!vZF})@u?*d^Bjc+GcwvfoBCTPZv807dms$zd5%3P7~
zpvX=WgVjHmvkJR8qE&_^sjMgr;2hzP(Qxy)I<C{$*Q0#~Ef#Sl;)|QfdEt<7GBoGV
zvLKh9%KC$apQKxG%mhG{!G8j~22H!}gX?~rS>=EQl6BHDGtv;!YUkC|#gdvU;vez8
ztqmB`v1nti^DM_7*NeXb23$i)tXkP;ms{8TwOunZn|qrwk67fT$<0h+P%}B;=N7^t
z6DBaub8`svI;<r*Q0$j$JI3j2s*40WEw+N=E@GmiMI<%RH*n1HIPG%rCqz|DU0VWd
z$4&INH^>RX7cEZIVSgKmwmkXl{0)|_fa-8`WZrTupD!4o)b)u|p1l>e_MKOonoUgR
zXrU~^&>oIX!cawt4_4!rT2#`%bed_+0=A}Rq)VbbY5Ffc*VNXgzP`Tt(P~z1az82)
zAc+l{bDQ=cUM)5_WY+h_2Nh{o3}Yb2wrQzG<kR(>xHSU`yLk(~PkgasVzg7!QGo>m
z7C~-P;)o>8WfM7+hAYhSP`JZM0xi{RaePqRN_u+q3Qxz1<&`Il`doWg%tGWa865=c
zr*7SawOdCR7`EjAD;^9fsEH8L9prH#m*$oMT-XSs<QCCUS8dx&My%e&S^*4<nE6@Y
z#87hb;hP=|0QAfyl#!S7T&Cp87FrnJg}LU$ovZYi<gTu+O9ilMl|FRdaGhmUZm$FU
z3B#i0eI#0<*gtVL5DBIfFVXn6iapBD{&~4;7^m-xXtF<qyRybrT+{@~FvJ`&g3_L9
zVKK-KkyQ?suua1X9^h#a4%}s6qN>mYGKTni%!p^~$h~|L`d!>P^Yy#G#zQt`W^3!~
za-~Fiw7JNXUd3)mHHnw#Zzh<%x_48obM|8+i;<3i%qc0^Fovam5GPJtky~IIG!!f|
z#MM<--;F}EeF}b8T9N-CU36#&IV1wC!DGUU;u&SEsYF^)PFW!-8kntQ5W=SUogpC*
z<71K|(v~4o|IJH}wy#6t0&Oj+wU8|qSQG5pBo-7jT()dVbhodgm*4QQxecC`sKJ!b
zkY^2}zroRRrePZ6Yy1$QVfP(1YFN(O^}Fyaar+Y#I<k1&9Q8tgDa;*w6V!kC_W3D*
z-=r0Yd_|<8;jx4f?&9hS11KHgnKsp~4{zATFLD|UB2gI_PbZe7$`yZE6tH}m8|Nq8
z%2rbTo07vH$45^3rvTZfN-u&aP$g<s4y<kqxSJ|62~y2c<lib0<hr;Jdk_{E5923{
z_te(TA}19H)L6BWB)%yNH%z6???C?d2<XlulKg=V?`$?JmHhnaRk@0Pt{{dGMW5<V
z?QY~$PW=o0gvr2Dfq3Lz{f8l@`i}Q<e27-B3Aje>RxAVGb4~V^1Y+38D7;BfDKc^}
zu@o{23N?zrpHAQ5?4ni+0z)|XAbka>6Emnv&xCoGm7CxG^Y|Q{z#zfhdeB;z>S4Hj
zk7Y+|YwBFR&Nn5>DpeHOWo!w8U%Hh@6(a+~74#6AZ{B9m60VFj^pZVO0$Pv?ZZ`oL
zkBp2=WoxTiAhV;jL;5<;-4_y(GTalRWy2YX#V+G|kTAKFFf2?6IZvrH;s}Xe`0^2_
zK4ZfOc)>^rye2?9AHeJFl6W{3y8l4@=Y|ALQ10RA(y+r~om2LLR^Dd*x;zB#Fiq~(
zBZSqWs~tj5#|BE@u9R>|skTsyjA9r%*dz}=YLGHk^1InsM}vO6)p20-S^!nS(#A{%
zx{w0mh2Ksav*N)`0iAqIjd{A&H$jY=-gq*#Aqg)h>*o^{au~;jsv`%E1U3Rfu*da}
z>}*IisE1Qnu%@CU5l}zS@6mj}((CO^=;Y)?GTzi8ev#*bbG;wj%G;DTr3@bWJn`aB
zIi^Iyb!iqut0!}M-1oU64K1w-fZ6i)+?LmKx|<C*=E!khHO^B=FO~;RvxcAt$%Pvi
zBRthCJDeRMDri53oGn%eMd1sS*$4Sj$r*$lw1(T}F3+u{AK@*#W_{n);r`rf$7?&A
zIOwf9uE*)3^*zIw&+qf>ebMpdyMB;85oMM0Icn#ZorsEZwh5P>PdGX0GkWM@Mn@+R
z+n!O1j3P_IZF6?q9X?(lC+I3>e&>J1XLo2u9LnrMP3FR_cCxkFnD9wsp)W`V%xv6*
zw>TaREXo>MfJcTvL5oB%9t7Q}gfB-h_RlvPDm2trxSy}POPze7_4x4a?=qE0eug9X
zo`jPYX|Ao-`_@FBHtLg@jEvKWVYjJ>4HI+Y2Q5dnLYFKBjr>+^>ra5btqog-v6A2o
zMXAR&%9hkyS5<*rV;1xYClJFvxR0K!S#EtkpMf$N&6JHiZHtbE1+SZy;;r;lX7KX2
zAcSwBemK9FElMoCq#rylyol5e8o5MPH^#Hd!_WYzjRhaQ>hqdsutw3`r`Jvl7`_K(
z)b3P@7F9a&%AL7oJN4k-t`Jk@!tOqi&!UKUqsuJ^jTi?Bi?GFna3D|zx^fQOJ>d%!
zDtgKZIO+jqnXtc00`z-!np}3*PHLVBXazvMEl8WN0i5v?<`fWstLNA2NE(*cCd<9>
z<uf@NWhpV}Fw)MuWSYr`u70S(=HA|&b{<ZJZY(ocG=&kcii6XIPC@?%N8WSG2b8+l
z?T^Oj!Y-aj{kV7UulzDVl7}pn=kv+psRJ1++*^VFCQe?29w)Ek$`FQa`+yo+Z9r@!
zCuP(j6->ouqw%5Gys_EW3tis+2n~_Qmx-Zi_xiK660B3tFWYrC23;8c@f$~Que#=D
z70=od4H_`5)9v?hVd~^f_D=zEhmO!P-eX=tMO*ZO9J^R@(#IRNhGRLw``CSMf@Axc
zb-RiE0&h|Ex-E#H(uu3oEF45D0#D2pXKKO76kx(+=?MEDm(0;wmx=3;m&3z`8&@Xa
z3KmxE?Y{SnyQi7k^aI+WJORN&<L%h*?JLZg^((bNpBJI&16Q1?R7ja$k?i4W4cFc#
zHbYVXqBy)p<3qEIGl~#*0&TMq;hYfKWb#syUr{zFKT9p*cIBZO-FF!S%s=_MJq!65
zahZ8Q(?wW&yQ}Mu>1j0`LT$H$>HBDlj27i)Rdt_Y_8Z*Vp^M=Nej+{^);RROVR@$W
zlZM=u2RN3Bg1+X>mUU!;q(VZ5bu@IY?A!z$68k<-8!Z`$StvlgZEgx#r6{RBuA1{5
z1A#k2N1J%~mn*}9!ww;>(k$t>UIzd~-svvS&^{9F0X$D0<&FbX7#Yhe&~mT+C(@;)
zDo~)rw`Mbr(+*$sGR7D;{J|1x<H9{kE!UO=T0VS8p@QZL(qd$sWm*f3qPFgU9p4F0
z!K86#-48iIy>F7K&Rf=yw{Y<OkqvHuuXy6m1s0>BrifSq;7|O6kln_MVQ{14@3_OC
zWq<~#Og=;3Cn9z?j|$zxK&6eOELw+4p?{=Ii-nVP%j{X@jYp&kn_1E5MDaau`GNvH
zy+VOg-C*mxPqMaKJ#dp(F47GXkaajZ7pe#EA~XmiiB7KqX4oRZ)D}Y0c=q~yXZ@F)
z)_9yM2oGc80r=tIS@i&McR9g<C-<*ASx+6NI$u7jnS#fg>Q%ly@7E9{A1n-vDzUW4
z|L|<s3cMn|5OHCHI(T`{%!RwY#;2rMRT+im8hi7=>sJx*+rG(#!|G8de0w**Tn%p`
zj2<<~pw(}rpvQgcefbdBPjUVBy6<N1-;$JdApbyduDXO{{n&RI!1^EjahFY%1d~U}
zSq25un(=dgJNF+wez#QDb;m@w^VuKFLdr7!H>}$&S&f9tW83G-Ea3igN%DEuze199
zE%xu$N5Vf7u<M{b_!~VoB2O}pl-@V2B$Hp<E%JS6UWqJLno+xRqo$#8yeriAO|(X)
zH~^EdO_7Uu7@Cp4^&ff0F@0G<gut71v082ZZX4G${L1I>eNJW+Xz5XG(CU4#$YI}V
zG)9xatH{obUxvBdk=GcbA3W=AEAHHw1Ohd!B*)8p`M-LqT`RVGp%8J{ee;7SOk<XF
zb&v{Z>FCUrQL4me)`SS5&GtU}3_lp2w)pPjYUPN)q}x>gH~k*IAWII6#5Bg^3VD5Z
zyuGR~n*lEg71bFHJUZlY?Kc`>O5#-E&7@EQUOBEPS$4b^S5H)3awW61Yl=x#Vhr+<
zMi9OIowjoRy#0h3X@ohX35|}H(N<D2n$vFXX0K3vsuOxU+BXFObu28*-_ZJW2+Hcj
zkVS-LoXxgO^fsQz#D!!cqortwLxYgbs7mZN8jTMF0nr$8BnQr&qePg3Q4^R#4L-*Y
zFZY*_GyV1{68|SJ6trn~2p6K&?P|9H|IGH{U-0=HCa4i^f&|y0hMVvopZKD87@K{u
zoMGp*&HfXlK5uBS(dK&1MEEiTx5h`r$kNQ}uSCFnk^-Gbs(?(kh>e@0(^=my-2ov=
zi`hbNVGq`rX-rdAE5&ZX!2zXiub<*zXLDdg{iBZO7oiYo_W#%ihuqvbV#wrz2N*=@
zDBmaCT_m#rXt0a~LjAX3FTbgnYFUN#fw|m{f3lE}kQ&a;P5(ElDTp*dR&o$C2Ie%Q
z6fqX`ym66kxY`oaK%geZ2|8Z-axa4hOH7j~*U;I=uq9SjR%TXoj5agTySknpeR3d(
zJU~%d3;Of?q3e^+b3WiMt;6Et#PCze%;Kez><yy~St)vPVP*KhN$l}-OIqJ~(d%tf
zfGav8(6z$v_@Ds$+q-zf>!?cQ@F*}Ho9XLQ@Ni1#YvJXPX@Kk-RF5~xk)cpb0`AkC
zx@2Qzry)Q0OGAc$q_E<=MUj8ol;2hG4ERyHpQG4G)qWtbx^^=as8G<I@e=6EM4%XI
zg3>xF0zEEbW&H>{E&@G98mXl`+6p-b|KnG3P-%SI)YKwASVqE^#v{J`HnZsS?AcQT
z*U2nTNo(thOvm|D`}5OYs6fPGID(sA`r-wN+I+JghbK2~kLMd^5Rtlu1}uP=q6v>=
z<s)nc=$V2|=>5teAATDK=ZDS~gBnCjM@Pf*oIsPG1_@wf`24reAaEBUH(Tfu<U&UW
z1E{X4@xIz>(^FAddi&%>RWmS95EmEs**uq5yxh`7dl}g`)FAATb>V~YUvjpxLL?nI
zQC>ITl{N@i6!X>@xK1n;EjPCN@!(PC1qF^Ui~l1s)XBF>SA(<2R}s)>!m=vK#(It$
zGCtj=tIXoaQ>|gA!r>nG&y6>9<_wToq^JTY?#vXIo{|LSN4ovhc0QxxfBBb?LMqzT
zm8PbzKNl7j_Qox6lG4Ey9U~qP&|f(ZJRv1@|F`EiEI>m?m(tbMrKYW2byc)Wb-<&3
z;;O8C!SOK#tg5V(s?hbmlin{XEhTU3b6eTj*xA`(x-=MunPG&5zg{7tlwPYNWCB~L
zHMS1RZ11GN{8ugo2UW*xLQ5GLiNEwq;Vg(a*y5{!C-y8+!X$X&0268cyXQP-d4!L<
z1q27|f8NtRIyy48C`WtE{l>cTSK$#j_%0IgWfKxAkOeT>ORi=k<S=h>uZ}v(p;cC)
z6>*h|27ZR;SnwM><pc)@kE0{7hv4KU-P)U8`G{%OF5PsFVHM%0Wr>@cm;G03WuhJy
zDO;+mH%eBrz>47$k_juO?6gFnMP=*Mv}{!+%P<h&7Lli|eagBV!NQ{A?S*A!WfS}i
zYK$MQD3i?1>7%2i=5%|X@CX|~JNqAhK^n5mb}xMnl^*<LBoM_caOvi^7+ASs+x;G4
zmrFFrX)3*|JNN<SC;i#4nue?alDd1gTkozt?o;#lxhZE^F3Mk(aPv9bCVKv=qh13p
zFy(!0iuRjL3HXSroq344l@b#P0`DqIk_8!o-VQ!SMhTZeG*hNh6{5Bb@*{t!wJ|4Z
zotTSt2z~vX1yIBRm8N~30RjEI`SW6|yoM?&$xpuI0neEijkUFMKZKQ)lWgQarl<Gj
zo{rq6U3%a<)^vFB&B98Wly(DZ`YWwO>@P@mXX#PF5Yqb39lNx8Jgz4C4c#Agl=bxJ
z-Js$PXc!qW)6&w4J3G1ae4$B~3XW^t2VHrOE&Y~UeGbApnt2~VN!Ftq;Eg1qO6l=G
zk*;{vJP+eCR^3;aA4}GH1h-!O?xw82dIj^q6-JI&<Y%hdoXwb&W8zmrvvt-OH<cB|
z4pQ1O`l*SL(doS8umU(<3EklSC5@d+9ngR+7+G0at)U-a7uywem;KbW^)#OQ9jE1P
z)VH<UN`!)eMz}1GXe=BU>rpO=OCc@BLm4CV(efy=Xc&$#eReyjjiv8qY4TZ}Vht+D
z5fn&F$s=Hn;{Qo;DZnNfMIWzyAc0~VU=4bI6hr^)tz9JVVxWhJl%kl-6MXAtV`KYN
zAWcALjIfr9vVwO?#(+DQ>a&5l=JsmLj})2kk(kX@+yCZ=@~o__y&Ra&eA+lqPDXVT
zYh0m><y0sfTL_w=spZ;J`Q6~x6~k}4kpcK<X>MKu82NMJ(4>f!9;?sd*-3dTH(p{$
z&{H0G1lG?e&rDC7k+N2%{B#>?h6E?Mlb|!t1v5r8Q7T~8-K4J#3VI6Kw9X2KfT6aa
zK7+DtPenHt4t=tSx6bbS_)TeoPyAOPyG|d%HUf=7*J$-xu;nQCQ_PIOzERg7OJQP&
zfj%_gtu1<XRu0%;;O~pbWYDi{X7RGc!7B>;+lV{3Hc0dPAs<g{D3lF3N-TfZyYRTE
zN_D)J_osEy^t8;6J2as>v48+Us>sOx^I_?Cz$N$%Nl-FQnmU;apJl*nc+LE)%mK#9
zgU>)SEb!yRzs>ty@Zh;iTE_VU@u!6{w$M&I|N9w{+9PO-!Zg-+QdwnzImm~utR-y;
ztgbC0lsOa`;95+SN}31BA@s0IcmC~mk`^Jg6z)Xb&50VtxY<15!GW?$v7eJ=E)CP!
zn##*Rd?yV-fq_rgoa<Gd>%@9<Jo~!q>v7?dziq6bTq{9W);(^*8v~ImB4t%~U`lYk
zG-ajL;XMIH+Qf<*H@DewzaU4tl@xmpUPV+K<?jq{*~|_LSVs?7wQ0C(un2E%rDb4{
zrz6vOvp#|%(g*i^aHVBr#1w{!j{XZg+trTo^|;FQ&7WbXq$`u4S<^R3PZKB3NF=RK
zoaN2U$WiSGxS!7+KR(_xND1V(+h|PJ*k>#2KWnp<?R+%wsWACfQ19JU5{6uYKob6Y
zL6a`8E)|w~&Hy!aLpEp$_Fsuq{G=6*hfcxUMSpWiHZ)#IdK)L^Aq8FsS1o1nNZqr_
zQu#*2dxfZV9YTeum`T!mNOu=Krum2)ckSp;u2RYjnz9Mg&btq>U03id@QC;KgwED=
z9#MMH_l_0NC?6i}?a-5VHLn_#A0m=;@<Q!)6Of(19B&)%X;KL2t@3I1mtg<ZXzy=e
z0hjZRpGCT~uWRqsCzNZ=o27+WtosnYv<N)7E0JuC-Q4ARt-ut=G`v+A0E@JXJX<zA
zprzk!jteQ+%2Z8!J#<s2xy|`L`@8*_!jF}XE?N6)^ivJsbaB{`9Y*Frkb5|Xf0aCc
zU?hM}?nB$&oVo@U?g4HFOEZWlYzygyGFLvE{%g}8mr=jxz0qP1Q`M$q%*R~*bfFq<
zB4K~)Eh{a}nbb)fwxA?gkMwUmY<}Aj|NqRJXxU&HaINlqD?6`BCvu&6zbj;E>9);g
z|HoFVblqd<KgX4HJ;H}0Ot|%)W2A&XLy`2Fx;r{7UOCelyCV%dU4WO|c!=C(Ce<Y=
z?jbID|J5W)td6wA5EM^rP)Y`1g&wwVym{N0ys;*u(!|RfwAjO$zJxV*6W4l2)({Nc
z+-GI7{l4CuX_9Yl!^hV?{P%{z!{c~;y4^v&6EB5{l2otLbTID}+avG@@=TjKO1*L}
zEJL@lhAB}5@;_!6`b&C%vfC_y{h}RtT-FZ{8W31hqD>6*+sa4u(UBV9TAwe6Yyn)y
zwfS6n0biZIjI%=bt>1F*$iOt9S_IPS_>6JY;j}*Lk!Lma?WIs|i;bK|{E1D3wH|s*
z6^gPf9}>R9VEisrqh}xoB4M?ty+2uYb_jG>iINNp$`CukUAO*xY|wgEPD<7?1ye;J
zh|v46$MY&QXgzE(#OG?i(R}?wiTi1*o8Y~iDmSXMWt&8K<Dc9LkF3VYiJAGwaO$wB
zHfGt9@8~QuJowzu&2J}mkLMR<Q4jnhE2Fhxj1!Ofx$ZCyMwoC@96GM+;Wv4{Cevpy
z{Mvd^S65^iI*&|B?>+}jg9>_0;C0@8IQ*r*#QvUs|CXh2$MIv1XMbQ}_i<A&413F?
ztCcAX1}4MSB~`>@#pPw}!E|#b8jsb_NRF26qf6OFVu&&h%k)s>AGkPRieKIG+gQr@
zxx)hgGM9$JyTc9Rh5j?7Hp#E#t*xu_+nmJrgZ7^-3no^_n(0e#bGggi8q2#6GEycc
zgi3nx(LHBnSZoiXUGI6#_v>5xxv|?n@Y=7(!smJ#U4dZuym|@c$HXQqF$gp?$T!`*
z=9X?(>piyX!*ufmdkaczA(7=2YZWrqOceMdIQN?IlL%f79=vg~CM*}RmBBsb<tTif
zM5FostK3@pG1=V`?3``H_)){nsJ>H)|D1brali^%R27JOWKVJf`h5T8t(NFAvidQ`
z;^z8V9j@)d1s6?T<al2B#za<c<C(o1(y}D043pq*kH_NoHP;P1j_309b-%byAR#<3
z;B(f0kL~l{^Mc@J3`S-y_7_PIVG<6)ZJ?~xbV&X@EVjzCIZyp@wQg(xf|T|6aR4Ee
zBR>`;x8I}1WhX4UTIxB&oR#IqBt}DBF5}fqC3gug?fHX3<|350RT9dj*oHMAWaxgP
z;4hIUoOxJue$49`dMIE8o_zJO^(dZRgMJLSnX1j>ymQuX^9_hc80rp~e)3I>>{V!a
z&_+t7rKkUW1`1x}xx8%z2eCQv*!nAQW8$EvVLpW+nQDF-T-x$Riq3IV!f_VzEX5{b
z{4Qho30=-SdFaIRLt%hyA}1~FWaesFpk!tv|9AbQ+sk5>OPza-r#-poESy9z$kBd>
zwZ}@vFEAkgW5|ryak2Rk>G-Aj&Qv*OdHHwrcQ$gcu394tcI=1O-%jHh-2y01<5p)@
zD8jZrY*}a=+Q2mZ*OZC*f(|#8vr(27p&4gcF@u%6b%PoBtav<8$6kb$H5fDVANK0I
z{D1cjQYUFCW!jb6{8r1-lRO)i4(@sRo(DHyNM_4nxyfwPM6WDOkezoL4%a++9HdSs
zKOG+(i$}#^q7^e2AgHtCm6NDaOByu2!{OWYLZEc7f2oS@;KUW#xfdSA6TqbhcoRyl
z^c_wh)yPsz7kCN2g>@X8b?wfBdT(?nKzp8%TPgbJBE;Cyg__Uv=eI&TbZnpbW$H6r
zhVN-ic^xgq#lun$0+sBn#zZry6fMbOD}X;uP(*%rudYn_ZWHUU!1qOple|3FeaC{>
zar&4j6259rvfI9~<g|+hm>2(!h>=BCTfC80uT2+vt!7NT_G@LRnhS3Hs6=yX)L`OJ
zV$vTdrzK&tMiy(?MQs+yP1e}>H(iT0zLq>Tqe1m(6LFm$FMkBr;|W*Z2dCY2XFRTX
zZ?IA90YR)5+AH%?KHlCuU_t9=FJnX5>A^@A48OOp#Hs~q(#xD4%U+q&4CZE^8T7l=
zP?ha`j{Yk5^&EXhM>6VncrzIUS~6m4)M>sWt-6roVu*=FCDBH`qYhBrE;7s_F8}GB
z-{kgvFxp?uQ0TJQ7|dU<)#`a{W7vNF{3DwozqgidCt_~yCpP;R0}uH8$~JI&{_q+p
zW{NE0*LsBwU~dQQK#e4(8m#vJYQd_L@HdsE3>hyIIgW%ba)LOK7eoU~Aj{Wr4Ey--
zQ`XU`7I0W+SbEUA{iq=tW{*pKj}$$Cp3iZiWbIY>sibYtzeY`qOX&Z2wON61xqk>Y
z!d!3A<BepHBM1eT;h+Rnb0K)k1NO&>JNmLV$bGL=dH9gEuPPmi3K;h)yKb1Da@I$N
z+rn6B3y&vz+%Wt>VcQh2tl(eRtq?Jy98Du0yw#Zj;FJ&XH{kMdpGmWXzu5Qwt6gE}
z{g&9T8IQfv<MSA9-+<4r_Pp^LMH_LLn)X)A1FK+xX}ey}5srXoL0~Tm3kR2UdUOae
zv<Yd174+TP?_|8c*FW#M%kgB}VaQLt|9GLDpk-Ubg@>bH*ds;uyRhiUG$vm&LI3Ll
zriE$X36?Z_4W<3o^r;`Y`Me)t{RO|DkF?1upw6Lqj8DU8sNQ@-t3{r`rs|+EI<X9$
zBGnYlwske&;DvT|cA+*4+Aeu0pn|CHhyKx|gJ_TZrT=k8xI6Am8Ox{SwPBmZc3}G|
z=$#M6{*u~vpYr>-q_5DRfTP9{RGYu=CUgHrt^LW#aWz`3Khxv}vaze#E<=ns=dLy}
zJ8L)O$~2Y<$qP@p@68h%m^Bzby&egVyX3UfA_{!gjqt=Z=(8T_&x*i96yQ6kO#<bg
z_OG<ANlWkaGa7asX-5G4RbRV3iwaeaW8j5RNy;%&%@4+%*NJiKsvvKU)Hp=#hOG`?
z1`~tK{W(dNac??Fs?%vs)~+N<6@h$!S&3~4YptX&(U>1BbPca@9T;8u&2yXLq{5Nh
zUHns}O|`NAnQ~pO70+DYWM9;BhtWGykUOj2K|=i7$-I=p#FSE$LDItC8H;}szC)8q
z7T1JG0Jso8e;ZfpaH}yO>jPK#1*FM&EZmABS%kxPEuT&Vh0X^+MyeDj0(qJ8=0#T}
z3bnrkTn6x!Cw(8Ux~7lZO7rx|Nwv};3nuEmlw5LVA9^%rb6ZZ6dj_=C^p%Gset~J9
z{!x*!D2HIN8cw+F$=HAUBP9A0q4OI!@H&rxSb-(~*oIKoin|1hO76>L!JrpleWI{A
zus}aPr`rtH&@X@|tKramj+Y&V9E@L1BEKB8f5L-GV?}`W0ve0!yq~#E9+z4f-je5Q
zGP%+SxIV(^_I&2oOB8CKS<R5^xBU~8zpvNiaUry3zxgGMvN+V-%&M)XRhe}BJNvTj
z#!HXA&*b;p<L9?py<9=7%It?Oi+LRO77%-f3z)*aQx`_Z^~Jt?(&xC`?q4tY%^?qL
z(3wc8q|j4{aO=Xq>CF4aV0!HoLzQAHDQ`z<=oQG=_X_+yFZAyAw%5_n<8%7QAcgL@
zt}`og&!(ou5jVW2z24ySpovx8ztbQa@zAtI5Dc~4I*|%tcy`t)6V(x@7rb5$v<y<+
z5>SB_!_`S`*+^YC@W5=lBNF_Xv3#)6?4LpV`N@`kzzkn{kAtXc;5+4&<TP5`a@^3}
z<Z7@+=KHj6@%4J^B4D|Q8$T}i&VvHu!h=5v?*)k>?O<AES0mN+W@ND1wR?9LoyB5)
zTg~8gG^efA>sO+#x=tO6Y?dAFlo@{Gy-U34!$ffL^zm#EJ%-L{w;7^-(QzNs5K!ss
z0UYyAkvuVQJxks0ai8h)9(!W|+U++!uZy+zsK2)6*?)veN{V$C7Z=N~5>L^F+}*k8
zc|UD#gYEFux$L!6xL<!}RMda%{wn}_NzLuBXuc8jx6Y_?*m}uxr4wq!h52UOXKjiG
zLX2O8T{+bzv_H4hXy~P1%)N%CyB&Y@(cPS9dp14{>eLACAa^`3k;oelGWo*<-&8FL
zuAB!YZ2MviZH?qK{r$rm5OBo4%U8n3cq!C%kv78EYw1)WxUbW0Gb6Nix&J1NvRD-Q
zU6c?ZEN2_6r=h%PZd8#k<b-$axK=$rtI63P^UMic%dz!5ZNxxPkvd2$XD@@PIFS47
z9$KhvYB(eIV81-V**<CBb~-n}*&Xe?CUa#Xben(t1n;Xi?6vz8BhB7lvq?@N2SCtL
z)ax|eYIgwd(|q^e)Gzz4TEawm2WjX<ErgSW<#bE6sto1&WkYdwYBQq+wq<ID8Kv8P
zr&I?`r%(oAGX6Aa0#cf(1m|R%-5hCZf4sbF()-&QfLJo*ce3cSc-I>Kot)G(4~tmy
z=y&K6&Hu392ZQ+WA~!4r5lZ%F>hPCtJ6J^Z;a@(gsuPy8Oh&CnBih$D!4zw|3-pb9
zRSanLU_cclJcao%?>U+O!AiN*nPvWp^Evi&8JZ6_F5(3sw+Z|b2^e=Z)h8X?yi;YM
z84%F_9|1FV9O4np>(22#;foD|er<)K2y>&Z4!rEiuQYh>6&=xa=n+uGU=YY)CM0>c
z>Yz;I0UUA-+dQ&K%mP-T1t0(v6coAFu7MAmn!JkG{%@j;2`6;-HERb%z`i<-`fXSX
zsg7-Hv!8x{AiRx^M?c?d6An%7Sb`^<g83PjvXAz_IlL~jxL$>pX;+W1@{c~(;xcyG
zTs8)WH{mosjHX|bn3VN?H|i^Em7(h~R=8QdC#4-^R7K;DnM4zm(}3B~2b9iw&UKki
z>pK9)5<c$L`M;;3Xz`<@3)T@jW?<?LpC$eO3Vyu+<(Gq&t&`Vu<}+J<$Z9yW2Lyl+
z@)$E&-yV@p7{6&z`WDhp`6dVqveFJh)^xJVZw*HiaTcu8r`W&^63_%2VuDs!w?v@X
zrNA;~XxiS~R+&c<S?TBo5hIe;EIW4@rxxVI_y=s}n0QY-Xc>G<Py>Dbs@GIen7yO`
zql7+rP^_uzic%FYtCVz~mkRO&818eMMu?nx^g9>~TQCxY-plKC+OpCt4xD*nV}n4@
zC?}=oO)`#5IN{)g9VwaGgq8IZLWX`3GyA!9j69yT_iH(f1MZV&pY_=tZgYx}r)O(N
z1MRLsPfvyfC=4>y*O>nl^#qUCSWX1KuCRzcN5+Ic*A(}BmHK-8)8V<dQmn}ViA;4q
zq6OYVk+&^18j6K%)&||=WL*;9w{I8TrtgTKB@;(|#(Vi?Ud`u1HtLT*nTdD9XC~bs
z|2`2;ab)j3XOJJTP)xd|{G92Nhq}>Pz5iIs?pVR7$h+uyoxQjgXgO&do~}OH2NKDe
z*F_R|mL@8aLJ!_!HoQs13%##D;$Oa*t+sf%E<<U!H%f4qigF`FIN{7E%=456?m`5Q
zI1R#3p$JE}ZLBsDT~v46yz5#@eyhGjju3BR4Stx(E>}rl%Kp!)2)eAMo!{EU^S&2w
zd!W_g%D~R!)?I<+bP`#FwAut&?v3ljf1m!8L$I|WVBbAuA}-fpXWm847qKMnNfeqG
z{l`2m93d+-bl9QLJAAM-A<}Iu?2)70lbEk(KaV!+<J1v?a0BT35+7-?(&@DZS7e&g
zrzvP3POcBSQNh83MZ28Eb12w0F7~UzGRy$9;y&}LVNt2ljI08awUP$@iy#7El<Y^j
zZ%7qc8iblm?*b>>$}=6f@@weCz->;dj^*tt3ywH6@eEc1mSkZCb=W&a@^<BZJW9Y9
zanIv(6_W3-S<@iz9xy7Bn`Kg)xh0d?L+kbCSKk1e_s-dNvVt5fNK;wa7&$51pvg$(
zE0hf@)Z`<r;Ny+xZT|bc#-J~t=fQh-33M+E8@z<8W83NpA)VXGjB1|c#4TrL{z8r0
z5^FhQ>9WW$(7N|(Wc^&PfB&W5=Cf>AA@>^gOAH??MEbcuiknA?w=Tm%e$fg&Nz3jA
zLsg<5tI6q>3-p=y_~N>(Ekgq?2uylbr1Hi379b}3^NSppE#P4$@HAsTJMMbdrNBRM
ztvDt+QcdOHzGZH@LQj&<w>kyLu#3eOSe|7n(IZG^OhTFlr}0%Qo6)<p|9wTF{<h$%
zLt}6Df(E2Ha-V&veXIFr;A47RyND%E$d)0!r}4Jn`nE>&C9Ph!Mc?a?F?-`JHQo85
z9C1xiSCn<Yj9_N*B4um;aq_t7w_7*RY!Kk9a5A6AE1=%ybFYddpmxm2z_3~|EjPe~
z>P=5g-8elxZMJ%-zP6DR;!su9;C;!3^&uQTk5`{<`b!G+3UyGs+c9nrV<$nb0(2qV
zE5@l#zJAK*ilvax?KB(QsK)hSHV*z)e^%x*cObuXaw9V^0w)bI##{d~eMN*(oK=Jh
zI%3A3bTd~{lZ>;}=o>c-I8(UTC1~+=o4I@|7@OhxD66cL8olywIu+iR5PBPi)1J|A
z@TTGFxfe3r<}bN;Wb$A4u`$Q#&>|sQ#z1ypGq860*UdLLA&q)v);MU*op^SaBFl>~
zmrYI`uIkweEu$P=je%Ei|MJPTcdt>!;k#}^wu}>0#z3uM9{?uIj2TR>64-hAJz7d=
zipNQ`<#zVZnQXtdvXWVbPdImm(~5JeCI^8U^2z(RETf%ncoL2icTh-#*h}8?pu)-e
zzVDN^<9|;W$4YB=E`U*9w!`h?@wvjX84mt@;5;McBz*z_IH8|T?nXZOu-1PIxREO#
zulEyKUxG|#?EFl=_?`07u(;`ol94-8IAo)BQfB9swXxetv-JBIZ3rYyE>|8$F1&-*
zVhA)zRd?O`=RNzKI-DKseJ)?AP0I@C+WcF;NJ#ZH#+!?S<J=I}|2=;>T`yg{J)ZNJ
zPDRgs)(?EHukm514_~;$B~axv#PGFGJURud;HsdqviYqn?3jF9{;qiNM-nXKcL3!D
z20WB=75KSi545JbN%EjrL%^DunxcIOg4}(P))YE#w+A$2HSJlN**?WWJ>txHvM;mB
zLnjVV2VQ3eSX}2_7E5$9EXy_NFO{{lyq4;}@6pK6n<+Nn>B{G)rf)vq)&u<%ggy(N
z#U%!*O3|yH>50xPAX>l7!1H!wL7I%2J~{&d7`9y3xE`NZ1I-4$mibOSxl0$$6M4so
z#8LK}vcb?<I0mrcq~i@=FTq~{w<YP;ybk?F=Nr#ocfhkQF|(BM!yvQqhT7PpP1EoI
zK2+E~U7x)^*5xxzW&5%UlwdC!!v)x>tele{vl#+Bp4kPFYP2DLQ*2vJhL)I~XRbcK
z{)W)K?<oazJnlVt51%~1CY*%}iloQ4^jShmqh{3uIK=Sc3jA-N^zViWQknh?Tv!SP
z{)v;Ep7tv%E4ym<%&nZIe*Y8lOI1QX+nnd6yQkt?<<n(tq?={U&Wx9Bk~oVvYGQxj
zfZSO^@8vhNTQuxWkW6HC{nkV8I%wcvuS2FzyC(x1XMPanN9Obvf;P&Fe1ebJIn&Wb
zFG@r^{+7?;SPG@OTPes4j}4C?*}PN<J68zjbPpp^Vp|xO<Bwb9X)9N&qAO^yu_*%$
zh05nZFujkKmR7}8D0ABo_HfDQwI)_dt+=iPQ7VY32OIg$EWK!HtIgJXEZVYfYxOEi
z&NiuK`v7DOO~N6zC3dCuD<I(G2mCKA2K_b|cZ4}JY}UGMhEQQy=2@(N377&s7LrIS
z?H|EeRef#GSFTD@80d*<3KmU;g@e_Z9S`M%yFI-R=MOyfe1UI`^|n@=tl<3+%Ky*=
z5!GoBmYEX|o})GQvzP{M`}VbEmd7j=uvtE*s48A%Wn^B=5-IE0KLokf9Ji+SKhH*d
zzK3{mZhVbsRu6PFZNrfvDn>{GJ}a>5MBC=P^IF)xMZ|XUUqip?8tKDggMgn8fqN$>
zhM&S_=5JN{oBYRO($(dP+p?hf`tE8)Q2z2>jTUa_BUGRoRP{w%Eqq|HpKgIu9#<JV
zyeKK#2-RMVo`v64J(Q{Z(CNS6sF3}4OYK~C%<WQ?i4xe-M&#Mq)~CTWM-NXAUcdWF
zQrIyO`XzW+Hf+R^U#^}Ei(93PqPyUf<$tM&U=SH~p4zT?cE3LFy3gu+Dl*RBoJx`o
z9*9VysXXGwqe?`xp*uhRuF8XEbPYbE%5pP#ttU@Ah-m2U+a~s?-r4s*jOKAhdJx~7
zB=7rCxYG9Va@uT@X5An|N#Ln92$H2giVHck^?V-7Px=D(AD?^GZRYm+MknQB=w(_*
zMNa=st0m}v;qmbM4$dP$b>s$arqaal@-8^wvEmUJ_x+Ya-)Vz${Yv$s1hLJi;5hY=
zaN3y|=#5=I?|=c)(uk;jP7U1^yY6-Pxw|v^X;uAsRLW_NIbdeCB7T`=i8Z=u8CZ4}
zF*h%xXJA+*;kfSM0mIF00V&7=REW-0Klt$mym-zZqQeAI*T^uLbdgA*Z6@sKmzh`E
zGV(+<=%2<{XiC=8GBRR-+qG;K>5!0+Yq6U#j2CMhAVa49r=qXb0)qv_Wn_hjq|5>@
zl>wsEwaNJ#)1!0y@s9rI2rW6|rPG#(bgZ<D7~_#}W!j|2_!mKiil{ta#DfZ?j~JWt
z?6CDiyY-Lx_C$$@5n+ANl-meNLluJpP<Hfd&Ag&nc&Yt{&{@AVgdd?AqgEJ|fma0U
z#~vb??O*KQga47Zl9G}9x6>DozpvZp^96{JIpA%(f;}nGp#prZsxc!~LZcihr~R5`
zz#9mv8$Uj+WEoM&d0G%PzfRUTvgG9TxVAMnFY7%RhI?LZUD*%3T8I%Jn9b)k6Ia2-
zSoZm<Qsr&zb4b`Ds+I^J@eKI;QQn?vhKY`@MMSUVC;mLks3<h>=I;O9J78ULhOTfX
zl?CDUA=cuxY0=IHPKQ{>=HPop#bUmcdRq}kPe;onGqXn(^4c(;>8vy0;J>G>+flV$
z*YLf<yP#rk(fQ$AJjtodF99UYC`MObxAPe~d^QLKZd0t~?#jl(YvP(IOR-PrER5`r
z`TVVhGBY&nK$z)h;02w3e5_8C(9TfCa`M_yNY}w+=s~~uRmFBE7TswYiO6MhIo@WK
zm6fLWi_OYGLPFYHw^|2q=NTdl@DNniqu8U?k^CrDz7anWwJ=|tQjwI`3u$vYa0QF;
z^X#fFFllJhrB1d^7XLv!m>89@cutYf`&ak<#n4e&`a{&E`3IS4bngWhXazCi*I8;l
z^e^bJ5^Vm$2<(jty6oVgKo+*LWl5K0B*<T4=eyC~A---GZ^I8rn9HCqjh_t@1O?3%
zig}_dDzG?UOq_O`rhBi;1LJy(An|=X=1ZWsxcK?0-8YOA;PytyaN@de^~OhUB8|RS
z-P>mH<kwiQdavK3hTHVr#|zr3qFqpyarVzAqUy1NZx)1Pv5453LozdVhtd=UUbdKv
z`W}To7E^_Wz1^O)IfKrv#~C3(AY+9ncKB%{>rwo4_nSZA<(8(s-^urv-LFhEN(}fw
zQfa%()sRD_T~tR??RNiNA^4alJ)V~zI8DX8yR>4zelTbxuHo-MBg;z#j8_npPkE%A
zwO}D$WiMX6c5nqo3NgMw^&&Pz#zf_b*s9T)aer!Qw#@au&n;z6fO`Jz1&jsCt?p4x
z9ob@FWPx|Xd)ezAUe|jnewV>kH6F0&DQ)F5-bdL~imAD;mSgo9fHFV<_Zdx_JvFg%
zn#4!Glwo3~r8wZtZ(525kA+FL77PUgmYd$|ih11}IE{jc4*dvt1b;|m!K*1Y3V#-0
zmN=UR86m&W>*LmeHDI+GHMxNH=)^p(?I*Mf=zWpik`1dInz;5<oOr}_r%3Pag6{8%
zbh0lLernrsIQ+1S?<XHIb-(B0FUgWBy-q;IMuiABLa4&P)3FxS-BQx{7|^k<LYJ-6
zYW(S}GHQU&g_`Adxx=`A+8vI0DWp{+KO#lfEJZ9<l1><S%uFH$${BDFHy0U`56njl
zySsCtWu$ZccXTW;VEz6z*zo-j?7@=<bMkvzyfPFyv3XS%I?|)wUY5q}XRlVbO^o(i
zgk`M)&*uK8)Af>V$`3TEX!>yzOx&ChC+=CrS*<ZDSLGVb2{kFJx;QMuoGD`G>)7eB
zlD~a5=Itqg@WZDbyf@R^_l>q7l1{yNM7SVkHt6a{w6eQ97ZZ!c64|}wcO)*ievs#P
zbEz>j%{G=-6o?`iUGj=zu|J%u4E={7(tj!YaoO?R*zDRoz-oIC?U+B=7y8|_qz3rg
zBQ8G2V&CVqHz+;n^yb!$)A!FRcNL0L*qY;C77m+BWTem;zie{QfLy`#W%lCPt9;z{
z=QGe>u1Bt;kZdGzxd4eqN;o-)97Y;7iYM%fDvnX88nKo$;Bm;XZf91(Q=MKfK%LgM
z6(3owv<IqN5QVe0NXY9spk@qKI>W8qmhyO_;d7wDFj;B`{I_Z&2TFl<xQv+k3|HUj
zt#3omdmXCnbv`ZIGDc9^Pi;GBu7ii2p|uoE0i%~c**$j4OK|<}2kP(B)A9TKS~<*H
z!cZ%GRvi;?QY?m<$99?rZSWG?xCx~YTwF5?HOqjJm!(=w3wH)uT9v3*Sv`2@tEZj%
z6Go%0W(23MEpm^MA>^5RxI$kyp-8O<ii#P?W3+;;s(2*gaB-ZB_uAFV_$wp%s<dKO
zh)5h2y1GB@*>lD_$ep?8F8vfXt{{vy{QznkR}f}fo&y?!w)n~^Lm}n_F+tiUEWE5u
zU8zi>loQ>L&43VHef>Fr5j2b2bH5Ec)JURAsXnJEZn&W9KO-rU<FA_<Lwo55DZl(?
zf#S+aDgB+mjRd(0Te(}%x4F1UIy*vE`#mx0ygj`|Q5VJNBf^}X?s}>1MUI=ODjd|v
z;>$;wN2;E#3<=vv#QJ^?)1H?jnCJXlK<DM|>!$5`y@2s&tQZ7Mf`5V7aF%8?O58Yd
zyckN<cp<webdm;)&IPJ$$9B}%3}^LuH)hf{&$}$(#+vn#h^p@U(+1>kwSEEdaLvIH
zA$Y6p&pY((n5;-Na}w}SF_qlm9kaf3aQim@IR?sa$IS^2UuIv(f2|jR)=C#~mCd}s
zOW2Yvf@WtcMYe__O9sotX-SX4GR&)TZE5+snSSUjOlAmPzNKbjf*M>wx6e;!_~7TR
z7=YJRj$}ty#erAFZte5nlH8oW%vkj|`pY&-<=0M4ORHk(e*K8He2A}pcVJjs*<MPs
zWeqxPd04==KX`L0sYh77=vL};h-G)B#*~J)R1Bn{sY^VAU1*I1#dL6~JJmB?Bw-!T
zPT9otDO#wVFzP?1)z;PyFJ%QbdvING^_KVSmUT$8R%(%;#}v{m&ALZjH2im`Q;9<~
zyDKxM2tA1tIbV<%kz=!#ipsE<n5?GV$1_TEr)O2t!CghZHhI*W6WO>Y5svRi^*h4I
za1V(7&FFl+zN?(lf$glb%=3yTmXmih3|Ryq(*9@RATavYGH;^d5z2o5brV9-HgQ}2
zd>4n-X@-jxSK;Cg127<TQQI<GrCK3zJYSc6iOSBX_C$*o#hI`~oT2Is*N}u#SKh>)
z-m^<M%3g!kdt4PM<-B@$tXI5fG4q2od?7V@0pVA(gw)dt0*_~u*0^^uOL~-)9J|%z
z&tR0FNk3Y_EK)Y^P~8TP%qnEt2g62~hw+F*W{f$REIjQ}Slto<(3Hq2k!VZoVV=>^
z(QbbW2^wvIzo^S-c!IcAIkn2rS$_~doUKAGW@bNYE4)`_T0s@=S8450k^T9cLSyPJ
zTesh#X<_?pT%vD47a>NEC&p}XTkpjetTXi7Y|&-xCFG*1Q&wG%tlNG*uj6}i7FCsc
z;dekK?USQq8#!``jQHl6%l2D4(|>oLd(~F9K6}p6rnD@|i-ccWL=*(DcZ3$UX=H&B
zS-MY?FQ=MmXWO3RcJ()Dcjh7<xbZGsm$8+J`J1xM88&0C>-jyY0iH3?|J8iQU$U~X
zNtUpPkv5UJ{?v`>NJM6idq|OP%ETCmN6#ZBfgnwyrmsuzm99%I$Q2-owuEwX8IAs`
z%%H*fNK_fm<1c>UPA4<ux~_Tqe1#D1dwHAfot1Mui)rvLtkJN;)Xw^9eGd#nhL$Xj
zlrZIG;);QKx?uEm2ZrolP|p4L`DmlvmB?|gUvZtQ4Z2`L{LF&2&Elok;r7{buN{^$
ze*SWo?IJ_$A+EWZHHW!)L|v5wkl*!ohGB@CH{h%Ge9(t^ty?tZ7UL#11aE9)cu!I%
zpX^}%0N!|`b)vMi2h{5AG#n&&Sv-_ASi-YupSIKdS<4=kLi{@sBfN}$cQs=MyybnG
zFiU^x;zrmyEZc~neeHTh*VfZHWR=tpktvFuP7@nG;|vvvDPTN%!_)2=EPtn9PfO=*
zgw-NSvGI9qY^=DkQ7L0Ckc)3Q>$Ycot$&8-T8nsTDw#k&IqP@26|xLn-qHNZXNyl%
z{_lFyi5z){Wf%)$J8>nv+KK-0klul##Cn)DXSK1=5hv&jx8gqS-FS(C09kQk<0x@)
z^7Q(hhvMxEhVK9R!(M*bZN7M3H?EC;Day$sq2p)3IdIlV_U7o_(EED)ZfS|yb1+vt
zhk0u-3RMKa{pWiI+>vwlJEAYXrvB97^9c#}8pymg8?+3z)ssNVCJ153^QgQ0eU~x7
z$;G7$Am(-N9_e!DtF5MmOxU(c*^qaI^ZMXM!C6Si?Roy5JJ06JS5$e$L^1x=s%zO<
zyT{rITUGjq{UezJcP`1VaU!Nz{KQU#`GsjpK24(5qQh8iEgnY~mo%sg+eGqf9iQW?
z;XN`pi}x648|eeJLh6ehHAL3-9&OAR*s2>|vgZ_DZN%A&<muGzq60-z2nmN=!AXUm
zi~aERa+u(&<(lCSg#>PtWDp&K+=A}&Jc&w}5fy1(2O0Ds7XIXldRAUsOxkDnSYCi%
zZGYSUpi_3|Eg;fHhPSkWKbi<8u)5ywm&ETo%Zx2zyPOJzKqE3so@#Dx6<PZkaejN3
zlje1m=go_`YMn%75k6yV@;!w6x-w94pSR!n@zf!x^`=R><<0st362CgYP>LQ=_FSm
zx4zRW8K1on>%)Kwzx;P**}?+)XmGW=*TGSi&B>nV(usS8JZ>1W$<!S}=Vfn`=w5bH
zC(s;gq5XdWQb4W0qp#aiY?!7=-MVBekJ}03sPbzmNkpO+9j<LiE7Qo#$j!-s+vQ-T
zv`(c8KnOyH-=lmUmr$CW$6IaplQN^>a1@bflnp6W!0(06>mt*LyBg7$g_dBL8=Hf$
zEK5i!$&ivnB0EkLS4j;7HVdNDc<IWG_cR5qoPWLap5^s8jr5;wd@uFy-Bo@4x{Ktb
zvqr!)7^YzyFbomY%tBc@z@Y3yHO+F`JF`*#=4>4fM}^DfOlvQhrbKN+lYIQyH}%i%
z{_<DenX~+%OD2z6o9-}p8=rQ&SrAe9x;4924({B)mlPsR+7Qn!H%D8zA<~F0W_F*?
zviHkZZ27-~u{uxLnzt>V!)v5ll1W5piZ)|N&H(kbQP;||dX9vQLOY~+K#~kIv#@k5
zlMRu%KXe!`ubz(AH_p&8XyKHOlzSyPA@Z}g>7e{q)yw?tQ8(Q2#+*41UqQ6%lkEMl
zk`f{!y?EJ%d&4r;^@(LKS#Hy9v}Z_2e4I%b(5%nub_QKO<a{x*+b|IjUcl1LhLjDG
zWQ3VXLpzk#eijIXDJpk0?#JR?%Q0)mV!f$$J1bVwXL{4hE*}qU+qO-QeQ>N;_VX<-
zI=$|qyWT9e=I>n|ADxjRSrjBtA8x|s1JAX7bI}ity860j#*G?$bCSrP2w^~*Fxu$2
z%m9&NczJnrLGf>&ab0@xPn-VvFQ%3dV0^|%3kG1CBJ%1q?Y;8S)8xeSFS%sQ(AVcq
zpW9zZab>XlRUj0W$aJ+$Oh;?wD!fLv#9}KZ=8s)HZ~eB5^vP+$j;Gojz4A;E^T^oV
z)>FsY)U~KdsQRuC$Yv|ELhk$ZRcB9qxbc{Ow-g$s&xC<z!T=5f*aBc)^3T`LebV3H
zI&)Z!%9_IRiVKiAbzDZ5mVhU+1diI*;BR@?GPqfTwQg&rdPzwM0pQ-fN99<S_8+ck
zfRO2p(;y;Pmf~(*as;u8)EsW!k@$?y1z{{^7DYtrwRacybU4hfyzuPXT-VSnGBdns
ziMJ3Df}t?3zp6lg?~X4?LtsTH6nU~f7@W0d#lBrP-88j%XkoE&|1B4E%E=52?VcC7
z?)$f2^R<ie$C^KT;3<8ex<R;IX3E(Sr5Ik1o8EYDfpz1x7kIkm`MwR{$NBmBCzLQI
zGpn6*GW1XHzCny1GZ<i0#$wSKk+8KU9E;XNQXo6SJ?`466K<G#?zsNNzkgbPFn6W!
zd0i=Aw`PXJVbI2{yOpKM*)`Wc3c$AHbtlHUP%IW+C55B;iHCmR(^|FaqhV+bm<D0t
z(sj7E_zAdNj+CO^LJ(SlQGE0I3vu~{<0%?bGEStZ&CagYEZuH5>S}A|wo2Kl6Y;#F
zu^7VPs2<q2JD)pglpHsDh|#rkHhf+uOfx|kqZV3%5ge{-#QIG;QMGads#a{a8k<^J
zD@_uT0AS$2fzelAU6kW+nzy|0pP781x=v<g_|n=-LJ*o-!no?<3Hm2@UN4;vu|5=x
zKGD=1{BY}rb-Ql9`Rb-IV{R2cF1<ddOXr+Hd7b=Uy7T7Czj1NFIM4t6<{x_J-owJ{
zcBU+_qm+iv<EHm2s?^u6yV&fS?Y|qqt+uy-<DeA)0YEFZ*7nNmez`-KoQ~KGC;I0i
zDu()SBf9xJb^kPBvzO=1>unmw4KFNtjq9V0GSlf#tA~$32u4G=Vd$0m?uj=`Ly6_V
zX!yy7Xw&Rfhga{qd+JTig~f%&jThYADaRQY*4^3Zy6>O)jjvreV3Kj)hkw+Eg0;eB
zI8!E#nl-!*552K*rgg)}E4@7fdA9@j>9Op6B0#KOT{I)dW4dmCX4N#_+ju}^x-!x(
zMHM8_7;VOBS$)*K6TT_O<c)w}S`<~0H<}|&bL+y*J8PSp4}bN^i^2f#`)@t#8sO@k
zo#)Bv>UMa}80POkW%#gu`CmKZ+8(P9Z${awH!)}T5*4(<vXeU#CviNvAP^p$Ia4gZ
zZ}STdkGt^hH;ZHQ_bxXxoc@&V7a<;qYX~>-bwj7B`_8?~I9ylr$XTO@+?h~ar4w~F
z+l0|ZM{W`g0P5g@r<!~9zE_-A;Nq8FW@Kj2rxHD_<0Cd!uVb-d73(vGeV2%)&0n+W
z>;8r&PxH(VEqJ`2on0gX!eMa#zAz?Fgp7tBV`f^oal1Sjnuq1(<pcnhGO|1l1)-Z6
zZPw`!Al3+*JrObcLp0a@{_Lp_H*VUr$+=?13Ty4!wVbGnKXT5sa!#qdyquC{G?kT=
zddQ@2H33+dc>Qkm>RCM-gWWEwr~GRv^PK#gZnZA6?j1N>89+;n+ejEuT3QNErpIq-
z<*jdMPV^FRTFhE&jhw6iOo!RLyJp+rBw;*J<&f<`er2U71$6IjSzl=i#=P%UE>#}4
zQ>IhSCWJs!bCAFB<qP%qZu^p~u50-9L%;d=ugc3yqpknmy7JQKRpq7o0PF)W^Nktv
zo)|Ht&$Ev{aQEO_fAB|L*U%yyrjb&)5`$qH5{K&=#ar($z*nw4=POS>Iqla41qDsX
zjPi*fAK`EmJ-T*Mk3Mj>?9w@~`A~J^ch5O{#QVqi>u(kR<+(pxdG6VN{@pKbyZQDX
z{Yh7?+#<XlXNsheA*Do3Z4=klH=|3gcPM~YT1)r?ptDDhSXsGX*=UF9>=h2Ruu5z|
zL8j2Ln9j&>-|O@FF4ge}Rmyd#thIK#Jp#ajU~}_*rfE>DjYG_&lx!FVYHJQh#*ZDo
zAo0DAJ6V)Mpd}PWPF6tu<hx&%mz+BehR_EXJWE-;ENba(kw~}^01PQIbF;j?I_G$Y
z3>(;O?9~^aHMFrMYAmQ)3xB{5OGk84%w)-m^@ULjId9Eas5~x5T6;+ffyU+_imsTV
ze(}AVWNmH3pPzm5jh{dC&<|T$|GlM4pHM}YJ#hfQ0RXdJd%N<9!Groe{rBI0Z_F*<
z|AXFluuizr$l4oHpuVwLzBYX}zWvpyg=N!c|Ey^0l<E_;m;Q$+W3m)@w^zF0cX%mi
zg&|3%JOfaWKvYH191VgPxyPz>NsRl_eLbCSYNW7d#<qEu$8;NMse_Y1Q>2BzaYmuO
z`|PjFn&#SH-aPFWzgbsW{xN%BURoY4FD*~n`x)=fpZ~-eIfI^kWNPW4+u!`Tu8%ee
zhfLkxJA{G5p<40w#t(4)X_wvfNJZKG1qB7oN3YR@fS=XF(euj@Lv?y%!wlszT~ep1
zNhe64DcXVy`%Y1%=iMWX7%i`Esk`r-v8TWNNx$>M@~^f4XaTSrz+wRZc%ZB-WAcEZ
z7o3qb@LOl(fB&M*O*`dZ=Rd7C*X`6NW1I~UfdnE9#y`IE!~Zzk?yK*9^B30qz01v1
z%TNgf5YQND;+s#uR{vnit;WIHgZGagGyG?Xl4w4Wfn1v~+CT@U88rY*I&ad}c^h}U
z87RD_sAbxlij<OVupWR?GF1L5#OcG&nfu0!@o>7n6n*V&#=&ZVtjy2OE(!q-N7%gL
zQrTq6{odtU%jxtXJa7GulT`jwm~iBTAxJ|Y#+<U!41qxa;tI(tqEXJx&81<(hM}aS
zBtE$~K^j|?!0{)jcZ%HHT*}YSS46ZMz>@%;T)MPkKtrV8m$dih>!_|SCZoZ30Z?US
zrEUu$mLlpE!X;aRVHWM{KIiPr01>G6i3eu}@i~)sFDomPPM0j2@xd}aSY3zAfG_2&
zgb)JFEg?)gYq-Aq)-TDu`w#ti%Gqc9j+v>lGT%sKy0~?(MtOO;C@d@_B3klT*_-E|
zJLZfz_kHiCzW3bsXj&p0%nYZ)6z^A7sq3#fx7(1B1J466?L=g&2n5Tr;Pp84L&dkt
zyiS4T?|r!9l6!8s@*p#d%F0SnouAJrF9%SF!a@)cHI@S3SiOF0*YDqc-Nj$O`$463
zYI78mqCqV!VH~KgMUO5SgFm74jfiM7fX&BxpY@w|US$|&at?i3wRKV&0B~U9S!aB3
zs;_&QSg#|7^i{w6#jP^0Q($*}UGx2`w(cyurRd_?&wAV+%vnA(H#hV0%P%<Vx~8U<
zaC0~^Bl(AJkL&t5i`Mh5y@wF+ds5CC$1}EJj2_-!{p7A2<e}=r_m3Yl{AU1A!EEHm
z1DyZ0m-_YVC&rE)yZWJjlwCMA|EyWR{L#(BZ~x(+wANarBjn|BIq1W=E7Z4coSNCQ
zYxZRTo=!U7w$spI_BSpr$JPOdFyVE0s3{hN6f))bCB-vu6pV!dBHu^CIv=<9#TCVd
z%WxIW*j|Z4!5We2N<F(MNT4|y#N?i5>bu5&P42JV|HH}SM*e}BsWQLvv+Vui=PIV3
zKd$Q;bAC4EJH5a6{%<r(L!{Ho=rA1O{Vj9!bwe-fF*-1$0Kl6^+xyDON{!-T;W1oa
zso1@kcQ@@v!0AtGY=}%`7N_>hSHHdRN3x-*?umz%|NHJ|ZY~YS&$>!kU0ux|4~#RI
z<CRUrh7F_K++3=zuI8emq6Ppj19-WzYUSiXfxbWe+oiv}c-D@^!sT>9h13b9i>w)z
zQmzHd*8S7t_g?*-*YC3y>|K#^&mtw}6*WhK{OvI}@g3uCl>2M;|KG&1r$3OG6Rb~k
z(8(r@HjWEKZQWzBf&GgxW)xxJ62RyE4DlNVydLn}1uVAjFhrl;FH(I&kJ#&P5nN7c
z(<qHt49LmWt}8B;(OB%c({H@2F77y-tS;#CBzuc$1~iNm$dm>X!5Q04&d54$aZdPU
z)x0;hj~zaIL+ihl$i7j+nI<5vT-wUeax3|9b(C@!m6Vk5m@x%g06f6JgRSdjOG`_+
zZHCQsNGTDCMwy7HJ=t8B%K;*UmM(oleOxo~l%Kn(XU<+aEN1D`E9NdEDTU-TW%)gB
zr~3Zwg|elk>5VC8pYgk@swxwJb@W`NRsjM909930=Gd`g_fG$C{>>B59QwgU`D5wL
znTrtcc~Z)Z=tM8$)}8x#+s*?#uutbJ08DGk0PA)iw}KFCiSRwQUV{OB@@kf@+;Yu5
zw_JI!s;bH)qS&!UtW;D~82S16s&dh)(mp*pT{L`fA6mL<GrXSEN>c?9ES2a#1m^)j
zW!z!=n2djdgi~u5()SLG=1X8<^DbxmMHd)?$Sh-){Q$8o)v+?=<v0;Naw3sg96G4C
zdhEe_q$%<K?1js|ddm%09t7fQiirRfm$wR`CD&0wL4kGN<WXw@tOf93>p<5#6$|<(
zOP%$>oMjYW6{%M)Xw5JTp}u!Vk&H#dmE*?@|5-&vg;7~qsSAicZ7(TiHi)RU|MYoZ
zJ$-231y@}%(edJI6`bMsQYt|pW`@%=v1ea3uidzdM-S_LIe@2=>e4nks+tGM9^;^t
z0;Vw9DSkqTSP_8Zy})Y=3;Ae!U$JP>a0_a9#n$;Og%D}kdsgt8F7>@h-;_<w&C@22
z8~KM6?fss2=Pvxlq@H7ET+nY4y|c9v0f#Ro;;Iw9j9cq=>FrH>X@I-?6#(9BZSRxU
z{O-J}!HV_RnVaVlQF^l6f&^M(A&lrWNR^y_udHdP|Jzxk2Y;7{P*G7~P<(G%NBKDM
za3cM8K%AMW91w+ZVm$}ICG(f9xgo#TxZ=i^=6b1lb|TYwBC0K9V^bqU78MzWl;3^*
z7dlQBQ&U4tD#eCl5&eU+Z=tW8ah2Fpz4y*@&K~th;vT7!F)P?6j5dysT4YJd>;*S|
zv&vI+?byitMW0=s#S9n*sJ@=m^!H%?{KtJ%*{k3Un*gt;O`|l>)Wmf01)@18J0f;$
z|L2h&!jpu;#35r+tVwA%m^>*KY!U>t=yc%wthzlpw$3wV*_`Ej-WP0rC@8ebp=-D2
zMqWPDYr>yG$0|K5EiJ{7tW0%27Z!dLkt!`M)k#BK%q;RND+MJEsFcg4m<>+!?4&Et
znEV}w!vuiHN5p_W2mLeg@}y4LfpdakCDv}-WjP%VBUOh*3W0{^7QX7D38GiGoammt
z`+kx<=-To;#*Q5utEi|j3JNC7TCrx+D_<?TsA%S#WlC!;(^Qlci<hmV!F}^46&IH|
z3JMCM$Fr195Fr$fVDNyR`szz2%R|-m_g#N=!H$Gu6vL-vcjMwqZ>$<WW!Rq6hxYHe
zaOnn3Y0Nt%BC4rvgjSpb6pPYCDeA`uKhQBqE7MdWwSLo1?ik%^<{~1+%slo4h#90i
zH#5WURS*39TT+s){K4P;e8syDKOA}d@hbDyTgO;!D2Js)HbEqv<K(l>$;z4>wcuR2
zcB^tZO_^$`U!trV=T16<h79PT4(vbllVmWhEhSt;WK~qKQBXk3m#y9OuN%K~!EJBN
zSY%mB86w4)7!kozN-SKumPQWiIsVCMbNxkEO=_~sQae64D+GrH2}qH8DJqUJuaGJ3
zx0C=}dX&A-bmio?P*|)#yw!3V&eZKa2{c5S`RYLzitet?kzIAW(zExI&aPO#eDk!M
zMqP95hdbsg#i`qSNdk>lL@e2}k_MjEbMmc^-)a^V6vUEiG<nUPy@7&|j2f$|H(D;4
z`Wct(n>2-?el+EFsY20tXN?|o7c<L}k`hj5*nI0?cv)GQEG#V4MD$`|aq-JTOG>QL
z6KFq~8Ky8`v6erY`Ji63Z-vNorlue(NWjt-EM@8YCVy94Ip_ktyL!*f=S~>=Ou{Ce
zw8{iq;@L)rW9{0t29=g-G&etPOr8kt-xmmnKRaEdHQ;nY%&dU5|A40VX98NajWcKs
zc9_~zcr7VQy>r$DQ#O^AtuasLeJCj@0RVU$bq8bG5m9F6L{$Z~Im@Vt;I%eWuiY2v
zJ`F!|_mH!%%<<I!#Wc){5OrI()Ahs6bC&O$H)r|27w0V7`|J73wta2>;#KEVRn6&D
zQ4E8KbU{IZRa8VOksYCmiVCB3sbXp3?<5@Kl${u6$<)qlAbo6j_vdILZ>w394u>&u
z%Z`1ht!sjj#@xmD{5PpCzi1*^vDmv8=8s=rUS6J(`dM{#J~J~lH-{eS-J=ta7}A$Q
z;RuAFlnK0H2wJgr3nH;tzljC?`{Ot>cp^eH8q?QYI#~*~wk}<``>A4PF?P%t>$4n&
z;^Ja)+ih0_O+#+$)3XZ*=_eSPnuB11_s%=B&0~%FuyKUk^Q|{crS5rI)oV6wz46_L
zAC8ojvApfJv9UJV5T=jY9yB#IF#vd7=EU9m4&z{TJ*Tsmzzi^}%P*QJl#0zgcgomB
z#fiC&Xmgn(G&56eWBAd|**-OP<Y_V#j&Q1p6$ZmF46$n6R<<nea$25m=%>y0vyna|
zOH;FkX5H?=?uog!I)0Xa^kzwW?=&0}HrMV%UATdaGzh8&!w^DUHsn0gmNos7Ns~6F
zZ13~q_P*X~ex$FzJBH_;Mj<PbvPvk&hr!c|ed`d_vHn*N`&Pf!_C9&drf^K&TDJ>_
zTWVoQBjszB@e*7<zt2Q5IJ2*{r|IyW$$Q)py?8}MMT&^Hj9HeKmPSj7PG}#a5CUNp
z!7pb284LC;kB=MS)W~8?$H1EPuh0E~xN^{ik)5@B3eTM|_L&Mkxn$8Mj5dx7)~#Eo
z0Kl<jZ+W93513b6DiMxoeAYqB3^*LX!9$?Oo)B2GE<VRmwIRD03<4uZk~M4)sJZb`
zFvvI3K_{6oG5};WRUKx?eabZ$gj6HS3{3(OVUg4L0(ahVgX*?*g4Jv9r97bic2B?H
zeck)0e@*CV%)Y*>Ytzp%J;8rD-QLQG?6uaoYX7=<D-XUpcg3FKc~$E#TD0h`E=0ry
z1qBun>EhyI!OXIiL1m<+Sfj0^Xb8A{j3N?=fdOaIHl6y;I#W?mkt!@KlMD>oxMeqD
zR!pQy(1-}pSPb2}<j`sTx+7-ka%QGf=TH_EktQOZ@y^CY1l~Gv+z1h~lup%oijM^_
zY1_^N%F;q+X9tD@N22S;fh+<sOCdAErzf9%1|pXF_uY3-jpSEW3bcWI3>!9#65ie3
z?5qF`L!`ZSqA?51?8qMOlD0KJ_F4@`qUhJFi@x&WNusW<;Wsy2b>Y5>iVCA0L!&vF
zEsmEaixHc*?LjyaA(<jUBZ`mc$?cTMrw{3esAavv%#@$v+D$s{=Z}A74G~sOKKpc1
zN^44E1c}2muxoF%3P&{je)k!`=WE97DUZUqUI0sSYiL-?N^7i5YdE9{0g5FE<B{^m
zqM{;ITv2R5W7x*(ZHTEDr8-NBh!9mVboY0mfmyu~QP#_8+51Ev+pE>H7YGYmC-fdG
zVk(yU8U@24P1;_+ODThm9Cv1GdmlgJ$_k|*8nNNfR>V|Hq%%KDGs6^8Uwir`6pKdR
znmTdZ@-k-G(c)Z*>I^!OS$t-OOFHq`vKKIW_hO`zS&XVE43g>(7yeXS&}TyPj_RFP
zTsVH*s}&V&99>3l6Gj_f2&^qE<cf+4V{Fj{4TwgccU^udke#Iwi+y$)iW!g+R6Y%8
zZULlh^VD}&;ngCj^{Vg>?yO)i+<W())LB=_ey3g&z8?Z;t>rzF8O*6S`Dri+N=RZM
zq~xICi*2Mp^Lw0K`%m3z-%nNN?O(RKY%Q?5ZJnrk@4ZC#tG~n7H~hPSJ@C%ed9Gb0
z9*^T)%Q14@g4Ks+ELyea`zu#29#mRds)^#6$Fj0AnQqA~2_3d91-Hv7nA^t~gP|~p
z;Jx_HJI&9-S}!gxAprQwZ9O|#meq6Xj=c~<P^w%do?Wx}wEo?tDLHnqx^Y3G6e!iG
zE0>kAEG;dH3edbWhW3ZUFm$RVeas9)3e?s&aeZS8oTeOfyh%tT8pD7--DFn4g~pc9
zbO6-WUa!KW!>Dz=&*O#=lGCh4r<fH305dl$%RV1JA-fokMD@kzj+3U)2eusA{WLRE
zlI*p^;UXg92cMkgS6cVkvVAX(3}{Rv_|mUeSHtZP9BK*9AtKH{svi|?D>s)wsRl56
z*r2{}yPT}jn8_%mKtp2-s_PnINICfPHe>cwM{c6uPO`|2Y70Rt%z`K_6TpetS8me{
z4Nj`*Qmau?7!;e>Ii{^1+iG?~3Yjt^5g<gZC=bf%CuK}TYofL3*?S@`D`WZa)Vm`f
zUT}KXA#eyor#u&t83swzgzC9I)(p499MnqhfB@jjdEe-4vFf>{W=DG0OoWJvqEBWI
z8kpG!VQoFj%v5+B{jU>U@~v6paIg-}6i1v$k_cN7cnp{N>m?;}LXXjhw;bAe@kNu)
zem~x3LZ^g4mVF@F!0{~8)4O**+1x2Rf^*N22nHE#J^u}(?Wu`y7~H!TjQlAO;qc=H
zvu0Td6*`<E{cRu)z8`X(Nl}@RAdIQU014^{dDJAJgd|HyVF@X<5C#Z_sT-sxwn=0(
zP3N5IKk3|^UsqkWOtyONyg>J9{C-wfYufo4&YC|2x$CM0s}8)kVClLqS3N$)EGjBe
z@iNua%Qv(}3s}c|UN?067$Y67ZGf_L&aDMk_&yKoJXv;}<@M%iO&R+R9EOx4WltqB
zR)h!k>j}e<I~L8}wmaQ9l)1Ta=gDGT-mOaxd_FgnQYlB=ljAK8R@XsD(f@clxe0Yt
zJ@mBRB#94h+<9;v04^*n)NR~n@r%>c>~cFG1R?F@G~;tt6n$c$w1&&+)KkWv0j2d@
zH%*<|821O;=bR<W{zeY$(n%?uyZ1mfL>d}e1i-Si9?-Wtq!b6%?mWExlhmWzif}l#
zBCk^>G6O!c(%MUeXw0Jh2M<F^qi=h^kBy^|A9ovs>=D*cG)0<Ol1QtMk(psi176b&
z)~Ic5Uy}B|S4M7UEjX~R@gNH!DNS<013LAEDdqN8R<7LBUVE<@%X|3q;B|PRJ~kt^
zZ6;3$fshqJb<1H$68)0)K6%Y~t}c0+IAd?a0hVc8Gl39QF&^G|kdPJ{4}^EmPuL9o
zMOukQih@g$1cFuw+0KA^?6P0WGja#-S+{TF1(!~lFfZP-Sa8ayDcgk6#&JQCfK0mN
zyp76I?|KTaA(#$@wnk^$y5WQXLSb!OK2<h5&1&Ab<E7T6O{V~1)Bxb(1FzSF{J|#g
z<&rcrw`=RgZ7e|@dBtrmf$8I9QVAgm%J5j*L{|NOxbyB?RhKQ3RIi%b9C>=?g&wc}
z-)iFY1@jj#y*yrmCAh6M|H*@7-=T1WG-PvDrVm={w0vzwJPKc1*NAA$@^<RhH7_AH
zK&QAm9|3^JWps%tg@&dUErm!gvdzpryLE;jv8S}OC|Vp>rsLFuH3^A%E3(b$km!^Z
z5LP+^&*PaIs%vNl0bP$JFW-?vT$!2s_U;D5Ft*=TbU{Np<wOh}cA93p%h7Cny4X$E
zylm>xH3y+^WCr5GHSNCP!-mDj^aL`pI>#(+)-^Pz6?_53gD*Y1=faf6zI4}8>%gai
zwVg;Kw^N2tmP)x_n}}dp3N>|2Ab~D6VMGT9sLMG)N(LQhu0~izL6qJZtHE$eCo-IV
zXjuD?lGY&raF~v+F}BbUZAzb*g1KjAR|pcjpSbO|7`M~jM^$8-6DD%p8NzC-_QO$G
z&zOo)U8o6Qbo)q3D84TpE_c@$;@2$Fyk^Z>5ANI_Qix4gjz9m<7g6{rmHQ${pg9&q
zS8uL<;;P@ueu19bmhWD7-qi&KD^8`%qD>fWoDly407OgOqt?(N;8CXw1cQJO9oP6|
zSwLonc3*ipbR_og2}KvzCTikO2_sZmTB^&+%H-IwlXpSKUJ7-&i!5>~IxcApJ_ebL
z6G=@1N=i~fNRyjnR?BqG+w~RIb;ned6P-TB73lHC!sVMEt9twvGbxVq*@Q7ZcB6dB
z^jbs8#@w7NXstP&%VGvh!=OF;4l4-5@VXrRKM#a4Q3(k$WVU57T7nT4LZp0@#tF0J
ztPDShaIihsURW6a_((W>(2xRtpPRJSX^RpyG`4_%Ks*pssE=3wham-Wb27l-Jt>QV
z<mV^<U(_(9O&E`-Fj36nK0WiKgtqE}p;bt)bovwL)(UWzW}vwxq|?b1GsiP}S(yPq
zaCLjcnv&xbg3aoXAn3$c4Nmj8qK3w1uws9!jI6y-(J=vP6c-B+&e&MJ6_!$I_1F;z
znl;>p3t8?ASgd#c_X-6JxUynU2*yGz(jcY`z#z$4t^mM%s6A^mY40ti4;V1ub9gB(
z`jegq(GYF~hysc0)s>a;zDkqKoETeZi6*X@Q-5y(;%<R1Ac&nueuV$s(*B4Q!N9EE
z`iaZ#r(7dz#j>4CCS8BQ1)G>zo=TZTn=slq5zd8XW(vJI?ZY7SD%Y2;Ay`Uvpd=O0
z5(J+!Nw(y5im8K#pFr!OOs5Q~C}d_PZ)D@IY9c+FsyqFk5L#=7JVE|KYZCeKen?+z
zwd}h4W}UnD7L}Rdy4@Q0lUFJ#id{*``_FKIn3<`(v@|LN?e5;SQ=)G(z3*rk5{GLW
zxW1tUhSN9$XjN*6Q+A{VB?h4QG&7=+SXyKyK2=7-?RJ1Q>O11Qg(9&ADF`m7gW^6e
zrL~KL!4Ndyj=#b2adKG$QX1^{d7w2P{umoi?LI0Y1c+>P)8iEZ)LNr^mrigvjKeF}
z@7bGfDcvUpUkoX{3_>^(<Fv9wiJn2P#|5yiPXr&*TC*hyx45CDvC%Y)n8)ozT6>A(
zWIGfLLo>UIi=TGb3cMYI;)LS&yBA)5ngumr)&BL6Qlu9#Ccx4bI(xH)LrcUgwH=77
zk$%kH8|2f_h*$}G&#Cvi8Pb5ubb$owI^wJg$3hJf1ef8Yc+YxTZ%4sc2n==~8Cj7C
z#u3=3pb=HkG|xDODNXnt9zf&J=iz)m-d-7zKv+f59Bly+8Gr}JwUWmsj5bd3Js}E8
zOD!1+Jz*3~A@0))h(tPOBD>arA(f}-T8e2sbMkp-t>qM@(@zv}E-x<^qsCvd1CfJw
zx8&X_sslG@Ls<+6@Co0BAN4~j63|kLPAzZ9tW8(MvNDXz9scY8P9M#m!)KIaiiE?z
zxlhk7Fbv7*I6-l(BZ;QwAZ^^b2Zo?2txI}Obr=R2S~HZ^Oq5=RO%TD55*i$7&vz+7
zQgK#T04vipQmFAhwtA`7+5`%Zn{q9KAq2tcFu_2mbu_<i%>Bq-i>qvseY71<1CpDQ
z2?nZv{H+&)9UXiD*aRcqcbo2^Lj=Q+&@3Vy@!f)<up)t2d@rRRF^O3U3^w}r?`A9T
zb`X;4x1D`~i$WsiSaooNa!F@ek;`~lrp3K7x(lf(d@xwO835KE6%Y~3rUpZ?PJ3p9
zfPg^~T2qIt(I}!8Gi!%1)3^5kV#)$Dn<$Q-?f#`pDe-+x=Jc<b!H`10lqQ&T5ca%s
zIHZZ)jR(Ycr<d@-Sncppy@po)>&-X27Znw$bc6_P!f5034h;abV%<xPPV=yF*(H)g
zVQzO>st`aZ1U`K@>C=Y;O-+v`PH{SgdphO#aigAYs@r>iQ_qKu0~xn7X{97<#Iud!
zBxDTYnMX^Q2t=2g{%zlg1u}EKws6VH>xoF0m9cC~!+k6kThq03HZuI)guqIg*$akP
zxO6Qv^SBpZpP5%$T6#j~D77bc(P34P)NyM#E-l{vw9<(w@g~HxgYmwNG^5Y$o(XE>
zGiF}^?DM%nL`^`sN@sQ}K7IZjw|5)xNB`=ul|T&Ys9?!KdnutqbpnbZ3^Km9X!mj)
z3f9I+Nt!L9nl%sYJP@XEY<q71{$pm)lhIUa|6T&1JJ#NJKx^!$?`LY)MJH5lYzv*p
zH2X|9Y9jUGjyHa;4n}HE8`F2hdoRv>J?~T`jW%JlaUw=b$g{q7O$}n|Mfa7LgEBJ|
zVpjWWqhc}by!L8p0k7Zt=F9K1W+FOu6}O0>nOROe^YouJ*X{r5;oK6jujdQ0#W+n#
zt+YtUFn>fIPn=C9#9#>nnJqJ=r}lY{$(;MwR6OD<EX1c0wxlRTFc@1J@VU^lTPGQf
zskEFu%?y{*q(#d%sHlaEfxUZN_K~#xDR26t6weT*MbL-{S~Fsn1p-{?fDEG{$w4GU
zEEY?fLd9punE)sTl<VYoJ%t4a7}TMh+r}|qng$3I?Z}LCQh`@#9RtNnv^mYAfteAF
zwSO-qks0urirI`N&aHH>*x@h$P;A$d4VJx%I)os}($Z2r>yqV{7*5BiSJ%C(r4Tax
z=r+S4O+BLP5P(oso(S~*H-XYo0zr!ON?!>C4UL$#!0~ebjtI0kgb)-}F;KepJ~4k1
zKn$gEU#e-$nE1X_i8C(E=n#Qmu|m{}LV$es>WxFOhR1Z{P^d=U@z#A-jny!0MAtLk
zeZ1n0PNy1av<ah)6Bd}}gZuu`(k0izl!+3-VB2Oaeo~!WBns}?gU#~`NCZPq7L}Gp
z<LmiUR@@>cB2`vaCeI!_{I^!)_6rXi=dL)=f2KUx?XRNAF;at}j3eYR-V@G{Cxk>2
zG$2T1)cjFr`C@$<0_PPbW<$wO>Ce;vuy)6;)rP>~5kvb^EEeN*dmNlj6T9{tMAeFo
zaJkHH0-$u}r=2Jyom^JbBn83gG@;XQpyQ>V76n5Q5Q%KGOSv`PujTQZnU>NBg`+G4
zrRnA}dp#});$T9^m27oK8;SkR9jrKvMA>FDAs#$pt<yRml+tJkhCqbu)-z+%6>f7o
zT$!<$Wd?&`#79GNIx4{Mc-#;~;fEi-J9?@IUp@z9k;(xS7Z)2jzO3IY*t;Cd_pgP=
zbf+`}uQj2GsTjI?bE#iO4}@Z&3gF|F4oQ1Yj7A9or{M&1>iIGvf~8^z#lnyzv)VJV
zC~5EAj*LtT8euDv5aLNsOu*~#fS7{GdyLA;_#X%~O306{IUR*%6{E&zGYHh>i#m&x
z691$&sz||WdT^lmka5SG_gVF-dF0u-Bi?!Rt+%pHCDLdUMjIze{6<VHn7Afp>6z}L
zYXL(luui)im4hLcQ!kRuZdaXq>(1xVs{9q714Xy8vNAb-{P-FE^>>}s(h|CTpINwS
zZ_hWxfqw7H!#VegCi4u|Ff5_9GPKfCE2bkP5+5Uy9Y-cLG!Z=3Zg_*0tVPC+pVdd0
z$RLYbiY~4tNlVTiGn9ph4-QGYEKv&i(zFk?G#uk+FIsU?V*Q+KgGrxoSOWl}p=hmP
z2zWhCk<Mrl0zqqynz}}SbzXbcb8?8i+u`hLDMmw63ritVSDQ=_*~|<dh(vwso>dz*
z(D91HakWQn)d~XqUbj%1(->g^XlAOZZ2&XnqPSQjda~0GzWB^MKu~>SGfOEb&4KWo
z8SsGw8WO=5VFzE*$I_)sjUpm-;bqsB!XeLibkTE)L_9Q>u4-l2it^~L!=+QnP+jw(
z505_olJ-6pi`ANBz-zimrA1Bw#hPkD_0X)l0O<=yCGEWfvYQ2k#%QxnPpLcpy)xYa
zfQ|^Si6f(BRP?Ze40s)hYo;_Z{{Zc-+XoHqQ&?CiiAdpd&~lPe&_P>JocgR*r4_sm
z5B4-2Fz$HcKC6YpV<+|=`u1O@KNmPvNTYrD+c=>PH#OBis?QifJYqN@7)pJ_MtmwW
zDBxG_tFMHLMaxEBd(k02g+^(lLK=q`l}FDWHR$oZzwSC3R_KDmYWS18{Xf~UtNS!M
zFkpdksP|K{rqkV`(UVUhv#-{0SYRZH<PkC{SR*;Aqdn@Y3<8*hqyB9ITjQ##-sxIe
zTB?hSi^Zq(kO%;Xgk#f34CzZ<a<dV&thA!%T5EXRE-YEG5sQ{>L}tMM+jEMGjq>tD
zv=b*jik)=q694@#1zZ4V;>dnO5NBriNvZT28i|N@?mhseb+3mWDs#7WyvZkthZw>f
z5RO==scX`PAyY0LWY%yx9GsQmhgN!Dn!=?vY#^1nuGP)qgQh7X*;xT7rJ2%DB$YzY
z&OHZVS*rW1XH3dEk}W~1L($_S1su}oA5)A&H4Vy;sh7%X%`gp#PT2uKV_$oeTVZDw
zsj8~V96NSwZ05YhU+$dI`KN!G_mo;+vsHKuS6USwM})VC^aZC)VL>$ag2|J2F|#Nw
zE!9Wc`(}>rH&}9}Gmr=nrZd7r(9YUDVCY`OPe1KSw_iVL?;X+@5aI}GgY|5P)a|`y
zhSP9xmMZ|w*!y4CY&GvUSa6mzBkgMzBxwDiEl_L?yy>pHx&uIQNeO*%1UodY9dr@A
zrUx+<gGhrk`WznYY}{jf`^}$Q5n+u#r^m#%ipw7HC1;!4gwe+T%!rLWZ@>0l5WK;8
z?Nx$fu{2UK0tg1d6UWO?w=N2YY99Y6c!kg1?5G4GkwxWDqfZ|+^X${R-4duNAHf{T
zKNRfzv)%gQw|07dymf2#)7I`D?~45c7aIrrzh@lk^-p=YYpJZwzF9PS3#i37jTKxL
zX;xAxCg!x%R|yOdlQXnT`<zjK7`;aTz_4MTY}Atx*h4k7Z+V;|boSVxG8~SwXh*pf
z2_gRa<f}>=&XK>pyzr+*MWmK4U22@@{um<SWOm{cvJ?ye2M_HzB&De7*)11Zr>-K$
z0HhSOdE0JSmhL%n+`xY6Dhwn`cuiA`*}3N+g251p6azCvfKm*X(}BF)ELciy`Cpeo
zw{hGFBLl#S50}>%k`DCj-WklP&pc!>3@K^L_PwkaopO71ADHr7&!b8Z9S+BseFtmM
z*w_NY5NQNo7*5mVZe2RT($==tWYk96k<7A;9XmGm!J?|7-ko|rTekLX{h#%33BS{u
zR<<u$E*Z9>=$F|Oqq_{F=2+<Y*1^!D?fve$gNFoDU5|{eP^>te9vvwJZ9cpmF|B&#
zj~LUZz4l&!#_p)!ixw+HGDVf>`20x)x8X)-Unf|~+S<zAGXQKmeE6VXQQIT48x*UQ
z&$t93r8S2(s+hs<Ja6X$W~Ti7eDOso(+^t_OzJTf|2O`2R$8%QomQsN=kQ`n{VwB<
zH-2terk;G&;7eY=x9lNzvRcn3j5faL;L6HMSyWmY<zV<p#{~tT9^Ew}(bTdr@u|$p
zQ*<pwSk0Q4KW=$(aWSP^a&#()0wv2b%F0+Wvm9RV-R5zp51ln>bnp8okLq@L&*1Mz
z5bqz-62hg2f|++7h@Ae%UHXzYb{MxV-R3FXvnA{4=&l}b)4l-<j6;3@BWtp6rHJUH
zCF?ZKABHBtq4sLGr~?V_kk)Fb$3h}9DlRD)zXOa9FTZd+8-~znM|zpzaXGPm^DgnX
zr(RXLIa$T;e7Nw^v17-^s;a8Y6XBE;$IIB%qc6ObwS3*yN7rrHvu<A1s!LltEv-s&
z>BcLrs5Pb7)xU3dXstQrqzE${4wE)*+ovKi7Fn6@Da=gAa9BQ5B$SBsv(LWgRa#A4
zzGgFGN{iIVJ3%Rh+)f!H;B&#UVjF;u=8@U3aXf5cF|#Nwy)7t6ZXeLMM_PT7S~DCD
z1KW2UP>n4S_&v^ob`Ugu>*J4`%sge)+O3F0Vj|T+?L-92QpnEqQ+9?AmW6fp(@wd{
zLncRN5fLp~y7uS2GQ0n$eBC?7?-x8lPQyj*2^k9zB349SIrsu0qr7j;u1&8c$e21t
z3kH34{`|wHVeIOk(;J#~$}*?%kqQplRJ&b84J9)jp7iWJ$L;-t)28{E`0N#X*TB+B
zP#X23mR891WDCFaAcF7_d!M}KZ%&<h*pSA~ft~syox`2Ma7q(<nhs#q!3}T;<7Oh_
zWXWp>FB+<-s4z}+D~lk3`fvlL4$P+?kH3w=u?Uzst)51|!;6iz+l+6&ai0Z;IQOQ(
zSH5=VU;g6!q-rOdFxvP+A!&TY&fU*9x?J^Q>O}^JLTw+hAp{T(gNF?P#*Bh&Xnqs`
zN<Jqg4M_ub%(4?AE-E5LM2eZItgK8{R8$ycWo5G0gg=EQjG3@y(wT#%Paf6hk%^<a
zet*j7ZdXno)pcxMbk;C0?H?4gtaA^Cv+mlbCYSB<msaoTJ6F`YFJYlM#cduhYZW>I
z2O6MQ^lZy-l_U<j`ljIHrw{2%rw{H+p>PE0c9bZs;rDsynev(R*33mTuwSni-}+$Q
zlq6|99_6WJWo1X4lG4&rJ$Lcy>n@lus;ag=c*p)j4MUu!^ZTD-N3{iBHF!WTI2{hH
zb?O-ihiTwobsbi%+XmA#uOlL^Oi}QsqM}kVGxZ<Zvw$JH&s(%wJ4`d>aR7n{(U`>p
z`g9XgaCHBnrZvES&m*&ej}3xkVolV(u^!9}PD}?W`5&FBr`TFPuwQq0+%8sW2;Ufn
zfx7x8QMF<NB%uf>7L}E$?WMAWvw72)iDxm>;MogSYQvNw)v*N>-%IG-D^EHMa9w@V
z%GQ}78y_QvR9ws=dHyl8NCs7jNY7rj>YO!ew$Ba(GJo}_MNjMB&VLLJ!$E>5?J*ie
zgouiwyFZVw9C{%It;pZMb=6f(6%`f76a*~?1WHS_X1!`~ZhttWgLR6Z&0sjBfrBm8
zSbb;{B#SQ-5vRH)Dk|gleqyhI=dwZF=I>gnorZ%_{XX&elQABU-CKwlMXFmutB<nx
z@wN=j%ZKC+fYWejowkNCWZCMsw8P~*=Yxe+7Zw#2sfvn<4yzt2E@lBDE+{Cll5=@a
z;2LI^(}lxLwc9T1Ul98K_-~;l8ca*MTWJNq(}%T(Hyhu6<33Be%!_W$pZfCHCvGzU
z@Tav29WNL-wIYmETwE;b>gq&saWS8Wo{5r@611*SKLHU4ia+Q|QCwVn+&^#FuwhhK
zSg22h{yrk&GG;lR=-~YITg%+nTzPBDzsnRX%V?8_MF1jE?YR0%*#x~cy0+@=<oLeN
z!+}^(P++w#cLZ?E=aTrDYJHHFlz@f}1LfvcQht6umzS5LsHjk%b~ZHvXaukWKm~w@
zSIm31b5ImKsJcG<b@#4wwaeNim_$mqNdOS44j_@$mdsM=x#wEUOiw)V#JdyDxnT8;
zU%FuU@{+$RfMk2Bg`EzE_|0El)PaCEaL!r7-~3?C(woPQ9rJ3EfamAutM;tz;^JbF
zpPw%Z3JO$FQIP_G+4EOV%+B%OXPV|k?^Z6wum1Ra<a>7%nO9vnHU|8+;$pH)GZwMt
z_U)PX_0F9#siv+GrfH;Dx<&v&OnYaJo;YsEln-YwpLj0OyhLfNN@bs|TEF$4H5+zf
z!<OCbb~)4P>rqPc=+jRlhhc1d=7}9U0nmxGmH1rF)#9iS0wS$BvjokImQVx)1ORXe
zfYSf1pdtf6C={LBt#j7B-MZw^?tRs8I?R;IK&4@b*WaC|FD^K9<g9sDU2@Judb^^c
z!f0)WKMlEw`I0NvZ2I1|-G{JZ?KbUpIYp|$pm^K8(xZkC6b^^nxnl8_P5(8D?|%nW
zTwE-wtE)xQ;VmgC;RGq<W8Ie*=Dd|Pz&GIhfXn+;&HA!6wOjD#`A?~phc-yR(;HV4
zYR7070fA5~tiLku>%y%a2diqfKg!Hh@(BlKZo=M2Vv%`$GkbnD*PTsukw%y@b$ibs
z@%q~L^n~+9o-<?aqVYtuART+Za^=>0Rvq4ijkVj^ZMxFBADT6f?mnEH(pdk@pC8!M
z+TJJ6xTp@#?vv5&n_YaJ=uog04w2ftOU)WyhX?a_FT?!3%Xoa3QGYFd?zwRV1qF>|
zWo0sX2B#ZvsI07%1qEaQphYV-+^!;4<Ak$@zrgWKET4e6ipt~l8E%K`o!yQ5Km6*b
zYhP&!H|s~2y&y82{*(i^N-G4MKCG%<Z+!QS`>aQ={Pku3IQxhHp`xO~;-N#ixVTuH
z$TQhEMM6t}QV`9-aN^=m$PFkhEj_{4Xd${~TjCo3M;)((%9v4G^Y>7<uHWQ|<0ZZS
zA&?OOl=}3hs%Q+{tqVIYIv?Rk?4JcU-yBXv0Z;jvR#jD1W*DBYn^H7*&HJVi#b=n6
zm9b0+iF_idPyC!e$w-!zl+dtY!zed5myn;2kwk}9y!VywHs?KfY0!6muDkXr)-sh!
zdIE!qbQmCVeN6NIQ`UDmAa1+uw%EL7>wbIgq>(R<96kW6)^CT`<AP2jOTf%941rio
zi68y)3H`IXZwy>^!C9{?TeJChGZxPJbwNQvQ!*2fTUnVLzrn|n{BM<!Bmh(y|NDxF
zbkg9?nz!QIoSe+>K;Y_4+xF9=Prs%YF5Q4&IAXY64xv6FtC@@nA2`%l*}Yp<^z@;9
z9q(3DvD0CaO5uReTEpjd(cHyr_3HII#jw+QJ_KN5vIOO`%C5`StZ@_!A0GW+_Ok1p
zF4uWa|9iStnk5k-^@B>o=W*#XM-CyaRAqU2JPO=aXZwE^tiy&OA!X`)ZbSexX!qWO
z(3%I1x%F0)h+@oaR9033$o~ws1yloEbb_Pm9j+SzV8@<=^9K*;)im~uf&MK!_OaXP
zNO>=L+)gZAwHXVl*7AfggCD&2-iJQS&(9CH#WAg_Vsk7}Y-Z)+OI#k$)ldKX-#QYF
z8BT|ZR5PABJ}yX~J$4uYV$S!!Ulb}UE0gs3eoko(DUaw#G+}R}NBd#t6rW>!W75wv
zx@BZ!1f;jG%W#e`q+>D&XUBx<wyb6Y%2vFAS-X~K4J`vsUs~fcjxHf=iG?tt^I%<c
z`lUu~UHxyqcEJTTUuBl1pYVM0^W#1H2b$_Ddt~LtPR|=`zQ1h_JETdek|&?(rn!5n
z^qShua!5wMhX70}FE2-%?0wl9M?t~x=!c7z-{|sq^8Zy)t{5x{sb^bNoXF|1-A^Zr
zRb_d3`N!;i@{HTlbf~gVM)%N|uEX8aHqK;Miu*Eo081&w@8><Cp1J0sL06qI@rBY`
z$6QlXR1~YIU?V>tDFuO<SyWb5ii96%y-`syxKF3ve{*<T=Z2hNEMB&04-w63FClHa
z?NQJgSr?8U_v);L%kTa6*<bxrOEjpSS^cWWbOloGvyGERKb9R_Yuxo_iS@`8zr1?M
z&wlgbnIlj8a>B1UVWiPG6-M-tVUP;=5%c?>Td;j^6EleD_(k6|1EyiH42Ei=bu~X2
zKYq;mVrEf#ociDhOl(LXE6afiXH8$QeQ)@9Un7Iq5R!C5!yet-a@T|jqxPPtC<{JA
z=%u*0Sd5!EZu$I;J7@Wdt}O_^JHz5|*!Wc4e<6W}1{OuviYA|@2^%&&`&lC&aEg?n
z78Dd%QSyGHd*{r**Ea^ys2*9naOLlwG_B2LW5&?F)+Ld-xw);054R<{*qR(A`#nGu
zoKy9{VPR(F5*<;@PHAjdvQ(wb&z49RGmAeL6_x$G^!|JA{N`0>-ulBosrK{{B-I5i
zrNu9P_YAMuupM{Za_x_<EV%IM^Hy&7^Typ<{#`^=cPt{^>Y6_>di~an#r?W>&6?_R
zIc`vj$8X+o0MC`bj}PW9SFxCq0lx<^OQ}!GDkKG+h-ll|joTMraL(9??^Z0)49GOZ
ze!zhI{i9{-nZN$%ti>xf{EdiiZ<SGH0Gw2mEGa2LWo4zv&(GIH6n$lS<(a*D<vse!
z+w=6is&(Y^x>F|Wf(XG-1g8(}D|&RzqQ?4`X<yWtSsl+8>9E`7fXnGXG-g3cYV$Y~
ztr<?IDHc?%(YJr~vaXNZe$V&EKk>u^pND{0hgPAKmC2&Z3J$E<ux<AFQ^rnx`OVpB
zjnyHFJEnhp{1r9&Z~r&!E8n={pG0&60F`h|kGYqstE+kJSc?7ot;!)idv|+!#;j#L
zbM`X$yzZ3AA`u}HiK2h+F5<MlU8$)#G!6LQ6TFc^3PTBGxC1|1w|4g}6fdXX#HNuN
zY%;^Cw8~`YY$ahf=rFd|ZpM<`E3shLQoX5e2Q#zunr=ZP+D#VYLN6MUg!=L1+l^>T
zc*)P2%O6YhsDH{RskoXcfi|yMv!m+#fs@XDZ`&M=bnHC|C}#PGIsZ^kUGux~i<hr|
zWZbAB-)^hDe{<HXaXmA;{O#p+@9KqnmkXc6oAP}TL<q*h7@0R%baUlWL$L1kqwPHr
z>EhyIamD1xyVkDRHRpoUrd;sGrVlhD^?j+C;gk;SZ9XV}`0oAck;{I0*{VBVp1!<r
z^*0L&XjifVtFp3^s;jGcZDAp!)%BN`ms7$|I#Q|(K)*2Ot*oJ$L%!{i&L3}X+U<X=
z^0~<WP5F))AXkqQz2_KOCrJOFXD?dm{oy&c|GLErSud}D*T{4Qpjf3&8XbNt+PA{E
z=dDufua}n=Rju3{C8C>{S(KENoDkpMIO&;1!vN~)foETY+vysTUMWxNWz;GXMfR0f
zV4pv*6Tr7i04hCR*Jzr+-hB|yyhtu7PA4Hx$dXl>k#+4=<MtC40r*{F0K0VxlpTrE
z(o)SWO^=DOW6sr+CTMKiuHbS3$2yP`p?7r3w*1#!>#Vb4uTH%D{JkeCV$=~(l+j-|
ztyVpE-)%MJ+%hZ_xa?2$krBU`zjE)}CW0?JY4PmSPcN!FI&#)38^-13<tQvH<U}cT
zYvVvkBf50yQW`sUY;5t|X@eY2qYoN4G9z_edIq4SA8e^+;G<bjpY@Bw%F9J*dAYjd
z-k;t(dU*di*G!#=|GYknvoic-DV1)SAEXp;yPfpnYZX|ybc6cF4HpkQf6C~;jTwCU
z&(>|+@m_Nz{9#K|bJdPRO$Tnix}g4OB7M#|#m0C3Z+sxv->I|L8yMzx8DoT?DN5<l
z;V8T3&0USx-<`{gS8UYLs3p7}mvlND(3;znDN63G=1}Ctvquk^)T>)(95`GDhnZR_
zoz@y|mlNwY?UX-%@G14+&u_hL#kwt7>o@NGK|#SeyK(F)2@L?V7p(Ylm%L7oE?BxD
z^P#_&v&-eAbV`$m2vN&Ym!5yNAn>NDMIX#d5MsL=^)nE))B&H@1-HvV;b_g5Q*$JY
zqD4D4I<{@wo^WE@nAo-^>e#k5Uy_b(Pi#+Y>(==f_ieweS}&_=V`0eTFrsB0RJZ2*
zcZvD!?;^0{xmea~*ybV&GSh?^QLgLA8gA+q?>DKKl;n=G_fo{;-Jez`=gVYCPB2tg
zczNZFeCl*J*&$i|&tB9(SysMmNsn_=8P4-Ugf8grJg8Fi`%G}9!JwDB(c}HA6A97g
zyyCJ94Tq__*gB)Dx522F^ZKi|t5RtZ-FEir_sD}Z%t1K1@6P&GjunxD;?ZwmmER_|
z(hapixcoh}B2-l>=YcH41gea&N!a4Q6o{+!?VJlc^sb#mY6&Uhu@+-<BPG2RpMlAv
zwSrQGr7W9$&$*8t$dd%<Yq~8b%epXST9(C5cbu025VbdVH%Qjcc-%b|y-27L3ykv*
zcr3MbYfQhbzkX~5?V(-kblBN1r)L|AGSShk-rL%@y3RKff-T)&H$J*2Ilj7X=sof4
zA1(s?Jqxpa*E=M1R@vO%TVE00ixQ67xWfqxh_@_XBA{A)&GiRK+T;J~lkBf)qNNk-
zF*^AjSf70%1$uwAUzMb5)NMX&{E1o?l9l4NG1uIML&D7mUCz8VOA0u~;#I$kYIns|
zXr(f?opK<PM=S_<Hq$`W>b8uq`@h`mFd6)}Z0x@+EQ&fZ&~&QLIIU<+P<s2l(Rue$
zS$!Tf)BW6?HEx0SgKR9p0mRJ|$!!Xh5;I5!YgOql=~dS$=>L+_x3AOxQ|Hn4R#T@0
zZf9grf=-kE2|YkF(PNnt5OBSH|88z&)*3xU<?z-Mn18dEGS&6IEqs!Ht@}eFof&g`
zqeW)(VS;rU?pVw4u78~wmLiaKJ7}*mBcC{EpwboqM+gz*Cn}Yu25^5s<F^3J7oMK4
zs8qU?Je2gv<e=;>UIzERF^9)skz8_{3B^rh;^PUciCvR;@-^ALS}^VSk1`tF`KP`Q
z4N_8m0e1ItVWj%Pcf~0QAPcU=DF)UX6jFqml$D?WK6>t$WtY7_q_eNe;~rXEi#tw?
z_fNuDZ>1;EnBHx!JCO$-3EsA6QG4&{DSY?F7OHw13$%K_m*?c(8Y@~f!zd|VjHQwB
zY0{3A#G=W3Z~;S~<8kW$`zYK}{tWwmjLQxmgNY5FGiWQd??an^+J5j|{Fkbxjyb{w
z5YsBhd?K<rZu@?+eatw)U5ulrmQGQKV*RI@+Dj(Ls2)EvY3s21wgv%>%rQbC55x#H
z{E>zr^%`mG2|{!+F2Ut-+=7@CwFzD#bxM0j{g2E%u8iMdv;Lec4YKSnaHW_Uxo^7Q
zvYwv)>Uq+qW#mNoWhlsuUhs#fp>|WG=#AB9ln~xWSl2<h0;4R-Ip-hK^QWM2$a!j#
zAm^G5+}l!qISUIb4>udVm_Zf>Jlqsxe>eWkd*?b1#o<;gD^>~$sbbjNg*v1uCepC^
z=-0!62qenENEA%k(3VpvX?67}LMNFL!AnoU!y}7Es|;LskU^1ND3{3N^KiT4fi;);
zL?$S}4>x{ldIq{v2};NUv&x&rehf`_ZLM*?B;F1Eb}5@+KP`>cc-`DbG5sbba*H*Q
zh}Y!A$BpLk<MFyc9W^RGM3MZ@`f0G2Huuf-&PQ-9__etO7VU!H<@5NGdr$6V+J>rm
z4HLdIEm??ja&4(fP-gYw?KSuI)T!s5eDiT`N0SW8lE+YN;m>b)lT4b!6RRp8&QVTE
zyRV(J`;+(NI#t0eaj{=YmL&S`LUPpDyBTR15*MTBcoZBKefZV{m`qA4P&g`08ckL|
z^UPm3Q0p6UXD)c9jku2~ni_0(2C^_m>x36H_QHF1PPV@jdko(+W{LTjpH)adNY^gM
zD{L6ll8OXPZ=cG9ZtUc?jlRN=VmtE%eto{>areu4{}@7cxQ!Arg6<r1FUMW;=pLH+
zm8Q5t)6;nLt37BKa{_uC8gu;IPYhlG%Gbg@;`Ec&lnu+L8Qd(Or=|TQ`qoohtB3*o
z+R1V1VN)Y*Y}s#Z@%=i>6RqSjwXRA%kXK78;x8)lVeGxw;T>m`4X7}=+C4>!V<vE$
zjC>T#z_W6<T}2MUp!y?PECDfs7uuhT?<pG+cHZq#lmY0Mk|dxEz#HJ@?M3+Bd;xDB
zZOyvZyHp$}HGRT)f6PRfX=-cJDwAsZZ^Uxva9n5mO#bQ52s;++)Q)lRqse68UeM|F
zOKX4qBRKtTwbNvB6qOU_QUYu2#w1t5M}CGI0T>$>@if#2LP(%W7#>t&5p$a5=0JHf
zEw9Spfr8zXN6q5L6Uhhe?nL&$OEt4Mz8~gPnV0KbL=#~%KQPBa>$ZtgXcO1vq`aG@
za5vVo0KpQl;eGBt=ywJxpgW;54(TA|3YBX+tBeBD<;dJ?RLcSJ&yVg&k=oTbu^bS-
zK0kh^oJ{uoLmQ&$3&aPkxkyUrTK3--POM2fjw}(mkY6(4dly7{){LuuC<urgX&Qrs
z&{Uyx*P*5pFfv8V<K>iEfXeJ_g0I`NU!u%;8U|nI8$G-a6FFCD<@7!be+-T7h9G$i
zp*oeUJD<4w2ZMZK@;}}Qn=8q1{T}HKg*$QGnVH5ev$L+Cl`soaL!GG*9UDjqats=;
z#W*hn=P1y)z+<Gy<P;p8N+((PwoT=f^5P7J_(0J9=_qr}%CEpuSEIGdZ-1XEcb`uK
z%yH7g>bxSq`9Hm&lbQV0qqsZv72IP>!-BlDa`2%gfmAGh`9g8>?%<OCE-CAB)lm&^
z(R6u*6pnd(G%&O%8hmxvF;(AkT-TXh5Vta}H$OaBSVWF<E4sQ4F0ocMZS+cXv_;YP
z1g^4Ee-}=d4^AZhx7%4mkh*21o;?!MBuN`hIU-ZIdI^5r928w?S^V`0fhvl40zIps
zG^S>9v>uN(ox{J^)BE|}>w4XfW3}?<umoRTJaQ4jemQ7>wd0D#XC~{Q#Y#!=v${Am
zx5k}NP1P3+0WiT+<HZW|uosP3&p5L^op>xn0Ac9Hjbp$yu*%`)3C15;tbcBJUIg;7
zDC~g$Izopt>HBW#2l2J+-hZoiWyN0{P7wF=wNr}VZ9Q@w%y2p`XX_CbWO8}F6eL&8
zJ62rhh`!j|o2LyPe?06E;^tgcs@Nz}DLG)%%dO<yTy3Mh41a%sguHI1KJcMvjEzlZ
zJ4B|Pt7}^w!sOU7OL2~%?NRF^)*l<HkNj4O4gb-DhNYl|EW-bKjTj7E(AclzZGUNW
z<w^!>E)HDJ<l=h=O_#qPqvqfKR2sB*?eybSpq|Jii?_{&g0#x~e%g}#M@nd<y7;bi
z!PE2nPr=s`$B-fu#TA}<&>aC#=srx%;0O=n7wTtv(66%lNnEox2!&#$FgAUW9dEtC
zK}JzRtgL%QGyt!ms#;zd$(O$CQM2MW-u_&>!P@aOyfMuUxBQz)Uq-%^eIp&g>Dt?P
z^KHawYG?XwZE13a3$KiNSTx#ePt>mTHr&qF4H>O;^?BIpE#Q7RlPoTVgg7oQ=??=S
z_^3pd7pm`k+;dPscd-tDWl~#-ie(*5*0Hz=JG1;ts$MpAoRdzL6{p<X#_N=5-teru
zJgXRfU;$yT5&(5yiZB2@LJh<yr61{=bC8H}&<8w>5zOfs1v3TJVVJN*jB|siP5R_i
zbwuO+C{H7;uHM+z5&~~Kl)|I?SGJ8@`U}4*n0h~Dajic-+Ei*<xdau;5GKFlh{+&x
z>O%(WOH$=8oE#$Z{0QmOC92I*5cb>Rn)u<y&_V3563+Dq5V~2XE~-WC;&Q|!gpyJ(
zZ5ijJL?VsPOWFoPjNjVNq7@Fh1SuR5^&Tz@|Ior;C}(>VXP0}ZJH4hYBVIeE_8Qkx
zHFj@dO=iEWTB?TQgU1#ZFPa8w|Bh22U+fqfde3m}J-%P@dyTZ?Q0y-)E$vjp5-0gX
zaYF(!pRYFj2v~ajH*6)}ko``lkHV9(y>g=avaH~sEn>0MW5oibDgC74WQP#a)R56p
zUSQ))s;jHbNFBCrbk^pQN&Ua?I=Y=cmkuTz7j+q+4H#f%xZtFURlg2*a2I#J)M<Ys
z-Z$EdqpG;Ax=TYF8KXa4Iq{(JbfN<~IH$MM*R$0a?5GfhWABbak!G+0gZ?GnTPdzT
z{z|9zfyBEBb#adBW@8FUx}Dp!W5$B-@jX}IURnP8_r_u|9P_QmbL|`r%YIlp&`Cpj
zyCLKA$I&WhmSUX(eW|_j4I#wW*jev<3+cDM=PaE?#0<++(b}(MEbjrM)dOK0o+v#a
zgb(=2hH|;8^bmHM4SC|crias^{^nK4OFN-p$+sQe8z%UFwv(cU-$M@})GMFPo0egL
zFM59<LB3>CAjl9Rj!XRZ*_|O${d=#s$@QRWB0nB%fqU<C;gpT=83=faa)|uK#B9mB
z3GAnzWAL0Kd;;N078{&m5Fu1cwxEAA%^vhtsf`os6O%y#yE9W!$4uE?k4SA<ggK(v
z_+ZYmhrbT`G+noA9OO7VzqYy0|2x+XY^RTn<{ciLA1g7XL~1nIYfmtW_3)8*<>+{$
zp*lC&jHyTxugxgi5A{#N*AvIn6aR}S1y7|4mvT}(L{#q0Lwmd%On{Ck#sQ%T$Xt^H
zcW5Ibl3}n72h*F-^AOR*T1~^M-$gDEqd6*+1)=~ol~8Wi7F`bX6|{|n{MJ`-^|wUY
zPxkcEt`yJNY!&gA5Gcye3056^i!m?0X^Q4ff~erFt52JZ-Pmq^pQQ2jw%Ki|FrK7|
z>ONoTy?&i3F>wweaKJ=?)DXjWlk&0>)aaY+jXC}QJ13(r)@kD(`MDS_r{dKrEvN2L
z41`EhyE{H-K`)JqWIiV#ja`}7n;)iJO^AVy0N-?8Cz6ObS8`6*m#WoLq7<wP3g58V
z4xuZY{Qe{c^a7`yqIIZ?djntB3v&5AE_&0M3@LGY@5v`;6jgN7`A(AZPNk|+SN#g{
zJump>5QK;DB$W;ZvW@{#7ny-#!8U(?@&<hS*CVZV*dFBX=rz0hQ|2P$w?+y%`_983
z^mk}xBN96Gw%+%qJ^scS_f)<peGE7{TvJle4*a-}Epj7yzkWJ8o(LdqQ4|)o#kk@3
z!ASZwEA~VF;_fPHcC*vm4-10N^=~HnDY)hGL_L56%RKw;IA#SNn`5~_pz%CWYUrjB
zB`C?x&Q8bD(z4QVDT-H-&+<Y41TDWTf9Hi^(!+w9nAyGntSD88gmNJvD?JpTD%w6k
zl0>y(fdveql%3(jRTN7XzIW3n`(nC*)(DE0)6~?|X{nT9ew#Gz;q0}zs|m`zpRCgE
zan9-3YLP8Hw<S}L<LbGy?M8P(ykD{2^gp;;B8*#@uh{Z!m7{FYh>190mb+Efmh}yQ
zLNmaoO~fhz#g&ZnrNp^Opc54jSdr{1n`2sqr>k4-_NJa1E9&-W(=YaBa)e&1WjA5N
zKtq$ej`NlC<YR<{gu>4jn=BJqpuY)fEl+q$;>z_<vP^&lFgR%v{VaF-%Ncw0U0~mD
z|C~sY;i<_3-L1lEpdnIY6ar6UzdO~c2c;hEpIU0Gs`fBPQ2i!OZoAY1CLvXmGAttp
zL8&VWQon4Qc?`qcE1)<R7uhI<Q5F{*$e^R7pcy=71)&mGRJ0AakVX>tG`auy)*Cez
z3K{6@`(eo5@3sGB2X}vE_!cB5hP@RG41nm^BJ<KmzdcrX5z?ZQqrG)cql5f5>wCZU
zM>BpKZ6QsW&>?qWTKq_yRFg4C&$Z=|D^2v0OXq{j7*)Z|SFbNuA&G#?F<8;knz_+w
zcK7c)AlBS6WzE|P0)O0p2y)|d7<-$J2F=#zdnq+i64PM51>Uvqsl0S=uT)oT(cNA0
zTj|IIlPhEiQI91m{Y$DBWFJgV!1om>w?#!)45nBrN>zwN-UPB5vKM2>9HD8!h1O}a
z<_Zg{>FfW#;hv?KuPF4tsBF{UoPOR>^Q^<u<r}(@`XCcnonsgOfQN_1+?{hMXxK?l
zI0a)8XQOb@ti!hm^i#y%Ea}oA0vdh$LvI#@uM5mm)~iKls&KXz?xzcZkog0FF`yA-
zZ`1P)v-u6QOc<Ytwys{^!G?*+$?3N@Uu9!<#3_n69Hu_r5+y*WLnp?!M08<Nhy@Xv
z2aqFrIJYw1pXPg-=qE;pTTdc$$dnezFYib|BPH?Y#N>Q!4W+7)z#VJn^JVW{^L@oZ
zF{$xHDVHT52F%PFZ)1L4NHn~c!-kKvXXLNZEiVIVK3Q8ltBJ^~jF{UKT#rlu(oE6P
zW!T!{NH(v54~dhVZHLEtxau_~P&Df-JW;T}O6rHyi|PILcQS`4ztfBb7qU8e@uRca
zP_gvy=;+n=b1#DiB)fK}`Df|uEgDMIl0oo6<yi9W?%hjat$U`=1{y1dQv9@+ask)b
zBN!}TI*vhPZ_VXwvCA0>5W8Ex)jr6x{s@2f-xf_E*#7Q1^I3tei53tVWU0S4Rq<YV
zZuS|e@3h*az$@fR&El~A7$AvHDW0K_ZHg2n$y{`*_W697^iF9zI_6X+?WVvFFor0M
zj%G#uxL<B$Z9EKVxtjB}#L4QhDI6?q5_Zvw(h0KW5fvcGQ;&&e&JC#YddydHbM=-P
zB(>K5O{8CrT=vf*sg!IZAL4uSBl5*#OVVnkYhYu?u=@%ZVPQ23pBBfo)nt!~4Ai6$
z5TY0e(y2xr#)IdB=jg9M0~LjmvZvPXq^9QwpeGa#zkom^0_+|im9$=$YsUORTDCWP
zow#=_{P^Xggn$veMyDjzyc?=~ukEQ3!_KDy!Q%FY_bb8rV?eb!@|H4pC103U8(O(C
zp5tb~D7T)u`oTfUNJ4vCeZ8{(2JCOI<t(uC(?#?wZqIk^X~jV!c|e*d`kRb^OhOS;
z|A2zEUt7R`&zoP}og^=xtPMxmG!}IJX8gI{o3|W}hhzsK#-C#Mt>7<q(~HK9nCPIK
z5gQ^eh&asQXnYv2)e0GGtjUVmjtpZRp%t$_kKO7fO4uzib`$HVZRLOOEeaK+n+I!t
zGh?CT`JLrk12L&_6Lijp&c&riu7`63u7iJ#4&ryFz|!^(j=mOm?Z9W+n(G6ekT*-8
zKOM(?>l0kfK@VeHg3_~76oZ(z5Z0UP(NWARReRb~`CF|;miJj(i-@9r&YsvR2cGz8
z^Qk|~(}kh(oxIa_9%l-si@O|`Cbb$m>$<u&YinxGxfX2l%y5|e&rd4>$`}%v*5G#`
zMm^zvuaS2<(ho4i$d3dy_Vcr|p@(tvuMUs*t2@weK-<?RNO0(3oU&{M_a~52rc}Ar
z2HCu}E}uTj{a-sRXf~gHuO!d!DNp$IVNnQe%LhuuZB?;A6gt<9FJHluX}NCs=xMQw
zQ<;~v>pm)b<^1#fCAmnuVgWE9L8zgriLKw&y;tQ-*LaM}YshfHvn2!~f}yPm@wn1W
zX$yQio#Cg9db0OF^g{Ac)&ig2!zFfZn=ok!p1JzjjtqfD3WB^!a1h{({f{C}dUGoE
zTh&w(mAHUFatoP0;-~5>e8Xwu^qnyh!FT0t!S45soM%UtJU-tS%-ebVxvXodCfQjc
z(XYWvrOsoOQ~r_XcirAy)IGLO835nifu8;-2m&I6@uH{&PLY>1(=Y1ywmqMjSom;V
z<58F*nZitay4qpO*<>SYO(<Y`@npLs{>nFd57CECmDdiUhokO!fWF0(_hLuDPfY9j
z^LhG%A9qYWL9qtUcBr>LC}gMef_+W6ZNqR<tNznv>WRV;D1(HfJaG4p8I3wj@p~ei
z?c9p%={3<N9?NlYN(tBGm32BY683CLl3SeMM47bLZplx7WW(M6>g&w@)ljrE6#LLJ
zho!ARQJusK3LO|S8dEHa9xgYOWQ*FFEH98;=R{5+;x^G<R^YHB?DlZ;<(L0?@N2(S
zyjwA2LsovCofa5VX~u>HJIHpJSf8Efwd3-~xzi9W5ntp+jbb1+7ICugQcUToSo(J%
zxS0c7F&^OaEwUx#wG&vj8@)gZ4|P(zXh+cd3l;}>%g;$$_iC|GZ!7s$a5rvD`jv$z
z>>qsU`YtDry+Sx@lrFJH7cK$xd8BUH>)+WdjF9ZNc6#e~J7Lvp9Shb;;ZaCW7-+E`
zTbC;)N4b&uz~Yj)`<uIchpQeq_N8|loVgNo_Mev5d0GX^DgVKR?IOW?nc>3xdWp3%
zL*2K-_fwWRV$@Z@@uuH!QrA~G;{`bkLz%#z8L|ZkO6W+g!+3Mt-8@c5pku~)qPZ+;
zPi@JY2*}K5{^1mEg{v;Fp8j^C<UXjzP~^b?KF1WF%lwbes6ZI}fk!s2Z@ec8upyV{
z*CcIx!3@6U&&{_STV6Lc`7HVJhbfHG+f$EkGqj%PRHljR!0QFH<?WwF30B0QM)(pK
zBxg0MG>jxjXgf+f=np=0xws%+C>g}|<cXt9JD&Wv|BllGcnkdw@DE0&`Nc{F3^r~x
zOPk8eBaJ=R;?jYVZ^jF&tFHZ7>asykALd@sggst7R#tq98KWv7xd)`7%S=2nCaWpJ
zas)@?V2b%lB0)2N@N1vSLo>plZXc;GB;cp9@oX}AyoZN}+05UCH2akRfhscAk}p=Y
zEt>jHe^d^Og##1-kk})cNS`oF?k}Kiv>_7tpRI_?_q2aM3}*=(0U8Stuj|dDrsj~^
zDUQwF+<aumkvZ?hcE@#B%z^T~(Cd57YvET#CQG7mgoG*puzTx;k?0vLO_^BQ4}aUi
zN$a5VJ^wbocKV+-Y40`d{^&|>BA7<8jdt!hoFCkbwTP`c2xuEs`SkVRCVkzK_zHu$
zuWV|1J)s_iHPA9H&^wuS>SV;m{2uQ7qLDL=b03O^gAmss*iD2T!+xqZ;i9@H?zr0&
z=e(VD3z{y-{uT^W{^tBoOk?|H;CMwgo|N<92Zcmzn)X;px9tC_mt~2W(Xg|`R`qjM
z_wB*wIrcgcj1Cg>r3fS|<SF)hSa3C;Wdx-QmQGe3V_NS__X=KY%9$%1pd84c^pKN$
zUfqx=C5^xwowUp5FMH*09K1aaxFG$Tb-O+cb9?*YwOS!zReG79P+qQ3O36q8k4H{H
zHqI|v^uyfHFfWtWaw1AU$7{M^(_FF8ZUT+nPDZm9Q=nYqIoncUbX2t76s^Hq%X605
zx6<(_`#OU%TZ;HMmuIvK$Bg-(inxG4U>-89O6OX5RIjPL#!9}T{Scq@5AWvQ9*NBL
z{2$Hd3LmKZCt=shLjR?|2|BzJU+gl11f1dIT5}8{Ku}~5WaMO~4qv9BLi@PBBx)5z
zgMXjaFxr#FpczV^)vs815rec~kfJ2Mf4&>{I)2pF=pDe-2u#dF#^rIpB*Nu?&F(ih
z4LWw6?PslM=NhIz-{nm1rSWQy{Stf%wPmnsv#qqJNS9f295JazVZca%!;k?}gjSkL
zaA8mben!A_I6qC9eq88czV!7-_u=Uud;Ss9(c^e9z6Da!l!_%Y&eHEd{A3S!jam}z
zJYHyV%n=UoUr(9shE&)#WZWVVZCP_~J=M!mO+E9k8+tP<fFdh{4kCk=r(bID;`O-o
zSseP%#mq`Rj?EK9Wy$3Zn5xdsCNR>CsRn~32@}kQ1U*%gqlg7v10Mf0&)`9#(^#fb
zUl9U}N(`|X7#S^<P;NQP_mgqAeH*%r8;VB@J_l74jPyQ8KHitSj+SSil6WyJbJ_nw
z%g*?0JdZwExz3<cIFNRH_y+7ac8{l&4Y>(F!I@fG)-qaJ9_2y-*sNc(<9Q9W_zx1Y
z)JLsEU)xqpTs{dFk8a&M>x-t#+s4JrQk7*rBIv21LxF5cRld)38n{!exY%x!(2|ey
z+ucf{**s+ywwvhJIu@Xwmjt{)s)X97>q^WS3o3c32LV<)Ok=WPS%#s<yigt7bDcp<
z7<u|+D)C_~R(3I0JKLZCrUpfHg}q(&07OflTzuSZyruM8qv$&>a38au_SelB)hC9S
z(16NU|N33_wT54BfyYyqKe;W}V>^PrUb!h*!5&Y$wh6S_!e}0X846xQlMVxsJVj7p
zo_<^r`cl!{(klK58W<lkfK;{WAY~P>&5OT?(;RX+#qr%GoEJ;3A<rJvTNf{chZ!es
z-1lb!HRDPbH-*!juu7iS?CMI}^5FfsQF@NPC=7*}=X4~&;y&}6fXfyYxs6m`Qn@R9
z4#AcOo|RxrN5fKC@@iW6CA=4ds*~a!vVw(Cnu<`s+Wt`u!^{Qm(QqN~*o);IlmC$`
zt_+jb>CtkH<7PfF-x@r3s7a0c;j>olp(^EHP5ERP1y4yo4D5hz*nv*W=yMeGfj4Kf
z2u%%keu=e+91D>PU9py+gC=_!7stbfVB;d^nN;wfzBfTn$V7jlyFr8<pK9MnCOZV7
z$77J)VWzSo{*(`0v6tXN?DKIAXGbTyg98Hl*;4G?*8cvL0sstNwO^{>@IJR&HsY1Y
zJ{ZNJMPc>bQ~p|Dx~N6FU?9M=D?njhI_k)S#&jf!Amj3e!r><@c<xq5W1P1mn37y*
z?q!K{bQ_y|H=~PYM}Oc6;*=<0L}{V`8>HN!#Flo9yr1V6VX+K7PJNCtv}f`b{I<$3
zZ=M#o8_!CZU9Z2a5M@i^$cxJnutM9UZN6ydalcm_97}ev2wP0$VIobFHDcYBD(hc6
z_=?+E3j}PjSn)*wxt=6|A?+=eYjw;K6vL0QcjXu{4Nc9avokwgf$Ar1)~@ac<4@m*
zk5^X5t`|XV1Am+#+grb%&sTaKZcdcaC@Bats)-FP@lr%q@edJesfdb;;gzQ7Kvk_s
zbtODuovA$j5G5AknG2q;s>#ca2KT?kqX4_3Jy>qqDlH!_yG&E3pT79CS%)@|gGuEY
z(5n!_5>2gyi|1(Bx8Ox84g9bqUb!M?Xo!$C4`RWv&8Y(Ry^`wc>Rao)fc`%xQ!L$%
zGjWS>{@{B+?VAm!!|DV6#cF_9hfpA*EOM+=@hv->tm7m(g&ci9TUi_?<t?}9Y#PPl
zIZ`&5g=|gEV~j9$zEa#f_aQ(q3X^RA^E>d@`0t9R%jcGYufn@z7~K4--j8Efo#qG0
zj(`=2SUi~=CYPCzdn(Hx!<O`R7@%Tg>udr}Ge7}nNvcvFS8UnZuwx?c&3hE-%lqK0
zkUH@dm#*2Ec=E%WWcdni=}>zj)l(B<1SK+X-bx{W)NKSEo*fS*t0y`U9$t`R24cNK
z8WSj)z;4Kr2^;G2HxrOEM=t5s>>!JCTy81e!->{ui6fR+OF`#+ES@h+m<h2k(wZ07
zqzUAFTlO@*Pv*yz_xx`WM#xB%A#s!>{@m~W;f#EVl|}z)R)k;J@q4(GRKtM%N${gg
z$w~6_>Bu$1i&UyCh5)nD1qJ5dmlRCz%s~oXe-TxtnuNy4V>h#*(mx}LW8|z6nr8we
z&xQXwKDPZ-zNdF-3vmRLc7lepP;Y0A5jE9mm<rxcVBFr7-skZ@X;E~$ort@@9jMC}
z#;iFKb%m*B1S>zyA-$W=X&`@KAlrrljlIBE8pE#@&EwspO;w-rx}a`=Kgp~<5T`2f
z9LWdTeit^YTy&q8e4IZc8a~8kj7tuZ;znb_V?trH=j-^Lk(J-+ruGDCz7T9Zd>~Jz
zF#b=@rlWJ)FLOXfiUm*icJ<wU`ATw#*G#$Xu#=}k2G8C+NKU;&Dl(-))SWd-j*p}x
zBn5JTOM2uV#tp20UDRj4bLo<*PTx`rnp^q4s-OUZt024>2xBHNp#S`qhgAM)A5p1j
z1$Uz71#*uSA3{+j`GGPxR!aJK42XUM*98C!)2{B?;3RNWJYEf-R>|@y@FD*jTahh?
zW@g3JD~W7fOT`74sA9mu0mN*_cY~Pqn;ct@>2ev0-uWz9S@#mg=(A8ISC@?D;x7Bb
z2!o?UVMw;bvo}lH?=UOqoYll)*i8KgD2OTiF$=o4M>we=Gnt5s*XgGk(adGuq)1%S
zLmAZov1{5UeV?t}O-~&_PA60iV3Ra^L%RTK%d(lW@K6BY=jXo??p{)MtADzbzx|B)
z%$ys>Bg3bN{Rs9BB7ZfS-g~~dkBTh)-B<k*!y5ph1BQyzj8&=LB7W8>t&C+I2RriP
zul9NYNreh=6Nr2n&No^ZSGkbS!T(WUa2u~S)w~|@bB+Y!h~_rp1Z#TUBq_Ns){vXs
z19>6)h99r%y4&;vm$_FAc}{Y#4f#4v&aM4Sj<S_*Tn2eoo8AlE{XP%Tq{x6E;SYkC
z@Hx6c+bDIgM}Nqt%3g^q@&NlFTr&&5@|;K0!U2-V{m6nxQ0HZ~yow;4c+|3{fk7Mq
z&?7d+Ywue{ca~1;0M2)pl9i{AM81GBQc<wK^HN0v0DyxwS6Z2@`R(7d6l<xhQsI@R
zV%H?n=%~_?S@SlfDPt&-LpB~Bk71gci6SC?U!_@}zQ?n~a~0>O^Z#B%pr=USrTb6N
z#Oa7&7E{SmvT$RY$TyM2-Ou#^B--}(dx1iDajmEXbFxDBQTo!&r+U%wAR7&2MiPKX
z?+zT`r@sDV!VsQd?8s>az<KywL2G;GAT_k69&DpEY>CYo``_g%8soA<cp~9{{nmnL
za&0RrM#lffEMt&d1&HVB$Z+AF1S1kjM9@d$h=ve5Ekc!WN#7ugthHI*|21S7dO9Kj
z#JaNNqw*znbsf?xObP1N);c~^ygrk1)F5d<*o*%q`gul~@HwnHe6f|X&6I+{1b5ui
zq##vr$H)8r-TX<|u3m*jH=A5(t}8l|r>!DXp1sM5z-l|{M5<Uhhey#Xj58Y96~s`U
zTGmFfs(BtQ!RFmf!nZ?RU2VdDlrad`)dJgw`5Wi&EkHuR?m(M%L(fTSYiLaaq04;7
z4xuincj*t5)|C;``IA#9alY^Z=2P+xG63R_!u(4!1*N<WL@2_<++vZR3=3iEN=Ez@
zJF)^8&C<{t$3{{A^!fcuEy#Io2WO_|?}qN%mz=e_mX=m_*^(qlgKz6u2j{3}zL#(R
z&7`aszQBAUd4S}BmQIT`v4g`$xaT{Xobf7Jl(82D39)|L4EO&q)>c5m)iPE>RW4{*
zcSbA2OP@l}DodI#w+VE<V8CG#wsC7LTKvbGFEjvND)efh$9#zMM3l_Eh_-tLWf6-y
zAX2h%{2UT6Hrp_IC`TD{cdOIlFuWf3TXrhQOk>tm$R=EkWHchUFuISeBq=`+rpVbF
z8PEkPC`cS_g@OZ`{$g${7CCQd!NrM7$W{YUc)GS4((Gr$PLVn$v~Tw2u$fAk3oXU<
zWJZfO`oFpg3N$+|+}*+ED%u|+W1Ht@IX*icRdmuS6J5OD5!6KMa2M-!xNg}nvp%0y
zq7(dp!Y1x0!wyOxk_4HwE`7f*EbOabNIkU6;+UUD{IOptkLdrx1m$h<RwoBVjr}|w
z%bZ{T(6b$%3nDUWAUf@C{hV1|v05|Ox;k^Jd{~4hF2Oqpi#9<IomVoUqTCWEOGV;Z
zf;8v=Ok0`Aa27s5%8?c#LM7poR`mz}gxgmp%SR|Z3R?h&j3f2!ZjqUkO3uv*8!U<*
zn=B*P`IK3#HZENXH_;BjM|ci3T^bn$zJFdt7&g<E@n0<RotPsJUO36S!b+&xINnP9
z-at}fCUNfQ+C>T{!%7IYl_#T^<AMOw^qsnkIeO9@9$83;XE^*z&Vk7~_1uk<$fogR
zDAS5UG5=A+db5pRRw82S<o|bhd4E2$0EhP9uRQI7&z1d9@`|V2y~d3hNRu*<Tx&)Z
zI$@6R-0FU0SbW{w{$1!SX<VHugBbK&L~tvYpoO)in79!S7S^GdX@<ktj3QM3ywl<%
zN~A5zt?vhGJgM7yHEXxq5<dM81fL+UrBSGsmS&u@?Bk>bv9zH%6IeNkmA(TM5_lg8
zFO_VrskFFUYKwr|{Xe#AF#qMaHFLhxE&fbSFj&T?AU7|?QdMYqUi(odd9Dt6q}<v7
z^qp@TFVb%1&&#&`-p&=*Hd&2;T18N;pt>Rkrp<93yZVTN$X5c&%F6b<1*ijb;h6RR
zV;Rl5Z0Dw=tgFH278A#~MgT#t&{0emZX5;L?62<WC$#l6R9Bk~4-fxxeS0}@I!qv1
z@yi}`%n5_X900Z?YK#%+3(ft#h=fvNv9Wy&Ucrq9y3<2Ih%G|%5qpkJ$VYv2G0{!U
zMuf7gCFP`{hN{n5E%IioG2gaJvL=#p{_B>MYOZW~Fp-oDJLYvZb@Y6)t-3hK^oXw>
zz6|hO$o%`{vftg)>wCb@KQr}ODK|_JSG5rz7aR>iFCELyB?l6RH>H3l9}kv#pjXR}
zj%)wHkl0_ignj$x<01atkg&$SB<gJ{JDVWCpdj(_@$pQmQLtw}kLC;p8_;*))T_fM
z<g^>dH64gU$%Im4!>W$X1*>03zlsR=p)^O}9LBpJ)d+;ePjo*u2;<s<SbJiklbekQ
zePH?d?*dYnf;ikFFvn4!HLYm~`>BV^^zR&6LS&B$OV;ae=s$teZ~grLJ?IkL;3sRu
zh|7qFE7%~min)!!#DC$~Ahh?9qKJ*bhgDILk=YoCfv>_HWNEOh+(RI(NwD}j#b8yS
zSmv!49Z<@-GJGk%cy|mwukOz5%}&QIIe`D<E?U6Yqy@<-`L8Klrn5ZAP{|AwRAfqv
zWK5KGM%t6zn6&8^3iDcr(R3O0FE1aV7c6e#)uo5uzkl{cgBnkF5q(kF)Hk_(-9=TZ
zPqH<wo%#pZg}Bbn&vn(+F^OZtYXe)Q!jj)R!!4Da_7h0r)_m#EyQ7;VsM3(2`Ga?%
zDQE#}0QPx)S%_c=06E|WiUSvdD<rwogN8S2p_6;@#o?fFp#|-~?;bE%KvheNMx}KG
z8R3B7i+4Z9iCKS(ax066ZQ7Br4~DQW*cZ|SS2_s_a4L2v1`QOf?GqcKBZCfZOmkV5
zP`d<KI3h%rY;=iykKm^`Zo}LptbKK!pP#=rafq0eVl_73-Ag`>5MH}Y^?JYUy6fvT
zl{XcI{uU9dW<)<^C{`3}qy*4Xh*_vYB665G9?q32{+Wed#X^bXX?^+ormG%#C4#^G
z+9n4_^~9s&#*!GTns8ZQFRhstIM{U$TV}idGsltfnCKl!T$^l+I#?0Xl?;%`$pnQS
zD)-Mcmz!SgovQ!XnXZc*9kGFxmAGRtx$FQjuAm4nacE(DIpQhlt>;)oR(gjMu41j#
zOx%o)V;dI%F@`QNi38A=5S=Rr0r(9mh7Q;y(oLcGqYd%vjxYo^5no5t{$dqVd8cjB
z$Jn`A=%(P?BJq^p*%@p_I2D8I*6#}nl>kgo7bA-`LKQ|IsRTm=Lr6KZ_sK}N%7!@H
z5bnjph1H?l(<*O1TP|qo>m$hyuKCqIjW^9a3DAUtqP+uzO(>}USquW<F-PEx^IKoQ
z+#{)MjS1a@9F+~m?h?K)7*vH}D!}Y)yQ&tfpPj9Aaiqa#a#%xWvI<=Pcx2s<%UxJv
z+0Z$%xJs}*+cmu?Z5|w}c^dELPEBJ@oJ)5+C<?2qW100@;m^;{o4UF_*ru%*UgCN4
z>%Ew-Xqzol#g$RpyCJYs;f@&Xm+|aL{HFN2P-{ltnmIHBa`P4Tf7aE-FZB@LMU^W8
zH7#*ZJ3js3JC!7zJNl-(?GCQCMmU$2Kn-^!D@#i;4X$eLPn`^m`a=S~IPODzr%bx6
zjA13Llu|k{!NY(|xtP!yTd>P2ENR|joU%p0_hV^SsJ5n3+tG13f?r!bJb*o*X~R-O
zo0ShkSKw?u8w?h3p}08Efo|B(T=%xLwA9eoN5aO&{x#gSLuD2y_10q-TglKNH;ZjM
zP`_s8$F-|TXxJHVjYAX^umh}kHT{)TO~2o>@1v)sDoQS?3JWlSPtuooj~AUX!sE~F
z;^IzIm6kr6|C*VPCl(w`DBsjYWkJH}5s!ignkp%wG}P2!UN%%$Go&A$v<Ap1p}5FX
z2;V@%YH4aVWk1=MP#WvMpU6vfRmZNzycl3G?{4gzgEp;~G6HF{gw6X0cy%ghSQRui
zqmro^DJMhAt_5ATj73rsEw(NTG&xRsBb=78T##^>`~&1?fV|-^IOT5vB?aSq%d57`
z56n6*>F2*$R|54KO-}vnw{Vzr8cq5`VUYe`jEEGXZ?yM<=n(N5@*@BM0Qe!TELAUI
G68eAZN~u`@

literal 0
HcmV?d00001

OCC_PATCH_139_END
# First only CHECK that the patch fits; nothing is changed yet.
git apply --check "$PATCH_FILE" || fail "git apply --check refused the patch; nothing was changed"
# Report it.
pass "git apply --check: the patch fits"
# Now apply it for real (the patch carries the picture as a binary).
git apply "$PATCH_FILE" || fail "git apply failed"
# Report it.
pass "patch applied"

# Every file must now be exactly what was checked in the sandbox.
for f in "${!AFTER[@]}"; do [ "$(sha "$f")" = "${AFTER[$f]}" ] || fail "$f has an unexpected sha256 after the change"; done
# Report it.
pass "all ${#AFTER[@]} files have the expected sha256"

# The changed tracked files must be exactly the expected six.
CHANGED="$(git diff --name-only | sort | tr '\n' ' ')"
# The expected six, sorted.
EXPECT="$(printf '%s\n' "${!BEFORE[@]}" | sort | tr '\n' ' ')"
# Compare.
[ "$CHANGED" = "$EXPECT" ] || fail "other files changed than expected: $CHANGED"
# Report it.
pass "only the expected files changed"

# The only untracked files may be the two new ones and this script itself.
OTHERS="$(git ls-files --others --exclude-standard | grep -v -x -e web/logo.png -e logo_test.go -e 'scripts/139-step101-app-logo.sh' || true)"
# Anything else is a surprise.
[ -z "$OTHERS" ] || fail "unexpected new files: $OTHERS"
# Report it.
pass "no unexpected new files"

# The word the owner does not want in documents must not be in the new test file.
if grep -q 'KISS' logo_test.go; then fail "the forbidden word is in logo_test.go"; fi
# Report it.
pass "no forbidden word"

# The code must be formatted the Go way.
[ -z "$(gofmt -l .)" ] || fail "gofmt finds unformatted files: $(gofmt -l . | tr '\n' ' ')"
# Report it.
pass "gofmt is clean"
# Go's own checks of the code.
go vet ./... > /dev/null 2>&1 || fail "go vet failed; run: go vet ./..."
# Report it.
pass "go vet is clean"
# The program must still build.
go build -o /dev/null . || fail "go build failed"
# Report it.
pass "the program builds"
# The four new tests and the older tests of the pages, logo, theme and back arrow.
go test -count=1 -run 'AppLogo|LogoPlate|Logo|Brand|Help|About|Theme|BackArrow|Licence' ./... > /dev/null 2>&1 || fail "the page tests failed; run: go test -run 'AppLogo|LogoPlate|Logo|Brand|Help|About|Theme|BackArrow|Licence' ./..."
# Report it.
pass "the logo and page tests pass"

# The summary.
echo "Result: $PASS passed, 0 failed"
# What to do next.
echo "NEXT  build and look at it: go build -o bin/LLMsControlDock . && bin/LLMsControlDock, then open the page in light and dark theme. The full test run (go test ./...) comes in the next step."
# Show what changed in the project folder.
git status --short
