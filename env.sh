# Sourced by new.sh and run.sh: reads .env, normalizes DAY, maps PROG_LANG to EXT.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ ! "$1" =~ ^[0-9]+$ ]]; then
  echo "Day must be a number, got '$1'"
  exit 1
fi
DAY="$(printf '%02d' "$((10#$1))")"

ENV_FILE="${ROOT}/.env"
[[ -e "${ENV_FILE}" ]] || ENV_FILE="${ROOT}/.env.example"

# Parse instead of `source`: assigning LANG in the shell would override the locale for child processes.
while IFS='=' read -r KEY VALUE; do
  case "${KEY}" in
  YEAR) YEAR="${VALUE}" ;;
  LANG) PROG_LANG="${VALUE}" ;;
  esac
done <"${ENV_FILE}"

YEAR="${YEAR:-$(date +%Y)}"

if [[ ! "${YEAR}" =~ ^[0-9]{4}$ ]]; then
  echo "YEAR in .env must be a 4-digit year, got '${YEAR}'"
  exit 1
fi

case "${PROG_LANG}" in
python) EXT=py ;;
go) EXT=go ;;
ruby) EXT=rb ;;
node) EXT=js ;;
elixir) EXT=exs ;;
cpp) EXT=cpp ;;
rust) EXT=rs ;;
*)
  echo "LANG in .env must be one of: python go ruby node elixir cpp rust, got '${PROG_LANG}'"
  exit 1
  ;;
esac

DIR="${YEAR}/day-${DAY}"
