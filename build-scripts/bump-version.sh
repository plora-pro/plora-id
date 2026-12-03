#!/usr/bin/env bash
# (JDLH): Writes the next release version to VERSION, from origin/main and the v* tags.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo"
re='^[0-9]{4}\.[0-9]{2}\.[0-9]{2}\.[1-9][0-9]*$'
fail() { echo "bump-version: $*" >&2; exit 1; }

git fetch -q origin main --tags || fail "could not fetch main and tags from origin"

n=0
main_v=""
if git cat-file -e origin/main:VERSION 2>/dev/null; then
  raw="$(git show origin/main:VERSION; echo x)"
  raw="${raw%x}"
  main_v="${raw%$'\n'}"
  [ "$raw" = "$main_v"$'\n' ] && [[ $main_v =~ $re ]] || fail "origin/main has a malformed VERSION (must be one line, yyyy.mm.dd.N): '$main_v'"
  n=${main_v##*.}
fi

newest_tag=""
for t in $(git tag -l 'v*'); do
  v=${t#v}
  [[ $v =~ $re ]] || continue
  tn=${v##*.}
  if (( tn > n )); then n=$tn; newest_tag=$t; fi
done

old="$(cat VERSION 2>/dev/null || true)"
new="$(date -u +%Y.%m.%d).$((n + 1))"
echo "$new" > VERSION

echo "origin/main: ${main_v:-(no VERSION)}${newest_tag:+, newest tag: $newest_tag}"
echo "VERSION: ${old:-(none)} -> $new"
