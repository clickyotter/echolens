#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
PORT=${ECHOLENS_SMOKE_PORT:-18080}
LOG=$(mktemp)
cleanup(){ if [[ -n "${PID:-}" ]]; then kill "$PID" 2>/dev/null || true; wait "$PID" 2>/dev/null || true; fi; rm -f "$LOG"; }
trap cleanup EXIT
(cd "$ROOT/backend" && ECHOLENS_ADDR=":$PORT" ECHOLENS_DATABASE_URL= ECHOLENS_REDIS_URL= go run ./cmd/echolens-server >"$LOG" 2>&1) &
PID=$!
for _ in $(seq 1 30); do curl -fsS "http://127.0.0.1:$PORT/healthz" >/dev/null && break; sleep 1; done
curl -fsS "http://127.0.0.1:$PORT/v1/providers" | jq -e '.items | length >= 1' >/dev/null
TASK=$(curl -fsS -X POST "http://127.0.0.1:$PORT/v1/tasks" -H 'content-type: application/json' -d '{"creatorUid":""}')
echo "$TASK" | jq -e '.taskId and .state' >/dev/null
curl -fsS "http://127.0.0.1:$PORT/v1/creators/946974/videos" | jq -e '.items | length >= 1' >/dev/null
curl -fsS "http://127.0.0.1:$PORT/v1/analysis/run-demo/report" | jq -e '.runId == "run-demo"' >/dev/null
curl -fsS -X POST "http://127.0.0.1:$PORT/v1/conversations" -H 'content-type: application/json' -d '{"creatorUid":"946974","personaId":"core-fan","message":"测试"}' | jq -e '.conversationId and .reply' >/dev/null
curl -fsS "http://127.0.0.1:$PORT/v1/videos/BV1ECHO01/corpus" | jq -e '.items and (.count >= 0)' >/dev/null
echo "EchoLens smoke test passed"
