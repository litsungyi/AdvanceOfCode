#! /bin/bash

if [[ $# -ne 2 ]]; then
  echo "Usage ./run.sh {day} {part}"
  exit 1
fi

source "$(dirname "$0")/env.sh"

PART="$2"
FILE="./${DIR}/day-${DAY}-${PART}.${EXT}"
BIN="${TMPDIR:-/tmp}/aoc-${YEAR}-${DAY}-${PART}"

case "${PROG_LANG}" in
python) python3 "${FILE}" ;;
go) go run "${FILE}" ;;
ruby) ruby "${FILE}" ;;
node) node "${FILE}" ;;
elixir) elixir "${FILE}" ;;
cpp) g++ -std=c++20 -O2 -o "${BIN}" "${FILE}" && "${BIN}" ;;
rust) rustc -O -o "${BIN}" "${FILE}" && "${BIN}" ;;
esac
