#!/usr/bin/env sh
set -eu

chatx search \
  --input "${1:?usage: search.sh EXPORT_PATH}" \
  --query "standing water"
