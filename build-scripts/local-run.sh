#!/usr/bin/env bash
# (RQKC): Runs plora-id locally: "package" runs the server binary detached, "container" runs the image as the container plora-id.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo"
project=plora-id
scripts="$repo/build-scripts"
runtime="$scripts/runtime"
binary="$repo/build/$project"
started='Server listening'      # Pocket ID's startup log line
start_timeout=120               # the image's health-check start period
stop_timeout=75

fail() { echo "local-run.sh: $*" >&2; exit 1; }
help() {
  cat <<'HELP'
Usage: build-scripts/local-run.sh <command> [options]

Runs plora-id locally, detached; stops whatever of it runs first.

Commands:
  package          build and run the package
  container        build the image and run it as the container plora-id

Options:
  --env=<name>     environment whose env files are loaded (default: local)
  --force-restart  rebuild and restart even if the same mode already runs
  -h, --help       show this help
HELP
}
usage() { help >&2; exit 2; }

case "${1:-}" in -h|--help) help; exit 0 ;; esac
mode="${1:-}"
[[ $mode == package || $mode == container ]] || usage
shift
env_name=local
force_restart=false
for arg in "$@"; do
  case "$arg" in
    --env=?*) env_name="${arg#--env=}" ;;
    --force-restart) force_restart=true ;;
    -h|--help) help; exit 0 ;;
    *) usage ;;
  esac
done

# (PZVL): One lifecycle lock for both modes; flock releases it when this process dies, and detached children close fd 9.
mkdir -p "$runtime"
exec 9>"$runtime/local-run.lock"
flock -n 9 || { echo "Another local-run operation is in progress" >&2; exit 1; }

# (XKSC): Reads literal KEY=VALUE lines of an env file and calls the given function with each key and value.
read_env_file() {
  local file="$1" fn="$2" line key
  [ -f "$file" ] || return 0
  while IFS= read -r line || [ -n "$line" ]; do
    line="${line%$'\r'}"
    [[ $line =~ ^[[:space:]]*(#|$) ]] && continue
    key="${line%%=*}"
    [[ $line == *=* && $key =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || fail "$file: not a KEY=VALUE line: $line"
    "$fn" "$key" "${line#*=}"
  done < "$file"
}
build_keys=()
export_var() { build_keys+=("$1"); export "$1=$2"; }
# (QSCP): Replaces this (sub)shell with the command, in its own systemd user scope when systemd-run works there, so stopping the scope of whatever started local-run.sh (an IDE or agent session) doesn't kill it.
in_own_scope() {
  if command -v systemd-run >/dev/null 2>&1 && systemd-run --user --scope --quiet --collect true >/dev/null 2>&1; then
    exec systemd-run --user --scope --quiet --collect -- "$@"
  fi
  exec "$@"
}
declare -A app=()
app_keys=()
app_var() { [[ -v "app[$1]" ]] || app_keys+=("$1"); app[$1]="$2"; }

read_env_file "$scripts/env/build.env" export_var
read_env_file "$scripts/env/build-${env_name}.env" export_var
read_env_file "$scripts/env/app.env" app_var
read_env_file "$scripts/env/app-${env_name}.env" app_var

# (QFNE): The application settings for the chosen mode: CONTAINER_<KEY> replaces <KEY> in container mode and is dropped in package mode.
app_settings() {
  local key
  for key in "${app_keys[@]}"; do
    [[ $key == CONTAINER_* ]] && continue
    if [ "$1" = container ] && [[ -v "app[CONTAINER_$key]" ]]; then
      printf '%s=%s\n' "$key" "${app[CONTAINER_$key]}"
    else
      printf '%s=%s\n' "$key" "${app[$key]}"
    fi
  done
}
port="${app[PORT]:-}"
[[ $port =~ ^[0-9]+$ ]] || fail "PORT is not set in build-scripts/env/app.env or app-${env_name}.env"

print_log() {
  echo "---- $1 (last 40 lines) ----" >&2
  tail -n 40 "$1" >&2 2>/dev/null || true
  echo "----" >&2
}

# (BGWR): True when the saved PID is still the plora-id binary started by this script.
package_running() {
  local pid exe
  pid="$(cat "$runtime/local-run.pid" 2>/dev/null || true)"
  [[ $pid =~ ^[0-9]+$ ]] || return 1
  exe="$(readlink "/proc/$pid/exe" 2>/dev/null || true)"
  [[ $exe == "$binary" || $exe == "$binary (deleted)" ]]
}

# (CTJH): True when the saved container ID is the running container plora-id.
container_running() {
  local id
  id="$(cat "$runtime/container.id" 2>/dev/null || true)"
  [ -n "$id" ] || return 1
  [ "$(docker inspect -f '{{.Name}} {{.State.Running}}' "$id" 2>/dev/null)" = "/$project true" ]
}

# (YHMA): Stops the package gracefully (SIGTERM, up to 75 seconds, then SIGKILL) and clears its state.
stop_package() {
  if package_running; then
    local pid
    pid="$(cat "$runtime/local-run.pid")"
    echo "==> Stopping the package (pid $pid)"
    kill -TERM "$pid" 2>/dev/null || true
    for _ in $(seq "$stop_timeout"); do kill -0 "$pid" 2>/dev/null || break; sleep 1; done
    if kill -0 "$pid" 2>/dev/null; then
      kill -KILL "$pid" 2>/dev/null || true
      sleep 1
      kill -0 "$pid" 2>/dev/null && fail "could not stop the package (pid $pid); its state is kept"
    fi
  fi
  rm -f "$runtime/local-run.pid"
}

# (FUJT): Stops and removes the saved container (docker stop -t 75), stops its log mirror and clears its state.
stop_container() {
  local id pid
  id="$(cat "$runtime/container.id" 2>/dev/null || true)"
  if [ -n "$id" ] && [ "$(docker inspect -f '{{.Name}}' "$id" 2>/dev/null)" = "/$project" ]; then
    echo "==> Stopping the container $project"
    docker stop -t "$stop_timeout" "$id" >/dev/null 2>&1 || true
    docker rm -f "$id" >/dev/null 2>&1 || fail "could not remove the container $project ($id); its state is kept"
  fi
  rm -f "$runtime/container.id"
  pid="$(cat "$runtime/container-logs.pid" 2>/dev/null || true)"
  local cmd=""
  [[ $pid =~ ^[0-9]+$ ]] && cmd="$(tr '\0' ' ' 2>/dev/null <"/proc/$pid/cmdline" || true)"
  if [[ -n $id && $cmd == "docker logs -f $id "* ]]; then
    kill "$pid" 2>/dev/null || true
  fi
  rm -f "$runtime/container-logs.pid"
}

stop_all() {
  stop_package
  command -v docker >/dev/null && stop_container
  rm -f "$runtime/mode"
}

port_free() { ! ss -ltnH "sport = :$port" 2>/dev/null | grep -q .; }

# (KVLA): Builds the binary and starts it detached from the terminal, with the app settings, then waits for its startup line.
start_package() {
  "$scripts/build.sh" package "--env=$env_name" || fail "the build failed"
  port_free || fail "port $port is in use"
  local log="$runtime/local-run.log" pid settings
  settings="$(app_settings package)"
  echo "==> Starting $binary on port $port (log: $log)"
  : >"$log"   # empty it first, so the start check never sees the previous run's startup line
  (
    cd "$repo/build"
    for key in "${build_keys[@]}"; do unset "$key"; done
    while IFS= read -r line; do [ -n "$line" ] && export "$line"; done <<<"$settings"
    in_own_scope setsid nohup "$binary" >"$log" 2>&1 </dev/null 9>&-
  ) &
  pid=$!
  echo "$pid" >"$runtime/local-run.pid"
  echo package >"$runtime/mode"

  local deadline=$((SECONDS + start_timeout))
  while ((SECONDS < deadline)); do
    if grep -q "$started" "$log" 2>/dev/null; then
      echo "Started: http://localhost:$port (package, pid $pid)"
      return 0
    fi
    kill -0 "$pid" 2>/dev/null || { rm -f "$runtime/local-run.pid" "$runtime/mode"; print_log "$log"; fail "the app exited before it started"; }
    sleep 1
  done
  print_log "$log"
  stop_package
  rm -f "$runtime/mode"
  fail "the app did not start within ${start_timeout}s; it was stopped"
}

# (OWMN): Builds the image and runs it as the container plora-id, mirrors its output to runtime/container.log, waits for startup.
start_container() {
  [ "$(wc -l < "$repo/VERSION")" -eq 1 ] || fail "VERSION must contain exactly one newline-terminated line"
  local version image log="$runtime/container.log" envfile="$runtime/container.env" id
  version="$(cat "$repo/VERSION")"
  [[ $version =~ ^[0-9]{4}\.[0-9]{2}\.[0-9]{2}\.[1-9][0-9]*$ ]] || fail "VERSION '$version' is not yyyy.mm.dd.N"
  image="$project:$version"
  "$scripts/build.sh" image "--env=$env_name" --force-build || fail "the build failed"
  port_free || fail "port $port is in use"

  (umask 077; app_settings container >"$envfile")
  local cport="${app[CONTAINER_PORT]:-$port}"
  local args=(--name "$project" --restart unless-stopped --stop-timeout "$stop_timeout"
    -p "$port:$cport" --env-file "$envfile")
  [ -n "${LOCAL_CONTAINER_NETWORK:-}" ] && args+=(--network "$LOCAL_CONTAINER_NETWORK")
  echo "==> Starting the container $project from $image on port $port (log: $log)"
  : >"$log"   # empty it first, so the start check never sees the previous run's startup line
  id="$(docker create "${args[@]}" "$image")" || fail "docker create failed"
  echo "$id" >"$runtime/container.id"
  echo container >"$runtime/mode"
  docker start "$id" >/dev/null || { stop_container; rm -f "$runtime/mode"; fail "docker start failed; the container was removed"; }
  in_own_scope setsid nohup docker logs -f "$id" >"$log" 2>&1 </dev/null 9>&- &
  echo $! >"$runtime/container-logs.pid"

  local deadline=$((SECONDS + start_timeout)) state
  while ((SECONDS < deadline)); do
    if grep -q "$started" "$log" 2>/dev/null; then
      echo "Started: http://localhost:$port (container $project)"
      return 0
    fi
    state="$(docker inspect -f '{{.State.Running}} {{.RestartCount}}' "$id" 2>/dev/null || true)"
    if [ "$state" != "true 0" ]; then
      docker logs "$id" >"$log" 2>&1 || true
      print_log "$log"
      stop_container
      rm -f "$runtime/mode"
      fail "the container stopped or restarted before the app started; it was removed"
    fi
    sleep 1
  done
  print_log "$log"
  stop_container
  rm -f "$runtime/mode"
  fail "the app did not start within ${start_timeout}s; the container was removed"
}

# (TRDE): Skips a complete run of the same mode unless --force-restart; otherwise stops whatever runs, then builds and starts.
if [ "$mode" = package ] && package_running && [ "$force_restart" = false ]; then
  echo "plora-id is already running as a package (pid $(cat "$runtime/local-run.pid")): nothing to do (--force-restart restarts it)"
  exit 0
fi
if [ "$mode" = container ] && command -v docker >/dev/null && container_running && [ "$force_restart" = false ]; then
  echo "plora-id is already running as the container $project: nothing to do (--force-restart restarts it)"
  exit 0
fi
[ "$mode" = package ] || command -v docker >/dev/null || fail "docker is not on PATH"
if [ "$mode" = container ] && ! container_running && docker container inspect "$project" >/dev/null 2>&1 \
  && [ "$(docker inspect -f '{{.Id}}' "$project")" != "$(cat "$runtime/container.id" 2>/dev/null)" ]; then
  fail "a container named $project exists that local-run.sh did not start: remove it first"
fi
stop_all
if [ "$mode" = package ]; then start_package; else start_container; fi
