#!/usr/bin/env bash
# (KGHK): Builds plora-id: "package" builds the server binary into build/plora-id, "image" the Docker image plora-id:<VERSION>.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo"
project=plora-id
dockerfile=docker/Dockerfile
binary="build/$project"
re='^[0-9]{4}\.[0-9]{2}\.[0-9]{2}\.[1-9][0-9]*$'
fail() { echo "build.sh: $*" >&2; exit 1; }
help() {
  cat <<'HELP'
Usage: build-scripts/build.sh <command> [options]

Builds plora-id.

Commands:
  package          build the server binary build/plora-id (Go, built inside Docker)
  image            build the package, then the Docker image plora-id:<VERSION>

Options:
  --env=<name>     also load build-scripts/env/build-<name>.env (with local, the image is always rebuilt)
  --force-build    rebuild the image even if plora-id:<VERSION> is already in the local image store
  -h, --help       show this help
HELP
}
usage() { help >&2; exit 2; }

# (WJRB): Loads literal KEY=VALUE lines from an env file into the environment; blank and comment lines are skipped.
load_env_file() {
  local file="$1" line key
  [ -f "$file" ] || return 0
  while IFS= read -r line || [ -n "$line" ]; do
    line="${line%$'\r'}"
    [[ $line =~ ^[[:space:]]*(#|$) ]] && continue
    key="${line%%=*}"
    [[ $line == *=* && $key =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || fail "$file: not a KEY=VALUE line: $line"
    export "$key=${line#*=}"
  done < "$file"
}

case "${1:-}" in -h|--help) help; exit 0 ;; esac
mode="${1:-}"
[[ $mode == package || $mode == image ]] || usage
shift
env_name=""
force_build=false
for arg in "$@"; do
  case "$arg" in
    --env=?*) env_name="${arg#--env=}" ;;
    --force-build) force_build=true ;;
    -h|--help) help; exit 0 ;;
    *) usage ;;
  esac
done

load_env_file build-scripts/env/build.env
[ -n "$env_name" ] && load_env_file "build-scripts/env/build-${env_name}.env"
[ "$env_name" = local ] && force_build=true

[ -f VERSION ] || fail "VERSION is missing (create it with build-scripts/bump-version.sh)"
[ "$(wc -l < VERSION)" -eq 1 ] || fail "VERSION must contain exactly one newline-terminated line"
version="$(cat VERSION)"
[[ $version =~ $re ]] || fail "VERSION '$version' is not yyyy.mm.dd.N (no whitespace)"
command -v docker >/dev/null || fail "docker is not on PATH"

mirror_args=(--build-arg PACKAGE_MIRROR)
[ -n "${IMAGE_MIRROR:-}" ] && mirror_args+=(--build-arg "GHCR_REGISTRY=${IMAGE_MIRROR}")

# (NQDV): Builds the binary inside Docker from the Dockerfile's backend-builder stage and copies it to build/plora-id.
build_package() {
  echo "==> Building the server binary $binary (version $version)"
  mkdir -p build
  rm -f build/.builder-id
  docker build --provenance=false "${mirror_args[@]}" --target backend-builder \
    --iidfile build/.builder-id -f "$dockerfile" . || fail "the binary build failed"
  local builder cid
  builder="$(cat build/.builder-id)"
  rm -f build/.builder-id
  cid="$(docker create "$builder")"
  docker cp "$cid:/build/pocket-id" "$binary.new" || { docker rm -f "$cid" >/dev/null; fail "could not copy the binary out of the build"; }
  docker rm -f "$cid" >/dev/null
  docker rmi "$builder" >/dev/null 2>&1 || true
  mv -f "$binary.new" "$binary"
  [ -x "$binary" ] || fail "the build finished but $binary is missing"
  echo "Built $binary"
}

if [ "$mode" = package ]; then
  build_package
  exit 0
fi

image="${project}:${version}"
if docker image inspect "$image" >/dev/null 2>&1 && [ "$force_build" = false ]; then
  echo "Image $image already exists locally: not built again (pass --force-build to rebuild it)"
  exit 0
fi

build_package
revision="$(git rev-parse -q --verify HEAD 2>/dev/null || echo unknown)"
echo "==> Building the Docker image $image"
docker build --pull --provenance=false "${mirror_args[@]}" \
  --label "org.opencontainers.image.version=${version}" \
  --label "org.opencontainers.image.revision=${revision}" \
  --label "org.opencontainers.image.source=https://github.com/plora-pro/plora-id" \
  -t "$image" -f "$dockerfile" . || fail "the image build failed"
echo "Built image $image"
