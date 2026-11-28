#!/usr/bin/env bash
# Script 144 (release preparation 0.34.1): the version becomes 0.34.1 (about.go), the README status line says 0.34.1, and the new file RELEASE-NOTES-0.34.1.md holds the release notes (the logo, the new GitHub check, nothing else changed). The notes say only what is verified now: the lines about the GitHub build of the six files and its checksums are added after that build, in a later script. At the end this script runs the WHOLE test suite, so that the notes' statement about the tests is true.
# Run it on the branch of scripts 139 to 143: cd ~/LLMsControlDock-2 && bash scripts/144-step106-release-0.34.1-preparation.sh
#
# Stop at the first error, on an unset variable, or on a failed step inside a pipe.
set -euo pipefail
# One fixed sort order on every computer.
export LC_ALL=C

# Count of passed checks.
PASS=0
# pass prints one PASS line and counts it.
pass() { echo "PASS  $1"; PASS=$((PASS + 1)); }
# fail prints one FAIL line and stops the script at once.
fail() { echo "FAIL  $1"; echo "Result: $PASS passed, 1 failed"; exit 1; }
# sha prints the sha256 of one file.
sha() { sha256sum "$1" | cut -d' ' -f1; }

# The two files to change and their sha256 BEFORE.
declare -A BEFORE=(
  [about.go]="d3cf9278ceaf8ae6553b5bd1d245ea042f375dab322122c4b97a599b5f615f94"
  [README.md]="1b5430279ef4b36ceaadb4169ff8050d206cdb0543e4466c4cb8fbe8d8d44b12"
)
# The three files and their sha256 AFTER (the new notes included).
declare -A AFTER=(
  [about.go]="eb843cc31f549c50fdf1b7d41d2997ff432418abf896a258ab347422f343cdd8"
  [README.md]="cc15a0a91aab69de1bf550e635069ee1a05524c18902bb789a274f7020b8791b"
  [RELEASE-NOTES-0.34.1.md]="f1500605cebf857462b66832823050c0846b07004ca2bd16fca1596c2feaea2d"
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
[ "$BRANCH" != "main" ] || fail "you are on main; switch to feature/app-logo"
# Report the branch.
pass "on branch $BRANCH (not main)"

# Scripts 139 to 143 must be applied first: their files are the sign.
for f in web/logo.png pdflogo_test.go docs/logo-readme.png .github/workflows/ci.yml; do [ -e "$f" ] || fail "$f is missing: scripts 139 to 143 must be applied first"; done
# Report it.
pass "scripts 139 to 143 are applied"
# Refuse to run twice.
[ ! -e RELEASE-NOTES-0.34.1.md ] || fail "RELEASE-NOTES-0.34.1.md already exists: this script was already applied"
# Report it.
pass "this change is not applied yet"

# Both files must be exactly the version the patch was made against.
for f in "${!BEFORE[@]}"; do [ "$(sha "$f")" = "${BEFORE[$f]}" ] || fail "$f is not the expected version (sha256 differs); tell Claude which state you are in"; done
# Report it.
pass "about.go and README.md are the expected versions"

# The temporary file for the patch.
PATCH_FILE="$(mktemp)"
# Remove the temporary file at the end, whatever happens.
trap 'rm -f "$PATCH_FILE"' EXIT
# Write the embedded patch into the temporary file; the quoted marker stops the shell from changing anything inside.
cat > "$PATCH_FILE" <<'OCC_PATCH_144_END'
diff --git a/README.md b/README.md
index 572df62..a8e3e7f 100644
--- a/README.md
+++ b/README.md
@@ -2,7 +2,7 @@
 
 A small program that watches an [Ollama](https://ollama.com) server and lets you control it from one web page: see which models are loaded, load and unload them, change their settings, test their speed and compare them. It runs on your own computer and needs nothing but Ollama and a web browser.
 
-> **Status: pre-release, version 0.34.0.** Early software, tested on two systems only. See "What is tested" below.
+> **Status: pre-release, version 0.34.1.** Early software, tested on two systems only. See "What is tested" below.
 
 ## What it does
 
diff --git a/RELEASE-NOTES-0.34.1.md b/RELEASE-NOTES-0.34.1.md
new file mode 100644
index 0000000..da8f403
--- /dev/null
+++ b/RELEASE-NOTES-0.34.1.md
@@ -0,0 +1,74 @@
+# LLMsControlDock 0.34.1 (pre-release)
+
+LLMsControlDock is a small program that watches an [Ollama](https://ollama.com) server and lets you control it from one web page: see which models are loaded, find and manage models, change their settings, test their speed and compare them. It runs on your own computer, needs nothing but Ollama and a web browser, and is one file with no other dependencies (Go standard library only).
+
+This release builds on 0.34.0 and adds the program's **logo**. Nothing else in how the program works has changed. It is still a pre-release: early software, used by hand on two systems only (see "Known limits").
+
+## What is new
+
+| Where | What you see |
+|---|---|
+| Monitor page | The wide LLMsControlDock logo is now the main heading, next to the small icon. It sits on a white plate in the light and the dark theme, so the dark letters of the logo stay readable. The plate shrinks with the window. Screen readers still hear the program name as the heading. |
+| About and Help pages | The logo appears above the heading of each page. |
+| Comparison PDF | The report of the model comparison shows the logo at the top of its first page. |
+| README | The README on GitHub starts with the logo (on a white background, so it also reads in GitHub's dark theme). |
+| Behind the scenes | A new GitHub check runs the formatting check, `go vet` and all tests on Linux x64 for every pull request and every push to main. It builds nothing for download and publishes nothing. The manual build for all six systems is unchanged. |
+
+## Things to know
+
+- **The logo is part of the program.** It is a 45 KB picture stored inside the file and served by the program itself, so the program makes no extra internet request for it. The program file is about 0.3 MB larger than 0.34.0 (measured: 14.4 MB to 14.7 MB for the Linux build), because the PDF report now also has to read the picture. A comparison PDF is about 31 KB larger.
+- **Nothing else changed.** Find LLM, the speed test, the comparison, the installer and the settings work as in 0.34.0.
+
+## Downloads
+
+Each file is one program for one system. Pick the one that matches your computer.
+
+| System | File | Tested |
+|---|---|---|
+| Linux, ARM64 (Ubuntu on NVIDIA DGX Spark) | `LLMsControlDock-linux-arm64` | **Used by hand**, including the logo on the monitor, About and Help pages in the light and the dark theme |
+| Windows 11, x86-64 | `LLMsControlDock-windows-amd64.exe` | Used by hand with 0.33.0; the changes of 0.34.0 and 0.34.1 have **not** been tried by hand on Windows |
+| Linux, x86-64 | `LLMsControlDock-linux-amd64` | Not used by hand |
+| Windows, ARM64 | `LLMsControlDock-windows-arm64.exe` | Not used by hand |
+| macOS, Apple silicon | `LLMsControlDock-darwin-arm64` | Not used by hand |
+| macOS, Intel | `LLMsControlDock-darwin-amd64` | Not used by hand |
+
+`SHA256SUMS` lists the checksum of every file. Check yours before running it:
+
+```bash
+# Linux and macOS: run in the folder with the downloaded files
+sha256sum -c SHA256SUMS --ignore-missing      # macOS: shasum -a 256 -c SHA256SUMS
+```
+
+```powershell
+# Windows (PowerShell): compare the printed value with the line in SHA256SUMS
+(Get-FileHash .\LLMsControlDock-windows-amd64.exe -Algorithm SHA256).Hash
+```
+
+## First start
+
+1. Linux and macOS only: make the file runnable once, for example `chmod +x LLMsControlDock-linux-arm64` (use the name of your file).
+2. Start the program; it prints the address (default `http://127.0.0.1:8765/`) and you open it in your browser.
+3. The System check page opens first. Press **Continue**.
+4. The executables are **not code-signed**. Windows SmartScreen may warn that the publisher is unknown: choose "More info" and "Run anyway" only if the checksum matched. macOS may also block an unsigned program; this has not been tested.
+
+To update from an earlier release, follow "Update to a newer release" in the README.
+
+## Verified so far
+
+- An automated suite of tests passes on Linux ARM64 (DGX Spark) for the final code of this release. The new tests cover the logo picture, its place on the monitor, About and Help pages, the white plate, and the logo in the comparison PDF (its pixels, its place on the first page only, and that the text starts under it).
+- The logo on the comparison PDF is covered by those automated tests; a real report has not been inspected by hand.
+
+## Known limits
+
+- Used by hand on two systems only (table above). The other four have not been used with a real Ollama by anyone.
+- The executables are unsigned (see "First start").
+- `-install` has been tested by hand on Linux only.
+- The speed-test limits (for example the 1000 ms response-time limit used in the load test) are the author's own choice, not a standard.
+
+## Important
+
+LLMsControlDock monitors and controls Ollama. It is not a medical device and it does not check what a model says. Anything a model writes that you use for health or other critical decisions must be checked against an official source. It is an independent tool, not affiliated with, endorsed by or sponsored by Ollama Inc.
+
+## Licence
+
+Apache License 2.0. Copyright 2026 termGate Consulting Limited. Developed by Shrinivas Kodati, termGate Consulting Limited, with Claude (Anthropic) as an assistant.
diff --git a/about.go b/about.go
index ef49a2f..aee3305 100644
--- a/about.go
+++ b/about.go
@@ -26,7 +26,7 @@ import ( // import lists the packages this file uses.
 var aboutTemplateText string
 
 // appVersion is the version of LLMsControlDock; it is raised by hand when a release is made.
-const appVersion = "0.34.0"
+const appVersion = "0.34.1"
 
 // appDeveloper is the name of the developer, shown on the About page.
 const appDeveloper = "Shrinivas Kodati"
OCC_PATCH_144_END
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

# The version in the program, the README and the notes must agree.
VERSION="$(sed -n 's/^const appVersion = "\(.*\)"$/\1/p' about.go)"
# It must be 0.34.1.
[ "$VERSION" = "0.34.1" ] || fail "the program version is $VERSION, expected 0.34.1"
# The README names it.
grep -q 'version 0.34.1\.\*\*' README.md || fail "the README status line does not say 0.34.1"
# The notes name it in their title.
head -n 1 RELEASE-NOTES-0.34.1.md | grep -q '^# LLMsControlDock 0.34.1 (pre-release)$' || fail "the release notes title is wrong"
# Report it.
pass "program, README and notes all say 0.34.1"

# The word the owner does not want in documents must not be in the notes or the README.
if grep -q 'KISS' RELEASE-NOTES-0.34.1.md README.md; then fail "the forbidden word is in a document"; fi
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
# The whole test suite: the notes say it passes.
go test -count=1 ./... > /tmp/occ-144-tests.log 2>&1 || { tail -30 /tmp/occ-144-tests.log; fail "the test suite failed; the output above is the end of /tmp/occ-144-tests.log"; }
# Report it.
pass "the whole test suite passes ($(tail -n 1 /tmp/occ-144-tests.log))"

# The summary.
echo "Result: $PASS passed, 0 failed"
# What to do next.
echo "NEXT  commit, open the pull request (its first GitHub check runs by itself), merge, then build and compare."
# Show what changed in the project folder.
git status --short
