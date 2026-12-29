#!/usr/bin/env bash
# Run once by an owner, in a terminal, before the first release and after adding a platform.
# npm accepts a trusted publisher only for a package that exists, so this publishes an empty
# 0.0.0-placeholder under each missing name, then lets release.yml publish the real versions.
# npm asks for 2FA in the browser; tick "skip for the next 5 minutes" there to be asked once.
set -euo pipefail
cd "$(dirname "$0")/.."

npm() { command npx --yes --package npm@^12 npm "$@"; }

out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
echo "Logged in to npm as $(npm whoami)"

node npm/pack.mjs --placeholder "$out/packages" > "$out/order"
while read -r dir <&3; do
  name=$(node -p 'require(process.argv[1]).name' "$dir/package.json")
  if npm view "$name" name > /dev/null 2>&1; then
    echo "$name exists"
  else
    npm publish "$dir" --access public --tag placeholder
  fi
done 3< "$out/order"

while read -r dir <&3; do
  name=$(node -p 'require(process.argv[1]).name' "$dir/package.json")
  # Fails when the package already has a trusted publisher, which is fine on a second run.
  npm trust github "$name" --repo tranphucbol/telegram-mcp --file release.yml --allow-publish --yes ||
    echo "check $name: npm trust list $name"
  sleep 2
done 3< "$out/order"
