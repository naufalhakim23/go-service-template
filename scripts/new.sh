#!/usr/bin/env bash
# Scaffold a new service from this template.
#
#   ./scripts/new.sh github.com/acme/billing-svc [target-dir]
#
# Uses gonew when the template is published to a module proxy, otherwise copies
# the local checkout and rewrites the module path.
set -euo pipefail

TEMPLATE_MODULE="github.com/naufalhakim23/go-service-template"
TEMPLATE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

DST_MODULE="${1:-}"
if [[ -z "$DST_MODULE" ]]; then
	echo "usage: $0 <module-path> [target-dir]" >&2
	exit 1
fi

DST_DIR="${2:-$(basename "$DST_MODULE")}"
if [[ -e "$DST_DIR" ]]; then
	echo "$DST_DIR already exists" >&2
	exit 1
fi

if command -v gonew >/dev/null 2>&1 && [[ "${USE_GONEW:-1}" == "1" ]] &&
	gonew "$TEMPLATE_MODULE" "$DST_MODULE" "$DST_DIR" 2>/dev/null; then
	echo "scaffolded with gonew"
else
	# Local copy fallback: works before the template is pushed anywhere.
	mkdir -p "$DST_DIR"
	tar -C "$TEMPLATE_DIR" --exclude .git --exclude bin --exclude .env -cf - . | tar -C "$DST_DIR" -xf -
	grep -rl "$TEMPLATE_MODULE" "$DST_DIR" | xargs sed -i.bak "s|$TEMPLATE_MODULE|$DST_MODULE|g"
	find "$DST_DIR" -name '*.bak' -delete
	echo "scaffolded from local template"
fi

cd "$DST_DIR"
cp .env.example .env
rm -f scripts/new.sh

# The new repo's README is about the new service, so retitle it and drop the
# scaffolding section that only applies to the template itself.
awk -v name="$(basename "$DST_MODULE")" '
	NR == 1 { print "# " name; next }
	/^## Create a new service$/ { skip = 1 }
	/^## Run$/ { skip = 0 }
	!skip
' README.md >README.tmp && mv README.tmp README.md
git init -q
go mod tidy
go build ./...

echo
echo "created $DST_DIR ($DST_MODULE)"
echo "  make db-up && make start"
