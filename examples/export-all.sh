#!/usr/bin/env sh
set -eu

chatx export-all \
  --input "${1:?usage: export-all.sh EXPORT_PATH OUTPUT_DIR}" \
  --project "Workshop" \
  --format md \
  --output "${2:?usage: export-all.sh EXPORT_PATH OUTPUT_DIR}"
