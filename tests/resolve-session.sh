#!/usr/bin/env bash
set -euo pipefail
resolver=$(cd "$(dirname "$0")/.." && pwd)/container/resolve-session.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
root=$work/history
export DAGU_OUTPUT_FILE=$work/output DAG_RUN_ID=current DAGU_A2A_CONTEXT_ID=context-a

# Write fixtures using Dagu's pinned status.jsonl shape, not a second store.
record() {
  local run=$1 subject=$2 context=$3 status=$4 session=$5 owned=$6
  local dir=$root/2026/12/16/dag-run_20261216_000000Z_$run/a_20261216_000000_000Z_attempt
  mkdir -p "$dir"
  jq -nc --arg run "$run" --arg subject "$subject" --arg context "$context" \
    --argjson status "$status" --arg session "$session" --argjson owned "$owned" '
      {name:"orqlet",dagRunId:$run,a2aContextId:$context,status:$status,
       triggerSubject:{type:"service_account",id:$subject},
       nodes:[{step:{id:"reply"}}]} |
      if $session != "" then
        .nodes[0].agentSession = {provider:"opencode",directory:"/home/dagu",sessionId:$session,sessionOwned:$owned} |
        if $owned then .agentSessions = [{provider:"opencode",sessionId:$session}] else . end
      else . end' > "$dir/status.jsonl"
}
expect() {
  : > "$DAGU_OUTPUT_FILE"
  bash "$resolver" "$root"
  [[ $(cat "$DAGU_OUTPUT_FILE") == "session_id=$1" ]]
}
reject() {
  : > "$DAGU_OUTPUT_FILE"
  if bash "$resolver" "$root" 2> "$work/error"; then
    echo 'resolver unexpectedly succeeded' >&2; exit 1
  fi
  grep -Fq "$1" "$work/error"
  [[ ! -s $DAGU_OUTPUT_FILE ]]
}
DAGU_A2A_CONTEXT_ID= expect ''
record current alice context-a 1 '' false
expect ''
record first alice context-a 4 ses_one true
record queued alice context-a 5 '' false
record unrelated bob context-a 4 ses_foreign true
record different alice context-b 4 ses_other true
expect ses_one
record current bob context-a 1 '' false
expect ses_foreign
record current alice context-b 1 '' false
DAGU_A2A_CONTEXT_ID=context-b expect ses_other
record current alice context-a 1 '' false
record continued alice context-a 4 ses_one false
expect ses_one
record waiting alice context-a 7 ses_one false
reject 'another turn is active'
rm -r "$root"/*/*/*/dag-run_*_waiting
record ambiguous alice context-a 4 ses_two true
reject 'multiple sessions'
rm -r "$root"/*/*/*/dag-run_*_ambiguous
# A missing owner must not silently replace a still-referenced conversation.
rm -r "$root"/*/*/*/dag-run_*_first
reject 'originating run is no longer retained'
record first alice context-a 4 ses_one true
# Delta records carry immutable subject/context and updated node state.
file=("$root"/*/*/*/dag-run_*_first/a_*/status.jsonl)
full=$(cat "${file[0]}")
printf '~0000000000000000 %s\n' "$(jq -c '{top:del(.nodes),nodes:{"0":.nodes[0]}}' <<< "$full")" >> "${file[0]}"
printf '{"incomplete":' >> "${file[0]}"
expect ses_one
record current '' context-a 1 '' false
reject 'authenticated subject is unavailable'
record current alice context-a 1 '' false
DAGU_A2A_CONTEXT_ID=wrong reject 'authenticated subject is unavailable'
printf 'resolver checks passed\n'
