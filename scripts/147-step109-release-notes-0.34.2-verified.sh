#!/usr/bin/env bash
# Script 147 (release notes 0.34.2: the verified facts): replaces the "Verified so far" list of RELEASE-NOTES-0.34.2.md with what was checked after the merge: the GitHub workflow run 46996496019 on commit 6746986 (tests passed on all six systems), the GitHub check on the pull request and on main, the six GitHub-built files and their checksums, and the hand check of the new logos. Only that one file changes; the program and the version (0.34.2) stay as they are.
# Run it on a NEW branch from main, never on main: cd ~/LLMsControlDock-2 && git switch main && git pull && git switch -c feature/release-notes-0.34.2-verified && bash scripts/147-step109-release-notes-0.34.2-verified.sh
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

# The file to change and its expected sha256 BEFORE and AFTER.
FILE="RELEASE-NOTES-0.34.2.md"
BEFORE="9ce29f4eda8b88513d052a7e43754177164996db3e35e2d4bce952acbfbf8e80"
AFTER="2575fffb0d3b4c1cd6d4cccfca5b5441d33cc52c3918845e03bb196100a9b57c"

# Go to the top folder of the git project this script was started in.
cd "$(git rev-parse --show-toplevel)"
# The project must be the right one.
[ -f main.go ] && [ -f go.mod ] || fail "this is not the project folder (main.go or go.mod missing)"
# Say where we are.
echo "Project folder: $(pwd)"

# The branch we are on.
BRANCH="$(git rev-parse --abbrev-ref HEAD)"
# Never change main directly.
[ "$BRANCH" != "main" ] || fail "you are on main; create the branch first: git switch -c feature/release-notes-0.34.2-verified"
# Report the branch.
pass "on branch $BRANCH (not main)"

# The merge of pull request 67 must be in this branch: the notes file exists only then.
[ -f "$FILE" ] || fail "$FILE is missing; run git switch main && git pull first"
# Refuse to run twice: the run number is the sign.
if grep -q '46996496019' "$FILE"; then fail "$FILE already names the run: this script was already applied"; fi
# Report it.
pass "this change is not applied yet"

# The file must be exactly the version the patch was made against.
[ "$(sha "$FILE")" = "$BEFORE" ] || fail "$FILE is not the expected version (sha256 differs); tell Claude which state you are in"
# Report it.
pass "$FILE is the expected version"

# The temporary file for the patch.
PATCH_FILE="$(mktemp)"
# Remove the temporary file at the end, whatever happens.
trap 'rm -f "$PATCH_FILE"' EXIT
# Write the embedded patch into the temporary file; the quoted marker stops the shell from changing anything inside.
cat > "$PATCH_FILE" <<'OCC_PATCH_147_END'
diff --git a/RELEASE-NOTES-0.34.2.md b/RELEASE-NOTES-0.34.2.md
index 6531ef5..afc622f 100644
--- a/RELEASE-NOTES-0.34.2.md
+++ b/RELEASE-NOTES-0.34.2.md
@@ -54,8 +54,11 @@ To update from an earlier release, follow "Update to a newer release" in the REA
 
 ## Verified so far
 
-- An automated suite of tests (including go vet) passes on Linux x86-64 for the final code of this release. The tests cover both pictures (size and weight), their place on the monitor, About and Help pages, the white plate, and both logos in the comparison PDF (the pixels, the place on the first page only, the right margin, and that the text starts under the strip).
-- One sample page of the comparison PDF was rendered and looked at by eye while this release was made: the LLMsControlDock logo at the left, the termGate Consulting logo at the right, the title under them. A full report with real test results has not been inspected by hand.
+- An automated suite of tests (including go vet) passes on Linux ARM64 (DGX Spark) and on Linux x86-64 for the final code of this release. The tests cover both pictures (size and weight), their place on the monitor, About and Help pages, the white plate, and both logos in the comparison PDF (the pixels, the place on the first page only, the right margin, and that the text starts under the strip).
+- The GitHub workflow (go vet, build, start-up check and automated tests on each of the six systems) completed successfully on the final code of this release, commit `6746986`: [run 46996496019](https://github.com/kodati3shrini3/LLMsControlDock-2/actions/runs/46996496019). The tests passed on all six systems (Linux, Windows and macOS, each for x86-64 and ARM64 or Apple silicon).
+- The GitHub check (formatting, go vet and all tests on Linux x64) passed on the pull request of this release and again on main after the merge.
+- The six files in this release were built by that workflow run from commit `6746986`. Each file matched the checksum file made by the build, and each is listed with its checksum in `SHA256SUMS`. A byte-for-byte rebuild comparison, as done for 0.34.1, was not repeated for this release.
+- The author looked at a build of this code by hand on Linux ARM64: the monitor, About and Help pages in the light and the dark theme, and a comparison PDF made from real saved tests, and reported them as fine. The first page of a PDF was also rendered and looked at during development: the LLMsControlDock logo at the left, the termGate Consulting logo at the right, the title under them.
 
 ## Known limits
 
OCC_PATCH_147_END
# First only CHECK that the patch fits; nothing is changed yet.
git apply --check "$PATCH_FILE" || fail "git apply --check refused the patch; nothing was changed"
# Report it.
pass "git apply --check: the patch fits"
# Now apply it for real.
git apply "$PATCH_FILE" || fail "git apply failed"
# Report it.
pass "patch applied"

# The patched file must be exactly what was checked in the sandbox.
[ "$(sha "$FILE")" = "$AFTER" ] || fail "$FILE has an unexpected sha256 after the change"
# Report it.
pass "$FILE has the expected sha256"

# Only this file may be changed.
[ "$(git diff --name-only)" = "$FILE" ] || fail "other files changed than expected: $(git diff --name-only | tr '\n' ' ')"
# Report it.
pass "only $FILE changed"

# The new facts must be in the file.
for fact in 'run 46996496019' 'commit `6746986`' 'on all six systems' 'matched the checksum file'; do grep -q -- "$fact" "$FILE" || fail "the notes do not contain: $fact"; done
# Report it.
pass "the verified facts are in the notes"
# The word the owner does not want in documents must not be in the file.
if grep -q 'KISS' "$FILE"; then fail "the forbidden word is in $FILE"; fi
# Report it.
pass "no forbidden word"

# The summary.
echo "Result: $PASS passed, 0 failed"
# What to do next.
echo "NEXT  commit, push, open the pull request, wait for the green check, merge; then tag v0.34.2 on 6746986 and create the release."
# Show what changed in the project folder.
git status --short
