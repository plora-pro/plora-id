#!/usr/bin/env bash
# (KGHK): Builds plora-id: the Go server binary into build/plora-id, and (without "jar") the Docker image plora-id:<VERSION>.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo"
project=plora-id
dockerfile=docker/Dockerfile
binary="build/$project"
re='^[0-9]{4}\.[0-9]{2}\.[0-9]{2}\.[1-9][0-9]*$'
fail() { echo "build: $*" >&2; exit 1; }

mode="${1:-}"
case "$mode" in
  ""|jar) ;;
  *) fail "unknown argument '$mode' (use no argument, or: jar)" ;;
esac

[ -f VERSION ] || fail "VERSION file is missing (create it with build-scripts/bump-version.sh)"
version="$(tr -d '[:space:]' < VERSION)"
[[ $version =~ $re ]] || fail "VERSION '$version' is not yyyy.mm.dd.N"
command -v docker >/dev/null || fail "docker is not on PATH"

# The Dockerfile's backend-builder stage builds the frontend, then the binary at /build/pocket-id
echo "==> Building the server binary $binary (version $version)"
rm -rf build
mkdir -p build
docker build --provenance=false --build-arg PACKAGE_MIRROR --target backend-builder \
  --iidfile build/.builder-id -f "$dockerfile" .
builder="$(cat build/.builder-id)"
cid="$(docker create "$builder")"
trap 'docker rm -f "$cid" >/dev/null 2>&1 || true; docker rmi "$builder" >/dev/null 2>&1 || true' EXIT
docker cp "$cid:/build/pocket-id" "$binary"
rm -f build/.builder-id
[ -x "$binary" ] || fail "the build finished but $binary is missing"
echo "Built $binary"

[ "$mode" = jar ] && exit 0

revision="$(git rev-parse -q --verify HEAD 2>/dev/null || echo unknown)"
echo "==> Building the Docker image ${project}:${version}"
# PACKAGE_MIRROR (set on the CI runner) is passed only when it is set; see the Dockerfile's (SEVK).
docker build --pull --provenance=false --build-arg PACKAGE_MIRROR \
  --label "org.opencontainers.image.version=${version}" \
  --label "org.opencontainers.image.revision=${revision}" \
  --label "org.opencontainers.image.source=https://github.com/plora-pro/plora-id" \
  -t "${project}:${version}" -f "$dockerfile" .
echo "Built image ${project}:${version}"
