#!/usr/bin/env bash
# Script 145 (release notes 0.34.1: the verified facts): adds to the "Verified so far" list of RELEASE-NOTES-0.34.1.md what was checked after the merge: the GitHub workflow run 46182831441 on commit c5c8406 (tests passed on all six systems), the new GitHub check on the pull request and on main, the six GitHub-built files with Go 1.27.4, and the byte-identical rebuild from a checkout without tags. Only that one file changes; the program and the version (0.34.1) stay as they are.
# Run it on a NEW branch from main, never on main: cd ~/LLMsControlDock-2 && git switch main && git pull && git switch -c feature/release-notes-0.34.1-verified && bash scripts/145-step107-release-notes-0.34.1-verified.sh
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
FILE="RELEASE-NOTES-0.34.1.md"
BEFORE="f1500605cebf857462b66832823050c0846b07004ca2bd16fca1596c2feaea2d"
AFTER="67997ce45bbd0c46fba0cf64401e749de9c92a66d29d84c667683ba07fe7c59e"

# Go to the top folder of the git project this script was started in.
cd "$(git rev-parse --show-toplevel)"
# The project must be the right one.
[ -f main.go ] && [ -f go.mod ] || fail "this is not the project folder (main.go or go.mod missing)"
# Say where we are.
echo "Project folder: $(pwd)"

# The branch we are on.
BRANCH="$(git rev-parse --abbrev-ref HEAD)"
# Never change main directly.
[ "$BRANCH" != "main" ] || fail "you are on main; create the branch first: git switch -c feature/release-notes-0.34.1-verified"
# Report the branch.
pass "on branch $BRANCH (not main)"

# The merge of pull request 65 must be in this branch: the notes file exists only then.
[ -f "$FILE" ] || fail "$FILE is missing; run git switch main && git pull first"
# Refuse to run twice: the run number is the sign.
if grep -q '46182831441' "$FILE"; then fail "$FILE already names the run: this script was already applied"; fi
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
cat > "$PATCH_FILE" <<'OCC_PATCH_145_END'
diff --git a/RELEASE-NOTES-0.34.1.md b/RELEASE-NOTES-0.34.1.md
index da8f403..840b48d 100644
--- a/RELEASE-NOTES-0.34.1.md
+++ b/RELEASE-NOTES-0.34.1.md
@@ -56,7 +56,10 @@ To update from an earlier release, follow "Update to a newer release" in the REA
 ## Verified so far
 
 - An automated suite of tests passes on Linux ARM64 (DGX Spark) for the final code of this release. The new tests cover the logo picture, its place on the monitor, About and Help pages, the white plate, and the logo in the comparison PDF (its pixels, its place on the first page only, and that the text starts under it).
-- The logo on the comparison PDF is covered by those automated tests; a real report has not been inspected by hand.
+- The GitHub workflow (go vet, build, start-up check and automated tests on each of the six systems) completed successfully on the final code of this release, commit `c5c8406`: [run 46182831441](https://github.com/kodati3shrini3/LLMsControlDock-2/actions/runs/46182831441). The tests passed on all six systems (Linux, Windows and macOS, each for x86-64 and ARM64 or Apple silicon).
+- The new GitHub check (formatting, go vet and all tests on Linux x64) passed on the pull request of this release and again on main after the merge.
+- The six files in this release were built by that GitHub workflow run (Go 1.27.4) from commit `c5c8406`, and each is listed with its checksum in `SHA256SUMS`. Building the same commit again on Linux ARM64 with Go 1.27.4, for all six systems, from a checkout without git tags (as the GitHub runner makes it) gives files that are byte-identical to the GitHub-built ones. From a clone that has the git tags the files differ, because Go then stamps a different version text into them.
+- The logo on the comparison PDF is covered by the automated tests; a real report has not been inspected by hand.
 
 ## Known limits
 
OCC_PATCH_145_END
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
for fact in 'run 46182831441' 'commit `c5c8406`' 'byte-identical' 'on all six systems'; do grep -q -- "$fact" "$FILE" || fail "the notes do not contain: $fact"; done
# Report it.
pass "the verified facts are in the notes"
# The word the owner does not want in documents must not be in the file.
if grep -q 'KISS' "$FILE"; then fail "the forbidden word is in $FILE"; fi
# Report it.
pass "no forbidden word"

# The summary.
echo "Result: $PASS passed, 0 failed"
# What to do next.
echo "NEXT  commit, push, open the pull request, wait for the green check, merge; then tag v0.34.1 on c5c8406 and create the release."
# Show what changed in the project folder.
git status --short
