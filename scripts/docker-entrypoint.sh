#!/bin/sh
set -eu

if [ -z "${M365_LISTEN:-}" ]; then
  M365_LISTEN="0.0.0.0:${PORT:-4141}"
  export M365_LISTEN
fi

exec /app/m365-copilot2api "$@"
