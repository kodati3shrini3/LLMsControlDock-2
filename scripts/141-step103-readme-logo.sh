#!/usr/bin/env bash
# Script 141 (README: the logo): the README starts with the wide logo instead of the plain title line. GitHub shows the README in its dark theme for many visitors, and the word "Control" in the logo is dark navy, so the README uses its own copy of the logo on a white background: the new file docs/logo-readme.png (964 by 128 pixels, 32 KB). The heading stays a level-1 heading and the picture's text alternative is the program name. Not part of the program: nothing in the executable changes. The version stays 0.34.0.
# Run it on the branch of scripts 139 and 140: cd ~/LLMsControlDock-2 && bash scripts/141-step103-readme-logo.sh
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

# The README and its expected sha256 BEFORE and AFTER, and the new picture's sha256.
README_BEFORE="6568b8753cd19a0024f665339f75d45723c246bf45eee56f35d973c43b3ec70f"
README_AFTER="1b5430279ef4b36ceaadb4169ff8050d206cdb0543e4466c4cb8fbe8d8d44b12"
PNG_AFTER="04c54dc1e06beec1e231594ee6fb17a8769a856dd840fa45cb0cc886b91dcfdc"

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

# Script 139 must be applied first (the picture of the program is the sign).
[ -f web/logo.png ] || fail "script 139 is not applied on this branch"
# Report it.
pass "script 139 is applied"
# Refuse to run twice: the new picture is the sign.
[ ! -e docs/logo-readme.png ] || fail "docs/logo-readme.png already exists: this script was already applied"
# Report it.
pass "this change is not applied yet"

# The README must be exactly the version the patch was made against.
[ "$(sha README.md)" = "$README_BEFORE" ] || fail "README.md is not the expected version (sha256 differs); tell Claude which state you are in"
# Report it.
pass "README.md is the expected version"

# The temporary file for the patch.
PATCH_FILE="$(mktemp)"
# Remove the temporary file at the end, whatever happens.
trap 'rm -f "$PATCH_FILE"' EXIT
# Write the embedded patch into the temporary file; the quoted marker stops the shell from changing anything inside.
cat > "$PATCH_FILE" <<'OCC_PATCH_141_END'
diff --git a/README.md b/README.md
index 9655d0e..572df62 100644
--- a/README.md
+++ b/README.md
@@ -1,4 +1,4 @@
-# LLMsControlDock
+<h1 align="center"><img src="docs/logo-readme.png" alt="LLMsControlDock" width="380"></h1>
 
 A small program that watches an [Ollama](https://ollama.com) server and lets you control it from one web page: see which models are loaded, load and unload them, change their settings, test their speed and compare them. It runs on your own computer and needs nothing but Ollama and a web browser.
 
diff --git a/docs/logo-readme.png b/docs/logo-readme.png
new file mode 100644
index 0000000000000000000000000000000000000000..a01e9bad0469df7f32e17c1743e3005287dc2f10
GIT binary patch
literal 32516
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

literal 0
HcmV?d00001

OCC_PATCH_141_END
# First only CHECK that the patch fits; nothing is changed yet.
git apply --check "$PATCH_FILE" || fail "git apply --check refused the patch; nothing was changed"
# Report it.
pass "git apply --check: the patch fits"
# Now apply it for real (the patch carries the picture as a binary).
git apply "$PATCH_FILE" || fail "git apply failed"
# Report it.
pass "patch applied"

# Both files must be exactly what was checked in the sandbox.
[ "$(sha README.md)" = "$README_AFTER" ] || fail "README.md has an unexpected sha256 after the change"
# The picture too.
[ "$(sha docs/logo-readme.png)" = "$PNG_AFTER" ] || fail "docs/logo-readme.png has an unexpected sha256"
# Report it.
pass "README.md and the picture have the expected sha256"

# The README must be among the changed tracked files.
git diff --name-only | grep -qx README.md || fail "README.md is not shown as changed"
# Report it.
pass "README.md is changed"

# The only untracked files may be those of this work: nothing else may have appeared.
OTHERS="$(git ls-files --others --exclude-standard | grep -v -x -e web/logo.png -e logo_test.go -e docs/logo-readme.png -e 'scripts/139-step101-app-logo.sh' -e 'scripts/140-step102-logo-smaller-no-border.sh' -e 'scripts/140b-step102b-logo-finish-checks.sh' -e 'scripts/141-step103-readme-logo.sh' || true)"
# Anything else is a surprise.
[ -z "$OTHERS" ] || fail "unexpected new files: $OTHERS"
# Report it.
pass "no unexpected new files"

# The first line is the logo heading and the old title line is gone.
head -n 1 README.md | grep -q '^<h1 align="center"><img src="docs/logo-readme.png" alt="LLMsControlDock" width="380"></h1>$' || fail "the first line of README.md is not the logo heading"
# Report it.
pass "the README starts with the logo heading"
# The word the owner does not want in documents must not be in the README.
if grep -q 'KISS' README.md; then fail "the forbidden word is in README.md"; fi
# Report it.
pass "the README does not use the forbidden word"

# The test that reads the README (licence, holder and version are checked there).
go test -count=1 -run 'TestLicenceFilesAgreeWithThePage' ./... > /dev/null 2>&1 || fail "the README test failed; run: go test -run TestLicenceFilesAgreeWithThePage ./..."
# Report it.
pass "the README test passes"

# The summary.
echo "Result: $PASS passed, 0 failed"
# What to do next.
echo "NEXT  the logo shows on GitHub only after the push; the next step is the logo on the PDF reports."
# Show what changed in the project folder.
git status --short
