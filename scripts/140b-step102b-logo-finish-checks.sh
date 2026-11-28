#!/usr/bin/env bash
# Script 140b (finishes script 140): script 140 applied its patch correctly (all six files had the right sha256) but stopped at its own file-list check, because the sort order of file names differs between computers. This script only runs the remaining checks, with a fixed sort order; it changes no file.
# Run it on the branch of script 139 and 140: cd ~/LLMsControlDock-2 && bash scripts/140b-step102b-logo-finish-checks.sh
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

# The six files and the sha256 each must have after script 140.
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
# Never run on main.
[ "$BRANCH" != "main" ] || fail "you are on main; switch to feature/app-logo"
# Report the branch.
pass "on branch $BRANCH (not main)"

# Every file must have the sha256 of the finished state.
for f in "${!AFTER[@]}"; do [ "$(sha "$f")" = "${AFTER[$f]}" ] || fail "$f does not have the expected sha256"; done
# Report it.
pass "all ${#AFTER[@]} files have the expected sha256"

# The tracked files that differ from the last commit, in the fixed order.
CHANGED="$(git diff --name-only | sort | tr '\n' ' ')"
# The expected seven, in the same fixed order.
EXPECT="$(printf '%s\n' about.go web.go web/about.html web/app.css web/help.html web/index.html | sort | tr '\n' ' ')"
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
go test -count=1 -run 'AppLogo|LogoPlate|Logo|Brand|Help|About|Theme|BackArrow|Licence' ./... > /dev/null 2>&1 || fail "the page tests failed"
# Report it.
pass "the logo and page tests pass"

# The summary.
echo "Result: $PASS passed, 0 failed"
# What to do next.
echo "NEXT  build and look again: go build -o bin/LLMsControlDock . && bin/LLMsControlDock -listen 127.0.0.1:8799"
# Show what changed in the project folder.
git status --short
