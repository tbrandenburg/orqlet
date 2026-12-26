#!/usr/bin/env bash
set -euo pipefail

image=${1:?usage: tests/opencode-acp-env.sh <image>}
fake=$(mktemp)
trap 'rm -f "$fake"' EXIT
cat > "$fake" <<'EOF'
#!/bin/sh
env | sort
printf 'ARGS:'
printf ' <%s>' "$@"
printf '\n'
EOF
chmod 0755 "$fake"

output=$(docker run --rm \
  -e DAGU_AUTH_BUILTIN_INITIAL_ADMIN_USERNAME=synthetic-admin \
  -e DAGU_AUTH_BUILTIN_INITIAL_ADMIN_PASSWORD=synthetic-password \
  -e UNRELATED_SECRET=synthetic-secret \
  -e OPENAI_API_KEY=synthetic-openai-key \
  -e HTTP_PROXY=http://proxy.example.invalid:8080 \
  -v "$fake:/usr/local/bin/opencode:ro" \
  --entrypoint /usr/local/bin/opencode-acp \
  "$image" --acp-test-argument)

docker run --rm --entrypoint /bin/bash "$image" -euo pipefail -c '
  test -r /home/dagu/.config/opencode/AGENTS.md
  test -r /etc/opencode/opencode.json
  grep -Fq "dagu enqueue <name>" /home/dagu/.config/opencode/AGENTS.md
  grep -Fq "\"update\": \"disable\"" /etc/opencode/opencode.json
'

grep -Fx 'HOME=/home/dagu' <<< "$output"
grep -Fx 'DAGU_HOME=/var/lib/dagu' <<< "$output"
grep -Fx 'DAGU_DAGS_DIR=/var/lib/dagu/dags' <<< "$output"
grep -Fx 'DAGU_WIKI_DIR=/var/lib/dagu/wiki' <<< "$output"
grep -Fx 'DAGU_AUTH_MODE=builtin' <<< "$output"
grep -Fx 'OPENAI_API_KEY=synthetic-openai-key' <<< "$output"
grep -Fx 'HTTP_PROXY=http://proxy.example.invalid:8080' <<< "$output"
grep -Fx 'ARGS: <acp> <--acp-test-argument>' <<< "$output"
if grep -Eq 'DAGU_AUTH_BUILTIN_INITIAL_ADMIN|UNRELATED_SECRET' <<< "$output"; then
  echo "launcher leaked an unapproved environment variable" >&2
  exit 1
fi
