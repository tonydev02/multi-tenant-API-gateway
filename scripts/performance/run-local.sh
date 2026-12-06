#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
PROFILE="${1:-full}"
if [[ "$PROFILE" != "smoke" && "$PROFILE" != "full" ]]; then
  echo "usage: $0 [smoke|full]" >&2
  exit 2
fi

RESULTS_DIR="${RESULTS_DIR:-$ROOT/docs/verification/performance-results}"
K6_IMAGE="${K6_IMAGE:-grafana/k6:0.56.0}"
UPSTREAM_DELAY="${UPSTREAM_DELAY:-10ms}"
mkdir -p "$RESULTS_DIR"
RESULTS_DIR="$(cd "$RESULTS_DIR" && pwd)"
TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/gateway-performance.XXXXXX")"
PROJECT="gateway-perf-$(date +%s)-$$"
RUN_ID="$(date -u +%Y%m%dT%H%M%SZ)-$$"
COMPOSE_FILE="$ROOT/scripts/performance/compose.yaml"
GATEWAY_HOST_PORT="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()')"
LIMITED_GATEWAY_HOST_PORT="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()')"
PERF_UID="$(id -u)"
PERF_GID="$(id -g)"
PERF_SCRIPT_DIR="$ROOT/scripts/performance"
PERF_RESULTS_DIR="$RESULTS_DIR"
PERF_K6_ENV_FILE="$TMP_DIR/k6.env"
: > "$PERF_K6_ENV_FILE"
chmod 600 "$PERF_K6_ENV_FILE"
export GATEWAY_HOST_PORT LIMITED_GATEWAY_HOST_PORT PERF_UID PERF_GID
export PERF_SCRIPT_DIR PERF_RESULTS_DIR PERF_K6_ENV_FILE K6_IMAGE UPSTREAM_DELAY
COMPOSE=(docker compose --project-name "$PROJECT" --env-file /dev/null -f "$COMPOSE_FILE")
SAMPLE_PID=""
RUN_SEQUENCE=0

cleanup() {
  local status=$?
  trap - EXIT
  if [[ "$status" -ne 0 ]]; then
    local log_file="$RESULTS_DIR/${RUN_ID}-compose-failure.log"
    "${COMPOSE[@]}" logs --no-color > "$log_file" 2>&1 || true
    echo "Performance run failed; isolated service logs saved to $log_file" >&2
  fi
  if [[ -n "$SAMPLE_PID" ]]; then
    kill "$SAMPLE_PID" >/dev/null 2>&1 || true
    wait "$SAMPLE_PID" >/dev/null 2>&1 || true
    SAMPLE_PID=""
  fi
  "${COMPOSE[@]}" down --remove-orphans >/dev/null 2>&1 || true
  rm -rf -- "$TMP_DIR"
  exit "$status"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

wait_for_http() {
  local url="$1"
  for _ in {1..60}; do
    if curl -fsS --max-time 2 "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
  done
  echo "timed out waiting for $url" >&2
  return 1
}

sample_gateway() {
  local container_id="$1" output="$2"
  printf 'time_utc,cpu_percent,memory_usage,memory_percent\n' > "$output"
  while [[ "$(docker inspect -f '{{.State.Running}}' "$container_id" 2>/dev/null || true)" == "true" ]]; do
    local sample cpu memory memory_percent
    sample="$(docker stats --no-stream --format '{{.CPUPerc}},{{.MemUsage}},{{.MemPerc}}' "$container_id" 2>/dev/null || true)"
    if [[ -n "$sample" ]]; then
      IFS=, read -r cpu memory memory_percent <<< "$sample"
      printf '%s,%s,"%s",%s\n' "$(date -u +%FT%TZ)" "$cpu" "$memory" "$memory_percent" >> "$output"
    fi
    sleep 1
  done
}

"${COMPOSE[@]}" up -d --build postgres redis upstream gateway
wait_for_http "http://127.0.0.1:$GATEWAY_HOST_PORT/readyz"
"${COMPOSE[@]}" up -d --build gateway-limited
wait_for_http "http://127.0.0.1:$LIMITED_GATEWAY_HOST_PORT/readyz"

GATEWAY_URL="http://127.0.0.1:$GATEWAY_HOST_PORT"
admin_login="$(curl -fsS --max-time 10 -X POST "$GATEWAY_URL/api/admin/login" \
  -H 'Content-Type: application/json' \
  -d '{"email":"perf-a@example.test","password":"synthetic-performance-password-A"}')"
admin_token="$(printf '%s' "$admin_login" | jq -er '.token')"
key_a_response="$(curl -fsS --max-time 10 -X POST "$GATEWAY_URL/api/admin/api-keys" \
  -H "Authorization: Bearer $admin_token" -H 'Content-Type: application/json' -d '{"name":"k6-tenant-a"}')"
key_a="$(printf '%s' "$key_a_response" | jq -er '.api_key')"
tenant_b_email="perf-b-$(date +%s)-$$@example.test"
curl -fsS --max-time 10 -X POST "$GATEWAY_URL/api/admin/tenants/register" \
  -H 'Content-Type: application/json' \
  -d "{\"tenant_name\":\"Performance Tenant B\",\"tenant_slug\":\"performance-tenant-b-$$\",\"email\":\"$tenant_b_email\",\"password\":\"synthetic-performance-password-B\"}" >/dev/null
tenant_b_login="$(curl -fsS --max-time 10 -X POST "$GATEWAY_URL/api/admin/login" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$tenant_b_email\",\"password\":\"synthetic-performance-password-B\"}")"
tenant_b_token="$(printf '%s' "$tenant_b_login" | jq -er '.token')"
key_b_response="$(curl -fsS --max-time 10 -X POST "$GATEWAY_URL/api/admin/api-keys" \
  -H "Authorization: Bearer $tenant_b_token" -H 'Content-Type: application/json' -d '{"name":"k6-tenant-b"}')"
key_b="$(printf '%s' "$key_b_response" | jq -er '.api_key')"

run_k6() {
  local mode="$1" vus="$2" duration="$3"
  RUN_SEQUENCE=$((RUN_SEQUENCE + 1))
  local name sample_file container_id status
  name="${RUN_ID}-$(printf '%02d' "$RUN_SEQUENCE")-${mode}"
  if [[ "$mode" == "rate-limit" ]]; then
    sample_file="$RESULTS_DIR/${name}-limited-gateway.csv"
  else
    sample_file="$RESULTS_DIR/${name}-gateway.csv"
  fi
  printf 'BASE_URL=http://gateway:8080\nLIMITED_BASE_URL=http://gateway-limited:8080\nUPSTREAM_URL=http://upstream:8081\nAPI_KEY_A=%s\nAPI_KEY_B=%s\nMODE=%s\nVUS=%s\nDURATION=%s\nPROFILE=%s\n' \
    "$key_a" "$key_b" "$mode" "$vus" "$duration" "$PROFILE" > "$PERF_K6_ENV_FILE"
  chmod 600 "$PERF_K6_ENV_FILE"
  if [[ "$mode" != "direct" ]]; then
    if [[ "$mode" == "rate-limit" ]]; then
      container_id="$("${COMPOSE[@]}" ps -q gateway-limited)"
    else
      container_id="$("${COMPOSE[@]}" ps -q gateway)"
    fi
    if [[ -z "$container_id" ]]; then
      echo "no running gateway container for $mode resource sampling" >&2
      return 1
    fi
    sample_gateway "$container_id" "$sample_file" &
    SAMPLE_PID=$!
  fi
  if "${COMPOSE[@]}" run --rm --no-deps k6 run \
    --summary-trend-stats 'avg,min,med,max,p(90),p(95),p(99)' \
    --summary-export "/results/${name}.json" /scripts/gateway.js | tee "$RESULTS_DIR/${name}.log"; then
    :
  else
    status=$?
    if [[ -n "$SAMPLE_PID" ]]; then
      kill "$SAMPLE_PID" >/dev/null 2>&1 || true
      wait "$SAMPLE_PID" >/dev/null 2>&1 || true
      SAMPLE_PID=""
    fi
    return "$status"
  fi
  if [[ -n "$SAMPLE_PID" ]]; then
    kill "$SAMPLE_PID" >/dev/null 2>&1 || true
    wait "$SAMPLE_PID" >/dev/null 2>&1 || true
    SAMPLE_PID=""
  fi
  if [[ "$mode" == "direct" ]]; then
    printf 'Saved %s.json and %s.log\n' "$RESULTS_DIR/$name" "$RESULTS_DIR/$name"
  else
    printf 'Saved %s.json, %s.log, and %s\n' "$RESULTS_DIR/$name" "$RESULTS_DIR/$name" "$sample_file"
  fi
}

if [[ "$PROFILE" == "smoke" ]]; then
  run_k6 direct 2 4s
  run_k6 proxy 2 4s
  run_k6 consumer 2 4s
  run_k6 multi-tenant 4 4s
  run_k6 ramp 10 1s
  run_k6 sustained 5 10s
  run_k6 rate-limit 1 8s
else
  run_k6 direct 10 15s
  run_k6 direct 10 15s
  run_k6 proxy 10 15s
  run_k6 proxy 10 15s
  run_k6 consumer 10 20s
  run_k6 multi-tenant 20 30s
  run_k6 ramp 50 1s
  run_k6 sustained 20 60s
  run_k6 rate-limit 1 15s
fi
