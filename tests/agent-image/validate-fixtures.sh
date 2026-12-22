#!/usr/bin/env bash
set -euo pipefail

image=${1:?usage: validate-fixtures.sh IMAGE}
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
workflows="$root/examples/agent-repository/workflows"

docker run --rm \
  -e DAGU_PUBLIC_URL=http://127.0.0.1:8080 \
  -e DAGU_DAGS_DIR=/opt/orqlet/workflows \
  -e DAGU_A2A_DIR=/opt/orqlet/workflows/a2a \
  -e DAGU_A2A_ENABLED=true \
  --entrypoint dagu \
  -v "$workflows:/opt/orqlet/workflows:ro" \
  "$image" validate /opt/orqlet/workflows/echo.yaml
docker run --rm \
  -e DAGU_PUBLIC_URL=http://127.0.0.1:8080 \
  -e DAGU_DAGS_DIR=/opt/orqlet/workflows \
  -e DAGU_A2A_DIR=/opt/orqlet/workflows/a2a \
  -e DAGU_A2A_ENABLED=true \
  --entrypoint dagu \
  -v "$workflows:/opt/orqlet/workflows:ro" \
  "$image" validate /opt/orqlet/workflows/a2a

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cp -R "$workflows/." "$tmp/"
cat > "$tmp/a2a/invalid-binding.yaml" <<'EOF'
dag: does-not-exist
name: Invalid
text_param: MISSING
text_output: answer
EOF
if docker run --rm \
  -e DAGU_PUBLIC_URL=http://127.0.0.1:8080 \
  -e DAGU_DAGS_DIR=/opt/orqlet/workflows \
  -e DAGU_A2A_DIR=/opt/orqlet/workflows/a2a \
  -e DAGU_A2A_ENABLED=true \
  --entrypoint dagu \
  -v "$tmp:/opt/orqlet/workflows:ro" \
  "$image" validate /opt/orqlet/workflows/a2a; then
  echo "invalid A2A binding unexpectedly passed native validation" >&2
  exit 1
fi
echo "valid fixture passed; invalid DAG binding was rejected"
