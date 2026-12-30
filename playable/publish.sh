#!/bin/sh
# Publish the checked-in standalone build. Works with either Vercel root.
set -eu
src="$(dirname "$0")/dist/Second-Opinion.html"
mkdir -p public
if [ -z "${SUPABASE_URL:-}" ] && [ -z "${SUPABASE_PUBLISHABLE_KEY:-}" ]; then
    cp "$src" public/index.html
    exit 0
fi
# Only public, hosted project settings belong in the downloadable page.
# Reject missing/invalid pairs and prevent HTML injection or secret exposure.
case "${SUPABASE_URL:-}" in
    *[!a-z0-9:./]*|'') echo 'Invalid SUPABASE_URL' >&2; exit 1 ;;
esac
case "${SUPABASE_PUBLISHABLE_KEY:-}" in
    *[!a-zA-Z0-9_-]*|'') echo 'Invalid SUPABASE_PUBLISHABLE_KEY' >&2; exit 1 ;;
esac
if ! printf '%s\n' "$SUPABASE_URL" | grep -Eq '^https://[a-z0-9]{20}\.supabase\.co$' ||
   ! printf '%s\n' "$SUPABASE_PUBLISHABLE_KEY" | grep -Eq '^sb_publishable_[a-zA-Z0-9_-]+$'; then
    echo 'Set the project URL and a public sb_publishable_ key together.' >&2
    exit 1
fi
LC_ALL=C sed "s|<meta id=\"results-config\" .*|<meta id=\"results-config\" data-url=\"$SUPABASE_URL\" data-key=\"$SUPABASE_PUBLISHABLE_KEY\">|" "$src" > public/index.html
