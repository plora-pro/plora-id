#!/usr/bin/env bash
# (RQKC): Runs plora-id locally: the server binary in the background, or (with "container") a fresh Docker container.
set -euo pipefail

project=plora-id
root="$(cd "$(dirname "$0")/.." && pwd)"
build_dir="$root/build-scripts"
binary="$root/build/$project"
pid_file="$build_dir/local-run.pid"
log_file="$build_dir/local-run.log"
env_file="$build_dir/local-container.env"
port=5222                      # the Cloudflare tunnel sends id.plora.pro to 192.168.0.100:5222
network=gps-tracker_default    # the support services' Docker network (Postgres, Mailpit), for container mode
container_env=(                # container-mode overrides of local-container.env: hosts on that network
    -e "DB_CONNECTION_STRING=$(sed -n 's/^DB_CONNECTION_STRING=//p' "$env_file" 2>/dev/null | sed 's#@localhost:#@postgres:#')"
    -e SMTP_HOST=gps-mailpit
)
re='^[0-9]{4}\.[0-9]{2}\.[0-9]{2}\.[1-9][0-9]*$'
started='Server listening'
timeout=120

fail() { echo "local-run.sh: $*" >&2; exit 1; }

print_errors() {
    echo "---- project errors ($1) ----" >&2
    if grep -qE ' (ERR|WRN) |panic|error=' <<<"$2"; then
        grep -E ' (ERR|WRN) |panic|error=' <<<"$2" | tail -40 >&2
    else
        tail -40 <<<"$2" >&2
    fi
    echo "----" >&2
}

stop_binary() {
    [[ -f "$pid_file" ]] || return 0
    local pid
    pid="$(cat "$pid_file")"
    # only a live process running our binary: the pid may be stale and reused by another process
    if [[ "$pid" =~ ^[0-9]+$ ]] && kill -0 "$pid" 2>/dev/null && [[ "$(readlink "/proc/$pid/exe" 2>/dev/null)" == "$binary" ]]; then
        echo "==> Stopping the running app (pid $pid)"
        kill "$pid" 2>/dev/null || true
        for _ in $(seq 30); do kill -0 "$pid" 2>/dev/null || break; sleep 1; done
        if kill -0 "$pid" 2>/dev/null; then
            kill -9 "$pid" 2>/dev/null || true
            sleep 1
            kill -0 "$pid" 2>/dev/null && fail "could not stop the running app (pid $pid)"
        fi
    fi
    rm -f "$pid_file"
}

port_free() {
    ! ss -ltnH "sport = :$port" 2>/dev/null | grep -q .
}

run_binary() {
    [[ -f "$env_file" ]] || fail "$env_file is missing: copy local-container.env.example to it and fill it in"
    if [[ ! -x "$binary" ]]; then
        echo "==> No binary yet, building it"
        "$build_dir/build.sh" jar || fail "the build failed"
    fi
    [[ -x "$binary" ]] || fail "$binary is missing after the build"

    stop_binary
    port_free || fail "port $port is in use (the $project container? run: docker rm -f $project)"

    echo "==> Starting $binary (log: $log_file)"
    # Runs in build/, so anything Pocket ID keeps on disk (data/) stays in the git-ignored build folder
    # The env file is read as docker's --env-file reads it (KEY=value, no quoting), not sourced: values may hold spaces
    (cd "$root/build"
     while IFS= read -r line || [[ -n "$line" ]]; do
         [[ "$line" =~ ^[[:space:]]*(#|$) ]] || export "$line"
     done <"$env_file"
     exec setsid nohup "$binary" >"$log_file" 2>&1 </dev/null) &
    local pid=$!
    echo "$pid" >"$pid_file"

    local deadline=$((SECONDS + timeout))
    while ((SECONDS < deadline)); do
        if grep -qE "$started" "$log_file"; then
            echo "Started: http://localhost:$port (pid $pid)"
            return 0
        fi
        if ! kill -0 "$pid" 2>/dev/null; then
            rm -f "$pid_file"
            print_errors "$log_file" "$(cat "$log_file")"
            fail "the app exited before it started"
        fi
        sleep 1
    done
    print_errors "$log_file" "$(cat "$log_file")"
    fail "the app did not start within ${timeout}s (still running as pid $pid)"
}

run_container() {
    command -v docker >/dev/null || fail "docker is not on PATH"
    [[ -f "$env_file" ]] || fail "$env_file is missing: copy local-container.env.example to it and fill it in"

    [[ -f "$root/VERSION" ]] || fail "$root/VERSION is missing"
    local version image
    version="$(tr -d '[:space:]' < "$root/VERSION")"
    [[ $version =~ $re ]] || fail "VERSION '$version' is not yyyy.mm.dd.N"
    image="$project:$version"
    "$build_dir/build.sh" || fail "the build failed"
    docker image inspect "$image" >/dev/null 2>&1 || fail "image $image was not built"

    if docker container inspect "$project" >/dev/null 2>&1; then
        echo "==> Removing the existing container $project"
        # Stop it gracefully first: Pocket ID allows one instance per database, and a killed one (docker rm -f)
        # leaves its registration behind, so a new one refuses to start until that expires
        docker stop -t 30 "$project" >/dev/null 2>&1 || true
        docker rm -f "$project" >/dev/null || fail "could not remove the container $project"
    fi
    stop_binary
    port_free || fail "port $port is in use"

    echo "==> Starting the container $project from $image"
    local args=(-d --name "$project" --restart unless-stopped -p "$port:$port" --env-file "$env_file" "${container_env[@]}")
    [[ -n "$network" ]] && args+=(--network "$network")
    docker run "${args[@]}" "$image" >/dev/null || fail "docker run failed"

    local deadline=$((SECONDS + timeout))
    while ((SECONDS < deadline)); do
        # not `docker logs | grep -q`: grep quitting early fails the pipe under pipefail
        if grep -qE "$started" <<<"$(docker logs "$project" 2>&1)"; then
            echo "Started: http://localhost:$port (container $project)"
            return 0
        fi
        # a crashed container shows Running=true while unless-stopped restarts it, so check Restarting too
        if [[ "$(docker inspect -f '{{.State.Running}} {{.State.Restarting}}' "$project" 2>/dev/null)" != "true false" ]]; then
            print_errors "docker logs $project" "$(docker logs "$project" 2>&1)"
            fail "the container exited before the app started"
        fi
        sleep 1
    done
    print_errors "docker logs $project" "$(docker logs "$project" 2>&1)"
    fail "the app did not start within ${timeout}s (container $project still running)"
}

case "${1:-}" in
    "") run_binary ;;
    container) run_container ;;
    *) echo "Usage: build-scripts/local-run.sh [container]" >&2; exit 2 ;;
esac
