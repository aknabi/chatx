#!/usr/bin/env sh
set -eu
chatx export \
  --input "${1:?usage: export-one.sh EXPORT_PATH TITLE OUTPUT_PATH}" \
  --query "${2:?usage: export-one.sh EXPORT_PATH TITLE OUTPUT_PATH}" \
  --output "${3:?usage: export-one.sh EXPORT_PATH TITLE OUTPUT_PATH}"
