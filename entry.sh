#!/bin/sh
# One image, four binaries: the first container arg picks the deployable
# (api | worker | scheduler | console), the rest are passed through.
#   docker run image api
#   docker run image worker --worker stale-orders
#   docker run image console orders:backfill --dry-run
set -e
BIN="${1:-api}"
shift 2>/dev/null || true
exec "/app/bin/${BIN}" "$@"
