#!/bin/sh
# Runs a command under a hard resource cap, so a runaway test cannot freeze the
# machine. Every test and tool in this repository starts through this script.
#
#   scripts/capped.sh <command> [args...]
#
# Overrides: CAP_MEM (default 1G), CAP_TIMEOUT in seconds (default 180),
# CAP_TASKS (default 128 processes and threads).
# Exit code 137 or 143 means the cap killed the command.
set -eu

exec systemd-run --user --scope --quiet \
	-p MemoryMax="${CAP_MEM:-1G}" -p MemorySwapMax=0 \
	-p TasksMax="${CAP_TASKS:-128}" -p CPUQuota=200% \
	-- timeout "${CAP_TIMEOUT:-180}" sh -c 'ulimit -c 0; exec "$@"' sh "$@"
