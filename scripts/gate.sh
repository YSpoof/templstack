#!/bin/sh
# The full check before a release, in steps that also run alone. Each step
# runs whatever the one before gave; its output goes to <step>.log, and its
# exit code and seconds are printed. The exit code is 1 when a step failed.
#
#   scripts/gate.sh [gen|test|race|e2e|diff]...   (default: all, in this order)
#
#   gen   the generator leaves every committed file as it is
#   test  scripts/test.sh: format, syntax, the Node suite, vet, the Go tests
#   race  the packages with concurrent code, again under the race detector
#   e2e   scripts/e2e.sh without the tests named Differ
#   diff  the tests named Differ, two packages at once (the differential test
#         of internal/differ, every tree; a view check of examples/resources
#         bears the name too)
#
# GATE_LOGS is the directory of the logs (default .templstack/gate). The caps
# of capped.sh apply (CAP_CPU, CAP_TIMEOUT: here 3600 s for each command, the
# builds of test.sh and e2e.sh included). A package's own limit is a part of
# the time cap, so a slow machine is given more time with CAP_TIMEOUT alone.
set -eu
cd "$(dirname "$0")/.."
logs=${GATE_LOGS:-.templstack/gate}
mkdir -p "$logs"
export CAP_TIMEOUT="${CAP_TIMEOUT:-3600}"
# The steps choose their own packages: what the caller's shell holds for
# scripts/test.sh and scripts/e2e.sh must not narrow the check.
unset PKGS GO_ONLY E2E_P
# go test's limit for each package, a part of the time cap: 40 and 50 minutes
# of the default hour. go test counts it from the package's start and names a
# package that hangs, with its goroutines; the cap counts from the command's
# start and ends it without a word. So a hang is named only in a package that
# started in the first third (short) or sixth (long) of the cap.
short="-timeout=$((CAP_TIMEOUT * 2 / 3))s"
long="-timeout=$((CAP_TIMEOUT * 5 / 6))s"

gen() {
	CAP_MEM=4G scripts/capped.sh go run ./cmd/templstack generate ./examples internal/integration \
		ui/uitest/internal/fixture ui/uitest/internal/other ui/uitest/internal/gated ui/uitest/internal/slashed \
		browser/e2e internal/perf internal/coherence internal/gate internal/browsercases \
		internal/differ/testdata/drift internal/differ/testdata/landing internal/routes/handlertest/testdata/csrlayout \
		ui/uitest/internal/markform/plain ui/uitest/internal/markform/marked ui/uitest/internal/shardheld \
		ui/uitest/internal/args ui/uitest/internal/owned ui/uitest/internal/slasherr ui/uitest/internal/ownedup \
		ui/uitest/internal/hidden ui/uitest/internal/refresh internal/templgen/pagetest || return
	changed=$(git status --short --untracked-files=no) || return
	[ -z "$changed" ] || {
		echo "changed files:"
		echo "$changed"
		return 1
	}
}

# differPackages prints the packages that hold a differential test; the others
# would only be linked and started to run nothing.
differPackages() {
	grep -rlE '^func Test\w*Differ' --include='*_test.go' examples browser internal/integration internal/browsercases internal/differ |
		sed 's|/[^/]*$||; s|^|./|' | sort -u
}

[ $# -gt 0 ] || set -- gen test race e2e diff
for step in "$@"; do
	case $step in
	gen | test | race | e2e | diff) ;;
	*)
		echo "no step $step: gen, test, race, e2e, diff" >&2
		exit 2
		;;
	esac
done

failed=0
for step in "$@"; do
	begin=$(date +%s)
	code=0
	case $step in
	gen) gen ;;
	test) scripts/test.sh -count=1 "$short" ;;
	race) GO_ONLY=1 PKGS="./ui/... ./rx/... ./internal/render/..." scripts/test.sh -race -count=1 "$long" ;;
	e2e) scripts/e2e.sh -skip Differ -count=1 "$long" ;;
	diff) TEMPLSTACK_DIFF=1 E2E_P=2 PKGS=$(differPackages) scripts/e2e.sh -run Differ -count=1 "$short" -v ;;
	esac >"$logs/$step.log" 2>&1 || code=$?
	[ "$code" -eq 0 ] || failed=1
	echo "$step=$code $(($(date +%s) - begin))s"
done
exit $failed
