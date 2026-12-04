#!/usr/bin/env bash
# (MFTU): Publishes the Docker image plora-id:<VERSION> to DOCKER_REGISTRY, building it first when it is missing locally.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo"
project=plora-id
re='^[0-9]{4}\.[0-9]{2}\.[0-9]{2}\.[1-9][0-9]*$'
fail() { echo "publish.sh: $*" >&2; exit 1; }
help() {
  cat <<'HELP'
Usage: build-scripts/publish.sh [options]

Publishes the Docker image plora-id:<VERSION> to DOCKER_REGISTRY, building it first when it is missing locally.

Options:
  --env=<name>     also load build-scripts/env/build-<name>.env
  --force-push     overwrite the version if the registry already has it
  -h, --help       show this help
HELP
}
usage() { help >&2; exit 2; }

# (WMEZ): Loads literal KEY=VALUE lines from an env file into the environment; blank and comment lines are skipped.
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

env_name=""
force_push=false
for arg in "$@"; do
  case "$arg" in
    --env=?*) env_name="${arg#--env=}" ;;
    --force-push) force_push=true ;;
    -h|--help) help; exit 0 ;;
    *) usage ;;
  esac
done

load_env_file build-scripts/env/build.env
[ -n "$env_name" ] && load_env_file "build-scripts/env/build-${env_name}.env"

[ -n "${DOCKER_REGISTRY:-}" ] || fail "DOCKER_REGISTRY is not set (environment or build-scripts/env/build*.env)"
[ -n "${DOCKER_REGISTRY_USER:-}" ] || fail "DOCKER_REGISTRY_USER is not set"
[ -n "${DOCKER_REGISTRY_PASSWORD:-}" ] || fail "DOCKER_REGISTRY_PASSWORD is not set"
[ -f VERSION ] || fail "VERSION is missing"
[ "$(wc -l < VERSION)" -eq 1 ] || fail "VERSION must contain exactly one newline-terminated line"
version="$(cat VERSION)"
[[ $version =~ $re ]] || fail "VERSION '$version' is not yyyy.mm.dd.N (no whitespace)"
command -v docker >/dev/null || fail "docker is not on PATH"

local_image="${project}:${version}"
remote_image="${DOCKER_REGISTRY}/${project}:${version}"

echo "==> Logging in to $DOCKER_REGISTRY as $DOCKER_REGISTRY_USER"
printf '%s' "$DOCKER_REGISTRY_PASSWORD" | docker login "$DOCKER_REGISTRY" -u "$DOCKER_REGISTRY_USER" --password-stdin >/dev/null \
  || fail "could not log in to $DOCKER_REGISTRY"

# (DHPX): Skips an image the registry already has; anything other than "no such manifest" is an error.
if out="$(docker manifest inspect --insecure "$remote_image" 2>&1)"; then
  if [ "$force_push" = false ]; then
    echo "$remote_image is already in the registry: not pushed (pass --force-push to overwrite it)"
    exit 0
  fi
  echo "WARNING: $remote_image is already in the registry and will be overwritten (--force-push)"
elif ! grep -q "no such manifest" <<<"$out"; then
  fail "could not check the registry for $remote_image: $out"
fi

if ! docker image inspect "$local_image" >/dev/null 2>&1; then
  build_args=(image)
  [ -n "$env_name" ] && build_args+=("--env=$env_name")
  build-scripts/build.sh "${build_args[@]}" || fail "the build failed"
fi

docker tag "$local_image" "$remote_image"
docker push "$remote_image" || fail "pushing $remote_image failed"
echo "Pushed $remote_image"
