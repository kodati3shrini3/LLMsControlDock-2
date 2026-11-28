#!/usr/bin/env bash
# Script 140 (logo: smaller, and no border): after looking at script 139 in the browser, the logo was too big and the light theme should have no border. The logo is now shown at 303 by 32 pixels (was 454 by 48), the plate is a little tighter, and the plate has no border any more (it stays white in both themes). Changed: about.go (a comment), web/index.html, web/about.html, web/help.html, web/app.css, logo_test.go. The picture file itself is unchanged. The version stays 0.34.0.
# Run it on the branch of script 139, after script 139 was applied: cd ~/LLMsControlDock-2 && bash scripts/140-step102-logo-smaller-no-border.sh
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

# The six files to change, with the sha256 each must have BEFORE (the result of script 139).
declare -A BEFORE=(
  [about.go]="b4f01aa2403048e1a75cd276e3e5bae209024cb6ed3805c08c3b0015b84585dc"
  [web/index.html]="eb79500e6a8d0afa2feeebb8deec7db59c86df122f4e7c2d5ba58f44d2dbd97e"
  [web/about.html]="f54d353faeea231d59363e64aa27007c1fbcb15113b1cdebecf133bbfefea2a4"
  [web/help.html]="5ceb5029e8330eda5c7ace0b6a03b3d374f3c8248c7376442186352c39c1ed28"
  [web/app.css]="96513e2fb3c4801df1636474ad0398405418c13755c23b744f18862139584fa0"
  [logo_test.go]="9d10df3c3bdfac2d26a79d0d3c62e45f3c4371d5de12b02a7a0e5875438fabbb"
)
# The same six files with the sha256 each must have AFTER.
declare -A AFTER=(
  [about.go]="d3cf9278ceaf8ae6553b5bd1d245ea042f375dab322122c4b97a599b5f615f94"
  [web/index.html]="c0a7eb40b3c2feb9075ac5a57710e71178688328f2e9389d0b520786ac5ce012"
  [web/about.html]="8a2a833ac07d42980d2e185fc5fd7d27293cc29f06612976ab8fb414646acaad"
  [web/help.html]="91f20d4120920520c91bff9cfa0aa57514e4df0b815775af529e5700f1ab230a"
  [web/app.css]="0b979a17cde025455131721715c9d575776618ee24a47efd870d2d5f03d370db"
  [logo_test.go]="602bf84baab0d7578a6562c5405a7f46527ab37a5e099e17f65917ebbbba5d52"
)

# Go to the top folder of the git project this script was started in.
cd "$(git rev-parse --show-toplevel)"
# The project must be the right one.
[ -f main.go ] && [ -f go.mod ] || fail "this is not the project folder (main.go or go.mod missing)"
# Say where we are.
echo "Project folder: $(pwd)"

# The branch we are on.
BRANCH="$(git rev-parse --abbrev-ref HEAD)"
# Never change main directly.
[ "$BRANCH" != "main" ] || fail "you are on main; switch to the branch of script 139: git switch feature/app-logo"
# Report the branch.
pass "on branch $BRANCH (not main)"

# Script 139 must be applied first: its picture is the sign.
[ -f web/logo.png ] || fail "script 139 is not applied on this branch; run it first"
# Report it.
pass "script 139 is applied"
# Refuse to run twice: the new size is the sign.
if grep -q 'width="303" height="32"' web/index.html; then fail "web/index.html already has the smaller logo: this script was already applied"; fi
# Report it.
pass "this change is not applied yet"

# Every file must be exactly the version the patch was made against.
for f in "${!BEFORE[@]}"; do [ "$(sha "$f")" = "${BEFORE[$f]}" ] || fail "$f is not the expected version (sha256 differs); tell Claude which state you are in"; done
# Report it.
pass "all ${#BEFORE[@]} files are the expected versions"

# The temporary file for the patch.
PATCH_FILE="$(mktemp)"
# Remove the temporary file at the end, whatever happens.
trap 'rm -f "$PATCH_FILE"' EXIT
# Write the embedded patch into the temporary file; the quoted marker stops the shell from changing anything inside.
cat > "$PATCH_FILE" <<'OCC_PATCH_140_END'
diff --git a/about.go b/about.go
index beb3ac5..ef49a2f 100644
--- a/about.go
+++ b/about.go
@@ -97,7 +97,7 @@ var companyServices = []companyService{
 //go:embed web/termgate-logo.png
 var companyLogo []byte
 
-// appLogo is the program's own wide logo (908 by 96 pixels, shown at 454 by 48 so it stays sharp), stored inside the executable so nothing is downloaded from another site.
+// appLogo is the program's own wide logo (908 by 96 pixels, shown at 303 by 32 so it stays sharp), stored inside the executable so nothing is downloaded from another site.
 //
 //go:embed web/logo.png
 var appLogo []byte
diff --git a/logo_test.go b/logo_test.go
index 51cc3ac..bc818f1 100644
--- a/logo_test.go
+++ b/logo_test.go
@@ -32,7 +32,7 @@ func TestAppLogoIsServedAsAValidPNG(t *testing.T) {
 		// Stop the test.
 		t.Fatalf("the logo is not a valid PNG: %v", err)
 	} // end of the decode check
-	// The size the pages expect (twice the displayed size of 454 by 48, so it stays sharp).
+	// The size the pages expect (three times the displayed size of 303 by 32, so it stays sharp).
 	if b := img.Bounds(); b.Dx() != 908 || b.Dy() != 96 {
 		// Report the problem.
 		t.Errorf("logo is %dx%d, want 908x96", b.Dx(), b.Dy())
@@ -56,7 +56,7 @@ func TestAppLogoIsTheMainHeading(t *testing.T) {
 	// The main page.
 	_, _, main := get(t, rig.h, http.MethodGet, "/")
 	// The heading is the logo on its plate, and screen readers still hear the name.
-	want := `<h1 class="logoh1"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt="LLMsControlDock"></span></h1>`
+	want := `<h1 class="logoh1"><span class="logoplate"><img class="applogo" src="/logo.png" width="303" height="32" alt="LLMsControlDock"></span></h1>`
 	// Look for it.
 	if !strings.Contains(main, want) {
 		// Report the problem.
@@ -95,7 +95,7 @@ func TestAppLogoSitsAboveTheHeadingOnAboutAndHelp(t *testing.T) {
 			continue
 		} // end of the status check
 		// The logo block: decoration, so its text alternative is empty.
-		logo := `<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt=""></span></div>`
+		logo := `<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="303" height="32" alt=""></span></div>`
 		// Where the logo block and the heading are.
 		i, j := strings.Index(body, logo), strings.Index(body, heading)
 		// Both must be there, the logo first.
diff --git a/web/about.html b/web/about.html
index 1d1159f..addbfcc 100644
--- a/web/about.html
+++ b/web/about.html
@@ -20,7 +20,7 @@
 {{/* The back arrow in the top right corner of this box: a round link to the monitor; its words are in its tooltip and in its accessible name. It only follows a link and changes nothing. */}}
 <span class="tipbox backtop"><a class="backcircle" href="/" aria-label="Back to the monitor" aria-describedby="tipback"><svg class="ico" viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" focusable="false" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 12H5"/><path d="M11 6l-6 6 6 6"/></svg></a><span class="tip tip-icon" role="tooltip" id="tipback">Back to the monitor</span></span>
 {{/* The program's logo on a light plate; decoration here, because the heading below names the page. */}}
-<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt=""></span></div>
+<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="303" height="32" alt=""></span></div>
 {{/* The name of the program. */}}
 <h1>About LLMsControlDock</h1>
 {{/* One line that says what it is. */}}
diff --git a/web/app.css b/web/app.css
index f4746c6..247e780 100644
--- a/web/app.css
+++ b/web/app.css
@@ -3221,12 +3221,10 @@ button.helpclose[hidden] {
   display: inline-block;
   /* A light plate in light and dark theme alike. */
   background: #ffffff;
-  /* A thin outline so the plate shows on a light page too. */
-  border: 1px solid #c9ced6;
   /* Softly rounded, like the boxes. */
   border-radius: 0.6rem;
   /* A little air around the logo. */
-  padding: 0.3rem 0.7rem;
+  padding: 0.25rem 0.6rem;
   /* The picture sits level inside, with no gap below it. */
   line-height: 0;
   /* Never wider than the window. */
diff --git a/web/help.html b/web/help.html
index f904c02..df538a4 100644
--- a/web/help.html
+++ b/web/help.html
@@ -20,7 +20,7 @@
 {{/* The back arrow in the top right corner of this box. */}}
 <span class="tipbox backtop"><a class="backcircle" href="/" aria-label="Back to the monitor" aria-describedby="tipback"><svg class="ico" viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" focusable="false" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 12H5"/><path d="M11 6l-6 6 6 6"/></svg></a><span class="tip tip-icon" role="tooltip" id="tipback">Back to the monitor</span></span>
 {{/* The program's logo on a light plate; decoration here, because the heading below names the page. */}}
-<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt=""></span></div>
+<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="303" height="32" alt=""></span></div>
 {{/* The name of the page. */}}
 <h1>Help</h1>
 {{/* What the page is. */}}
diff --git a/web/index.html b/web/index.html
index 601b96a..51b6f11 100644
--- a/web/index.html
+++ b/web/index.html
@@ -51,7 +51,7 @@
 {{/* The program's icon; it is decoration, so its text alternative is empty. */}}
 <img class="appicon" src="/icon.png" width="44" height="44" alt="">
 {{/* The main heading: the logo on a light plate; its text alternative is the program name, so screen readers still hear the heading. */}}
-<h1 class="logoh1"><span class="logoplate"><img class="applogo" src="/logo.png" width="454" height="48" alt="LLMsControlDock"></span></h1>
+<h1 class="logoh1"><span class="logoplate"><img class="applogo" src="/logo.png" width="303" height="32" alt="LLMsControlDock"></span></h1>
 {{/* End of the icon and heading. */}}
 </div>
 {{/* A quiet line under the title: who is behind the program, with a link that opens in a new window. */}}
OCC_PATCH_140_END
# First only CHECK that the patch fits; nothing is changed yet.
git apply --check "$PATCH_FILE" || fail "git apply --check refused the patch; nothing was changed"
# Report it.
pass "git apply --check: the patch fits"
# Now apply it for real.
git apply "$PATCH_FILE" || fail "git apply failed"
# Report it.
pass "patch applied"

# Every file must now be exactly what was checked in the sandbox.
for f in "${!AFTER[@]}"; do [ "$(sha "$f")" = "${AFTER[$f]}" ] || fail "$f has an unexpected sha256 after the change"; done
# Report it.
pass "all ${#AFTER[@]} files have the expected sha256"

# The tracked files that differ from the last commit: the seven of script 139 (script 140 adds none).
CHANGED="$(git diff --name-only | sort | tr '\n' ' ')"
# The expected seven, sorted.
EXPECT="about.go web.go web/about.html web/app.css web/help.html web/index.html "
# Compare.
[ "$CHANGED" = "$EXPECT" ] || fail "other files changed than expected: $CHANGED"
# Report it.
pass "only the expected files changed"

# No border may be left on the plate.
if sed -n '/^\.logoplate {/,/^}/p' web/app.css | grep -q 'border:'; then fail "the logo plate still has a border"; fi
# Report it.
pass "the plate has no border"
# The old size must be gone from the pages and the test.
if grep -q 'width="454"' web/index.html web/about.html web/help.html logo_test.go; then fail "the old logo size is still in a file"; fi
# Report it.
pass "the old size is gone"

# The code must be formatted the Go way.
[ -z "$(gofmt -l .)" ] || fail "gofmt finds unformatted files: $(gofmt -l . | tr '\n' ' ')"
# Report it.
pass "gofmt is clean"
# Go's own checks of the code.
go vet ./... > /dev/null 2>&1 || fail "go vet failed; run: go vet ./..."
# Report it.
pass "go vet is clean"
# The logo and page tests.
go test -count=1 -run 'AppLogo|LogoPlate|Logo|Brand|Help|About|Theme|BackArrow|Licence' ./... > /dev/null 2>&1 || fail "the page tests failed; run: go test -run 'AppLogo|LogoPlate|Logo|Brand|Help|About|Theme|BackArrow|Licence' ./..."
# Report it.
pass "the logo and page tests pass"

# The summary.
echo "Result: $PASS passed, 0 failed"
# What to do next.
echo "NEXT  build and look again: go build -o bin/LLMsControlDock . && bin/LLMsControlDock -listen 127.0.0.1:8799"
# Show what changed in the project folder.
git status --short
