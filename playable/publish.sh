#!/bin/sh
# Publish the checked-in standalone build. Works with either Vercel root.
set -eu
game="$(dirname "$0")"
src="$game/dist/Second-Opinion.html"
destination="$(node "$game/google-sheets/relay.js")"
mkdir -p public
if [ -z "$destination" ]; then
    cp "$src" public/index.html
else
    LC_ALL=C sed "s|<meta id=\"results-config\" data-destination-id=\"\">|<meta id=\"results-config\" data-destination-id=\"$destination\">|" "$src" > public/index.html
fi
