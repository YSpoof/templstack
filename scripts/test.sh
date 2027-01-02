#!/bin/sh
# Checks formatting, the syntax of the browser's files and their node tests,
# then builds, vets and tests the Go packages. Every step but the gofmt check
# goes through capped.sh.
#
#   scripts/test.sh [go test flags]
#   PKGS=./internal/transpile/... scripts/test.sh -run TestRejected
#
# PKGS limits vet and the Go tests to some packages (default ./...); the
# formatting check and the browser's steps always cover the whole checkout.
# GO_ONLY=1 leaves those two out, for a second run on the same tree.
set -eu
cd "$(dirname "$0")/.."
export PKGS="${PKGS:-./...}"

if [ -z "${GO_ONLY:-}" ]; then
	# .templstack is working space (a build's temporary files may be there).
	unformatted=$(find . \( -path ./.git -o -path ./.templstack \) -prune -o -name '*.go' -print0 | xargs -0 gofmt -l)
	if [ -n "$unformatted" ]; then
		echo "not formatted with gofmt:"
		echo "$unformatted"
		exit 1
	fi

	# One capped run for all files: a scope per file took longer than the check.
	printf '%s\0' browser/*.js browser/e2e/*.js browser/e2e/*/*.js browser/test/*.mjs |
		scripts/capped.sh xargs -0 -n 1 -P 2 node --check
	# Browser unit tests. They need no browser. Node takes its number of files
	# at once from the CPU quota (two cores: one file), and most files wait
	# more than they compute, so the number is given.
	scripts/capped.sh nice -n 5 node --test --test-concurrency=4 browser/test/
fi

# Compiling may need more memory than running, so it gets its own cap.
# `go test -run '^$'` builds every test binary and runs no test. Ten minutes
# do on a warm build cache; a caller that allows more (the release check on a
# busy machine with a cold cache) gets what it allows.
build_timeout=600
[ "${CAP_TIMEOUT:-0}" -gt "$build_timeout" ] && build_timeout=$CAP_TIMEOUT
CAP_MEM=4G CAP_TIMEOUT=$build_timeout scripts/capped.sh nice -n 3 sh -c \
	'go vet -p 4 $PKGS && go test -p 4 -run "^$" $PKGS >/dev/null'

# The command's tests build and run small programs through the development
# loop, which takes a couple of minutes on a busy machine: more than the
# default time cap.
# The race detector multiplies a test binary's memory: four of them at once
# do not fit the default cap.
case " $* " in
*" -race "*) run_mem=3G ;;
*) run_mem=1G ;;
esac
# go test's own limit per package (10 minutes unless told) follows the time
# cap, so a busy machine gets the time CAP_TIMEOUT gives it; a -timeout among
# the flags wins. It is nine tenths of the cap: go test counts it from the
# package's start and names a package that hangs, while the cap counts from
# the run's start and ends it without a word, so a hang is named only in a
# package that started in the first tenth of the cap.
export CAP_TIMEOUT="${CAP_TIMEOUT:-420}"
# $PKGS is split on purpose: it may hold several patterns.
# shellcheck disable=SC2086
CAP_MEM="${CAP_MEM:-$run_mem}" scripts/capped.sh nice -n 5 go test -p 4 -timeout "$((CAP_TIMEOUT * 9 / 10))s" "$@" $PKGS
