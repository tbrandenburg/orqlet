#!/usr/bin/env bash
# Sourced only by the disposable CI project.
generate_key() {
  local name=$1 variable=$2 key
  key=$(openssl rand -hex 32)
  key="dagu_$key"
  echo "::add-mask::$key"
  printf '%s\n' "$key" > ".secrets/$name.new"
  chmod 0444 ".secrets/$name.new"
  mv -f ".secrets/$name.new" ".secrets/$name"
  echo "$variable=$key" >> "$GITHUB_ENV"
}

start_fixture() {
  docker compose -f compose.yaml -f compose.accounts.yaml -f tests/compose.accounts.yaml \
    -f tests/compose.ci.yaml up --no-build --pull never --force-recreate -d
  curl --retry 30 --retry-all-errors --retry-connrefused --retry-delay 2 --max-time 5 -fsSL http://127.0.0.1:8080/ >/dev/null
}
