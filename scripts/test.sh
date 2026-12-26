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
	# Browser unit tests, when there are any. They need no browser. Node takes
	# its number of files at once from the CPU quota (two cores: one file), and
	# most files wait more than they compute, so the number is given.
	if ls browser/test/*.test.mjs >/dev/null 2>&1; then
		scripts/capped.sh nice -n 5 node --test --test-concurrency=4 browser/test/
	fi
fi

# Compiling may need more memory than running, so it gets its own cap.
# `go test -run '^$'` builds every test binary and runs no test.
CAP_MEM=4G CAP_TIMEOUT=600 scripts/capped.sh nice -n 3 sh -c \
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
# the flags wins.
export CAP_TIMEOUT="${CAP_TIMEOUT:-420}"
# $PKGS is split on purpose: it may hold several patterns.
# shellcheck disable=SC2086
CAP_MEM="${CAP_MEM:-$run_mem}" scripts/capped.sh nice -n 5 go test -p 4 -timeout "${CAP_TIMEOUT}s" "$@" $PKGS
