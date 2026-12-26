#!/bin/sh
# Runs a command under a hard resource cap, so a runaway test cannot freeze the
# machine. Every test and tool in this repository starts through this script.
#
#   scripts/capped.sh <command> [args...]
#
# Overrides: CAP_MEM (default 1G), CAP_TIMEOUT in seconds (default 180),
# CAP_TASKS (default 128 processes and threads), CAP_CPU (default 200%, two
# cores).
# Exit code 124 means the time cap ended the command, 137 that the memory
# cap killed it.
#
# Go's build trees go to .templstack/gotmp of this checkout unless GOTMPDIR is
# set: where /tmp is memory (tmpfs), a whole build there counts against the
# machine's memory, and several at once can exhaust it.
set -eu

if [ -z "${GOTMPDIR:-}" ]; then
	GOTMPDIR=$(cd "$(dirname "$0")/.." && pwd)/.templstack/gotmp
	mkdir -p "$GOTMPDIR"
	export GOTMPDIR
fi

exec systemd-run --user --scope --quiet \
	-p MemoryMax="${CAP_MEM:-1G}" -p MemorySwapMax=0 \
	-p TasksMax="${CAP_TASKS:-128}" -p CPUQuota="${CAP_CPU:-200%}" \
	-- timeout "${CAP_TIMEOUT:-180}" sh -c 'ulimit -c 0; exec "$@"' sh "$@"
