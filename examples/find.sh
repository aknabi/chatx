#!/usr/bin/env sh
set -eu
chatx find --input "${1:?usage: find.sh EXPORT_PATH QUERY}" --query "${2:?usage: find.sh EXPORT_PATH QUERY}"
