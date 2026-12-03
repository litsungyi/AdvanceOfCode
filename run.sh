#! /bin/bash

if [[ $# -ne 2 || ! "$1" =~ ^[0-9]+$ ]]; then
  echo "Usage ./run.sh {day} {part}"
  exit 1
fi

YEAR=2026
DAY="$(printf '%02d' "$((10#$1))")"
PART="$2"

go run "./${YEAR}/day-${DAY}/day-${DAY}-${PART}.go"
