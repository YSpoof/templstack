#!/bin/sh
# Runs the end-to-end tests, which drive Google Chrome against the examples,
# the browser pages and the integration application. A browser needs more
# memory and threads than the default cap allows, so these tests have their
# own cap and are not part of test.sh. The tests run without the session
# bus address, which capped.sh needed to create the scope: Chrome would
# otherwise ask systemd over D-Bus for a scope of its own, outside the cap.
#
#   scripts/e2e.sh [go test flags]
set -eu
cd "$(dirname "$0")/.."

CAP_MEM=4G CAP_TIMEOUT=600 scripts/capped.sh nice -n 3 \
	go test -p 4 -tags e2e -run '^$' ./examples/... ./browser/... ./internal/integration/... >/dev/null

CAP_MEM=3G CAP_TASKS=1024 CAP_TIMEOUT="${CAP_TIMEOUT:-300}" scripts/capped.sh env -u DBUS_SESSION_BUS_ADDRESS nice -n 5 \
	go test -p 1 -tags e2e -count=1 "$@" ./examples/... ./browser/... ./internal/integration/...
