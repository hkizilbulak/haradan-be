#!/bin/sh
set -e

# If specific command or binary passed (e.g. "./worker", "./api", "sh"), execute it directly
if [ "$#" -gt 0 ] && [ "$1" != "all" ] && [ "$1" != "start" ]; then
    exec "$@"
fi

# Go's GC does not see the container memory limit. When GOMEMLIMIT is not set,
# derive a soft limit from the cgroup so the heap is collected before the
# container is OOM-killed. API and worker share the container, so each gets
# 40% of the limit (leaving ~20% for runtime overhead / non-heap memory).
container_mem_limit() {
    if [ -r /sys/fs/cgroup/memory.max ]; then
        v=$(cat /sys/fs/cgroup/memory.max)
    elif [ -r /sys/fs/cgroup/memory/memory.limit_in_bytes ]; then
        v=$(cat /sys/fs/cgroup/memory/memory.limit_in_bytes)
    else
        return
    fi
    case "$v" in
        ''|max|*[!0-9]*) return ;;
    esac
    # cgroup v1 reports a huge number when unlimited
    if [ "$v" -ge 1099511627776 ]; then return; fi
    echo "$v"
}

API_MEMLIMIT="${GOMEMLIMIT:-}"
WORKER_MEMLIMIT="${GOMEMLIMIT:-}"
if [ -z "${GOMEMLIMIT:-}" ]; then
    limit=$(container_mem_limit)
    if [ -n "$limit" ]; then
        per_proc=$((limit * 40 / 100))
        API_MEMLIMIT="${per_proc}B"
        WORKER_MEMLIMIT="${per_proc}B"
        echo "Container memory limit ${limit}B; GOMEMLIMIT=${per_proc}B per process"
    fi
fi

echo "Starting Haradan API..."
GOMEMLIMIT="$API_MEMLIMIT" ./api &
API_PID=$!

echo "Starting Haradan Worker..."
GOMEMLIMIT="$WORKER_MEMLIMIT" ./worker &
WORKER_PID=$!

cleanup() {
    exit_code="${1:-0}"
    echo "Shutting down Haradan services..."
    kill -TERM "$WORKER_PID" 2>/dev/null || true
    kill -TERM "$API_PID" 2>/dev/null || true
    wait "$WORKER_PID" 2>/dev/null || true
    wait "$API_PID" 2>/dev/null || true
    exit "$exit_code"
}

trap 'cleanup 0' SIGTERM SIGINT SIGHUP

# Wait while both processes are alive; if either exits unexpectedly, exit non-zero
while kill -0 "$API_PID" 2>/dev/null && kill -0 "$WORKER_PID" 2>/dev/null; do
    sleep 2 &
    wait $! 2>/dev/null || true
done

echo "One of the Haradan services exited unexpectedly; stopping remaining process..."
cleanup 1
