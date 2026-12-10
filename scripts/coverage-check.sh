#!/usr/bin/env bash
set -euo pipefail

profile="${1:?usage: coverage-check.sh <profile> <minimum-percent>}"
minimum="${2:?usage: coverage-check.sh <profile> <minimum-percent>}"

if [[ ! -f "$profile" ]]; then
  echo "coverage profile not found: $profile" >&2
  exit 1
fi
if [[ ! "$minimum" =~ ^[0-9]+([.][0-9]+)?$ ]]; then
  echo "minimum coverage is not numeric: $minimum" >&2
  exit 1
fi

total="$(go tool cover -func="$profile" | awk '/^total:/ {gsub(/%/, "", $3); print $3}')"
if [[ -z "$total" ]]; then
  echo "could not read total coverage from $profile" >&2
  exit 1
fi

awk -v total="$total" -v minimum="$minimum" 'BEGIN {
  if (total + 0 < minimum + 0) {
    printf "coverage %.1f%% is below minimum %.1f%%\n", total, minimum > "/dev/stderr"
    exit 1
  }
  printf "coverage %.1f%% (minimum %.1f%%)\n", total, minimum
}'
