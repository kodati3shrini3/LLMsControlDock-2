#!/usr/bin/env bash
# Script 143 (CI: check every pull request and every push to main): adds one new workflow file, .github/workflows/ci.yml. On GitHub it checks the formatting (gofmt), runs go vet and runs every test, on Linux x64 only, for every pull request and every push to main. It builds nothing for download and publishes nothing; the existing manual workflow build.yml (all six systems) is NOT changed. Not part of the program: the executable and the version (0.34.0) stay as they are. It starts working on GitHub after the pull request is opened (its own pull request is the first run).
# Run it on the branch of scripts 139 to 142: cd ~/LLMsControlDock-2 && bash scripts/143-step105-ci-check-workflow.sh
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

# The new file, and the expected sha256 of it and of the untouched manual workflow.
NEW=".github/workflows/ci.yml"
NEW_AFTER="f5a80d495bbf4c904950bd0170d61b0bbbbbceb85afd3f21d3d2b4daa1f937c2"
BUILD=".github/workflows/build.yml"
BUILD_SHA="c8963e8dab722d687b7a1960a987806f19620d3ec182604afe179eb2c4cdd32c"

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

# Refuse to run twice.
[ ! -e "$NEW" ] || fail "$NEW already exists: this script was already applied"
# Report it.
pass "this change is not applied yet"
# The manual workflow must be exactly the version the new one was written beside.
[ "$(sha "$BUILD")" = "$BUILD_SHA" ] || fail "$BUILD is not the expected version (sha256 differs); tell Claude which state you are in"
# Report it.
pass "$BUILD is the expected version"

# The temporary file for the patch.
PATCH_FILE="$(mktemp)"
# Remove the temporary file at the end, whatever happens.
trap 'rm -f "$PATCH_FILE"' EXIT
# Write the embedded patch into the temporary file; the quoted marker stops the shell from changing anything inside.
cat > "$PATCH_FILE" <<'OCC_PATCH_143_END'
diff --git a/.github/workflows/ci.yml b/.github/workflows/ci.yml
new file mode 100644
index 0000000..b6eb40c
--- /dev/null
+++ b/.github/workflows/ci.yml
@@ -0,0 +1,65 @@
+# Check the code on GitHub every time it changes: on every pull request and on every push to main it checks the formatting, runs Go's own checker and runs every test, on Linux x64 only (the cheapest system). It builds nothing for download and never publishes a release; the manual workflow "Build and test (manual, per system)" does the builds for all six systems.
+name: Check (every push to main and every pull request)
+
+# When it runs: a pull request (any branch), and a push to main (that is, after a merge). A push to any other branch does not start it by itself, so a branch with an open pull request is not checked twice.
+on:
+  # Any pull request.
+  pull_request:
+  # A push to main only.
+  push:
+    branches: [main]
+
+# The workflow may only read the repository; it has no secrets and no write rights.
+permissions:
+  contents: read
+
+# A newer push to the same branch or pull request stops the older run, so no minutes are wasted on an outdated state.
+concurrency:
+  # One group for each pull request or branch.
+  group: check-${{ github.workflow }}-${{ github.ref }}
+  # Stop the older run.
+  cancel-in-progress: true
+
+# The program uses no C code.
+env:
+  CGO_ENABLED: "0"
+  # The Go version used: the newest line that Go still supports (the same as the manual build workflow).
+  GO_VERSION: "1.27"
+
+jobs:
+  # One job, on the cheapest system.
+  check:
+    runs-on: ubuntu-24.04
+    timeout-minutes: 20
+    steps:
+      # Get the code, without leaving the access token in the folder (same pinned version as the manual workflow).
+      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
+        with:
+          persist-credentials: false
+      # Install Go (same pinned version as the manual workflow).
+      - uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0
+        with:
+          go-version: ${{ env.GO_VERSION }}
+          cache: false
+      # Say which Go this run uses.
+      - name: Show the Go version
+        run: go version
+      # The code must be formatted the Go way: the list of unformatted files must be empty.
+      - name: gofmt
+        run: |
+          unformatted="$(gofmt -l .)"
+          if [ -n "$unformatted" ]; then echo "These files are not formatted (run gofmt -w on them):"; echo "$unformatted"; exit 1; fi
+      # Go's own checker for suspicious code.
+      - name: go vet
+        run: go vet ./...
+      # Run every test and list the failing ones in the summary of the run.
+      - name: go test
+        shell: bash
+        run: |
+          go test -count=1 ./... 2>&1 | tee test.log
+          status="${PIPESTATUS[0]}"
+          {
+            echo "### Tests on linux-amd64: exit code $status"
+            grep -E '^--- FAIL' test.log | sort -u || true
+          } >> "$GITHUB_STEP_SUMMARY"
+          exit "$status"
OCC_PATCH_143_END
# First only CHECK that the patch fits; nothing is changed yet.
git apply --check "$PATCH_FILE" || fail "git apply --check refused the patch; nothing was changed"
# Report it.
pass "git apply --check: the patch fits"
# Now apply it for real.
git apply "$PATCH_FILE" || fail "git apply failed"
# Report it.
pass "patch applied"

# The new file must be exactly what was checked in the sandbox.
[ "$(sha "$NEW")" = "$NEW_AFTER" ] || fail "$NEW has an unexpected sha256 after the change"
# Report it.
pass "$NEW has the expected sha256"
# The manual workflow must be untouched.
[ "$(sha "$BUILD")" = "$BUILD_SHA" ] || fail "$BUILD changed, but it must not"
# Report it.
pass "$BUILD is unchanged"

# The triggers: pull requests, and pushes to main only.
grep -q '^  pull_request:$' "$NEW" && grep -q '^    branches: \[main\]$' "$NEW" || fail "the triggers are not as planned"
# Report it.
pass "triggers: pull requests and pushes to main"
# The workflow may only read; no write right and no secrets anywhere.
grep -q '^  contents: read$' "$NEW" || fail "contents: read is missing"
# No write rights and no secrets in the instructions (the comment lines are left out of this check).
if grep -v '^[[:space:]]*#' "$NEW" | grep -q -E 'write|secrets\.'; then fail "the workflow mentions a write right or a secret"; fi
# Report it.
pass "read-only rights, no secrets"
# The two actions must be pinned to the same commits as in the manual workflow.
for sha_pin in 3d3c42e5aac5ba805825da76410c181273ba90b1 b7ad1dad31e06c5925ef5d2fc7ad053ef454303e; do grep -q "$sha_pin" "$NEW" && grep -q "$sha_pin" "$BUILD" || fail "the action pin $sha_pin differs between the two workflows"; done
# Report it.
pass "the actions are pinned to the same commits as build.yml"
# Only Linux x64: one runner, and no matrix.
grep -q 'runs-on: ubuntu-24.04$' "$NEW" || fail "the runner is not ubuntu-24.04"
# No matrix.
if grep -q 'matrix' "$NEW"; then fail "the workflow has a matrix; it must run on Linux x64 only"; fi
# Report it.
pass "Linux x64 only"
# The word the owner does not want in documents must not be in the file.
if grep -q 'KISS' "$NEW"; then fail "the forbidden word is in $NEW"; fi
# Report it.
pass "no forbidden word"
# The same three checks the workflow runs must pass here too, so the first run on GitHub is not a surprise.
[ -z "$(gofmt -l .)" ] || fail "gofmt finds unformatted files: $(gofmt -l . | tr '\n' ' ')"
# Report it.
pass "gofmt is clean (as the workflow will check)"
# Go's own checks.
go vet ./... > /dev/null 2>&1 || fail "go vet failed; run: go vet ./..."
# Report it.
pass "go vet is clean (as the workflow will check)"

# The summary.
echo "Result: $PASS passed, 0 failed"
# What to do next.
echo "NEXT  the full test run (go test ./...), then the release preparation 0.34.1."
# Show what changed in the project folder.
git status --short
