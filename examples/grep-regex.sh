#!/usr/bin/env sh
set -eu
chatx grep --input "${1:?usage: grep-regex.sh EXPORT_PATH REGEX}" --query "${2:?usage: grep-regex.sh EXPORT_PATH REGEX}" --regex
