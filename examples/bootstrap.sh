#!/usr/bin/env sh
set -eu
chatx bootstrap \
  --input "${1:?usage: bootstrap.sh EXPORT_PATH MANIFEST OUTPUT}" \
  --manifest "${2:?usage: bootstrap.sh EXPORT_PATH MANIFEST OUTPUT}" \
  --output "${3:?usage: bootstrap.sh EXPORT_PATH MANIFEST OUTPUT}"
