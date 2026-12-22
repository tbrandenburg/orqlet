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
  "$image" validate /opt/orqlet/workflows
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
chmod -R a+rX "$tmp"
cat > "$tmp/a2a/invalid-binding.yaml" <<'EOF'
dag: does-not-exist
name: Invalid
text_param: MISSING
text_output: answer
EOF
status=0
output=$(docker run --rm \
  -e DAGU_PUBLIC_URL=http://127.0.0.1:8080 \
  -e DAGU_DAGS_DIR=/opt/orqlet/workflows \
  -e DAGU_A2A_DIR=/opt/orqlet/workflows/a2a \
  -e DAGU_A2A_ENABLED=true \
  --entrypoint dagu \
  -v "$tmp:/opt/orqlet/workflows:ro" \
  "$image" validate /opt/orqlet/workflows/a2a 2>&1) || status=$?
printf '%s\n' "$output"
if [[ "$status" != 1 ]] || ! grep -E 'ERROR.*invalid-binding\.yaml.*does-not-exist' <<< "$output"; then
  echo "expected native validation error for missing DAG, got exit $status" >&2
  exit 1
fi
echo "valid fixture passed; invalid DAG binding was rejected"
