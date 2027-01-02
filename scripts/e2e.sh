#!/bin/sh
# Runs the end-to-end tests, which drive Google Chrome against the examples,
# the browser pages, the integration application, the browser cases and the
# differential test's own trees. A browser needs more
# memory and threads than the default cap allows, so these tests have their
# own cap and are not part of test.sh. The tests run without the session
# bus address, which capped.sh needed to create the scope: Chrome would
# otherwise ask systemd over D-Bus for a scope of its own, outside the cap.
#
# They run in a network namespace of their own, with only the loopback
# interface, in a user namespace where they are root (Chrome starts with
# --no-sandbox). Chrome fails every request still waiting for a connection
# with ERR_NETWORK_CHANGED when an interface of its network gains or loses
# an address, as starting or stopping a Docker container does, also those
# to 127.0.0.1: a page whose runtime was loading then stays without it.
#
#   scripts/e2e.sh [go test flags]
#
# PKGS limits them to some packages (default: all of the above).
# E2E_P is how many packages run at once (default 1), each with its own
# Chrome and servers.
# $PKGS is split on purpose: it may hold several patterns.
# shellcheck disable=SC2086
set -eu
cd "$(dirname "$0")/.."
PKGS="${PKGS:-./examples/... ./browser/... ./internal/integration/... ./internal/browsercases/... ./internal/differ/...}"

# Ten minutes do for the build on a warm build cache; a caller that allows
# more (the release check on a busy machine) gets what it allows, as in
# test.sh.
build_timeout=600
[ "${CAP_TIMEOUT:-0}" -gt "$build_timeout" ] && build_timeout=$CAP_TIMEOUT
CAP_MEM=4G CAP_TIMEOUT=$build_timeout scripts/capped.sh nice -n 3 \
	go test -p 4 -tags e2e -run '^$' $PKGS >/dev/null

CAP_MEM=3G CAP_TASKS=1024 CAP_TIMEOUT="${CAP_TIMEOUT:-300}" scripts/capped.sh env -u DBUS_SESSION_BUS_ADDRESS \
	unshare --map-root-user --net sh -c 'ip link set lo up && exec nice -n 5 "$@"' sh \
	go test -p "${E2E_P:-1}" -tags e2e -count=1 "$@" $PKGS
